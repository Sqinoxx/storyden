package analytics

import (
	"context"
	"sort"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/ftag"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/mark"
	"github.com/Southclaws/storyden/internal/ent"
	"github.com/Southclaws/storyden/internal/ent/account"
	"github.com/Southclaws/storyden/internal/ent/accountactivity"
	"github.com/Southclaws/storyden/internal/ent/asset"
	"github.com/Southclaws/storyden/internal/ent/category"
	"github.com/Southclaws/storyden/internal/ent/likepost"
	"github.com/Southclaws/storyden/internal/ent/node"
	"github.com/Southclaws/storyden/internal/ent/nodeversion"
	"github.com/Southclaws/storyden/internal/ent/post"
)

const (
	SubjectThread   = "thread"
	SubjectCategory = "category"
	SubjectNode     = "node"
	SubjectFile     = "asset"
	SubjectMember   = "member"
)

// Link points at something that has a detail view of its own.
type Link struct {
	Kind string
	Key  string
	Name string
	Path string
}

type LinkCount struct {
	Link
	Count int64
	Sum   int64
}

// Subject is one thing the statistics can be narrowed down to.
type Subject struct {
	Link
	ID        xid.ID
	CreatedAt time.Time
	LastAt    *time.Time
	Metadata  map[string]any
	Type      string
	Author    *Link
	Parent    *Link

	// Keys are all the ways the counters may refer to it.
	Keys  []string
	Facts map[string]int64
	Lists map[string][]LinkCount
}

func memberLink(a *ent.Account) *Link {
	if a == nil || a.Handle == deletedPlaceholderHandle || a.DeletedAt != nil {
		return nil
	}
	return &Link{Kind: SubjectMember, Key: a.ID.String(), Name: a.Name, Path: "/m/" + a.Handle}
}

func threadLink(p *ent.Post) Link {
	return Link{Kind: SubjectThread, Key: p.ID.String(), Name: p.Title, Path: threadPath(p)}
}

func nodeLink(n *ent.Node) Link {
	return Link{Kind: SubjectNode, Key: n.ID.String(), Name: n.Name, Path: "/l/" + n.Slug}
}

func fileLink(a *ent.Asset) Link {
	return Link{Kind: SubjectFile, Key: a.ID.String(), Name: a.Filename, Path: "/api/assets/" + a.Filename}
}

func categoryLink(c *ent.Category) *Link {
	if c == nil {
		return nil
	}
	return &Link{Kind: SubjectCategory, Key: c.ID.String(), Name: c.Name, Path: "/d/" + c.Slug}
}

func notFound(ctx context.Context) error {
	return fault.New("statistics subject not found", fctx.With(ctx), ftag.With(ftag.NotFound))
}

func (r *Repository) Subject(ctx context.Context, kind, key string, everything bool) (*Subject, error) {
	load := map[string]func(context.Context, string, bool) (*Subject, error){
		SubjectThread:   r.threadSubject,
		SubjectCategory: r.categorySubject,
		SubjectNode:     r.nodeSubject,
		SubjectFile:     r.fileSubject,
		SubjectMember:   r.memberSubject,
	}[kind]
	if load == nil {
		return nil, notFound(ctx)
	}

	s, err := load(ctx, key, everything)
	if ent.IsNotFound(err) {
		return nil, notFound(ctx)
	}
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return s, nil
}

func countAll(ctx context.Context, counts map[string]func(context.Context) (int, error)) (map[string]int64, error) {
	out := make(map[string]int64, len(counts))
	for name, count := range counts {
		n, err := count(ctx)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		out[name] = int64(n)
	}
	return out, nil
}

func fileLinks(files []*ent.Asset) []LinkCount {
	out := []LinkCount{}
	for _, a := range files {
		if a.ParentAssetID == nil && FileType(a.MimeType) != "image" {
			out = append(out, LinkCount{Link: fileLink(a), Sum: int64(a.Size)})
		}
	}
	return out
}

func (r *Repository) threadSubject(ctx context.Context, key string, everything bool) (*Subject, error) {
	id, err := xid.FromString(key)
	if err != nil {
		return nil, notFound(ctx)
	}

	query := r.db.Post.Query().Where(post.ID(id), post.RootPostIDIsNil(), post.DeletedAtIsNil())
	if !everything {
		query.Where(publicThread())
	}
	p, err := query.WithAuthor().WithCategory().WithAssets().Only(ctx)
	if err != nil {
		return nil, err
	}

	replies := func() *ent.PostQuery {
		return r.db.Post.Query().Where(post.RootPostID(id), post.DeletedAtIsNil())
	}
	facts, err := countAll(ctx, map[string]func(context.Context) (int, error){
		"replies": replies().Count,
		"likes": r.db.LikePost.Query().
			Where(likepost.HasPostWith(post.DeletedAtIsNil(), post.Or(post.ID(id), post.RootPostID(id)))).Count,
		"participants": r.db.Account.Query().
			Where(account.HasPostsWith(post.DeletedAtIsNil(), post.Or(post.ID(id), post.RootPostID(id)))).Count,
	})
	if err != nil {
		return nil, err
	}

	s := &Subject{
		Link:      threadLink(p),
		ID:        p.ID,
		CreatedAt: p.CreatedAt,
		Author:    memberLink(p.Edges.Author),
		Parent:    categoryLink(p.Edges.Category),
		Keys:      []string{p.ID.String()},
		Facts:     facts,
		Lists:     map[string][]LinkCount{"files": fileLinks(p.Edges.Assets)},
	}
	if facts["replies"] > 0 {
		s.LastAt = &p.LastReplyAt
	}
	return s, nil
}

func (r *Repository) categorySubject(ctx context.Context, key string, everything bool) (*Subject, error) {
	ids, slugs, _ := byMark([]string{key})
	query := r.db.Category.Query().Where(category.Or(category.IDIn(ids...), category.SlugIn(slugs...)))
	if !everything {
		query.Where(category.Hidden(false))
	}
	c, err := query.Only(ctx)
	if err != nil {
		return nil, err
	}

	thread := func() *ent.PostQuery {
		q := r.db.Post.Query().Where(
			post.CategoryID(c.ID), post.RootPostIDIsNil(), post.DeletedAtIsNil(),
			post.VisibilityNEQ(post.VisibilityDraft),
		)
		if !everything {
			q.Where(publicThread())
		}
		return q
	}
	facts, err := countAll(ctx, map[string]func(context.Context) (int, error){
		"threads": thread().Count,
		"replies": r.db.Post.Query().
			Where(
				post.RootPostIDNotNil(), post.DeletedAtIsNil(),
				post.HasRootWith(post.CategoryID(c.ID), post.DeletedAtIsNil()),
			).Count,
		"unanswered": thread().Where(post.Not(post.HasPostsWith(post.DeletedAtIsNil()))).Count,
	})
	if err != nil {
		return nil, err
	}

	rows, err := thread().Select(post.FieldID, post.FieldTitle, post.FieldSlug).All(ctx)
	if err != nil {
		return nil, err
	}
	threads := make([]LinkCount, len(rows))
	for i, p := range rows {
		threads[i] = LinkCount{Link: threadLink(p)}
	}

	s := &Subject{
		Link:      *categoryLink(c),
		ID:        c.ID,
		CreatedAt: c.CreatedAt,
		Keys:      contentKeys(c.ID, c.Slug),
		Facts:     facts,
		Lists:     map[string][]LinkCount{"threads": threads},
	}
	last, err := thread().Order(post.ByLastReplyAt(sql.OrderDesc())).First(ctx)
	if err == nil {
		s.LastAt = &last.LastReplyAt
	} else if !ent.IsNotFound(err) {
		return nil, err
	}
	return s, nil
}

func contentKeys(id xid.ID, slug string) []string {
	return []string{id.String(), id.String() + "-" + slug, slug}
}

func (r *Repository) nodeSubject(ctx context.Context, key string, everything bool) (*Subject, error) {
	ids, slugs, _ := byMark([]string{key})
	query := r.db.Node.Query().Where(node.Or(node.IDIn(ids...), node.SlugIn(slugs...)))
	if !everything {
		query.Where(node.VisibilityEQ(node.VisibilityPublished))
	}
	n, err := query.WithOwner().WithParent().WithAssets().Only(ctx)
	if err != nil {
		return nil, err
	}

	children := r.db.Node.Query().Where(node.ParentNodeID(n.ID))
	if !everything {
		children.Where(node.VisibilityEQ(node.VisibilityPublished))
	}
	facts, err := countAll(ctx, map[string]func(context.Context) (int, error){
		"versions": r.db.NodeVersion.Query().Where(nodeversion.NodeID(n.ID)).Count,
		"children": children.Count,
	})
	if err != nil {
		return nil, err
	}

	s := &Subject{
		Link:      nodeLink(n),
		ID:        n.ID,
		CreatedAt: n.CreatedAt,
		LastAt:    &n.UpdatedAt,
		Author:    memberLink(n.Edges.Owner),
		Keys:      contentKeys(n.ID, n.Slug),
		Facts:     facts,
		Lists:     map[string][]LinkCount{"files": fileLinks(n.Edges.Assets)},
	}
	if parent := n.Edges.Parent; parent != nil && (everything || parent.Visibility == node.VisibilityPublished) {
		link := nodeLink(parent)
		s.Parent = &link
	}
	return s, nil
}

func (r *Repository) fileSubject(ctx context.Context, key string, everything bool) (*Subject, error) {
	id, err := xid.FromString(key)
	if err != nil {
		return nil, notFound(ctx)
	}

	query := r.db.Asset.Query().Where(asset.ID(id))
	if !everything {
		query.Where(publicAsset())
	}
	a, err := query.
		WithOwner().
		WithPosts(func(pq *ent.PostQuery) {
			pq.Where(post.DeletedAtIsNil()).WithRoot().WithCategory()
			if !everything {
				pq.Where(post.Or(
					post.And(post.RootPostIDIsNil(), publicThread()),
					post.HasRootWith(post.DeletedAtIsNil(), publicThread()),
				))
			}
		}).
		WithNodes(func(nq *ent.NodeQuery) {
			if !everything {
				nq.Where(node.VisibilityEQ(node.VisibilityPublished))
			}
		}).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	used := []LinkCount{}
	seen := map[xid.ID]bool{}
	for _, p := range a.Edges.Posts {
		thread := p
		if p.RootPostID != nil {
			thread = p.Edges.Root
		}
		if thread != nil && !seen[thread.ID] {
			seen[thread.ID] = true
			used = append(used, LinkCount{Link: threadLink(thread)})
		}
	}
	for _, n := range a.Edges.Nodes {
		used = append(used, LinkCount{Link: nodeLink(n)})
	}

	return &Subject{
		Link:      fileLink(a),
		ID:        a.ID,
		CreatedAt: a.CreatedAt,
		Type:      FileType(a.MimeType),
		Author:    memberLink(a.Edges.Owner),
		Keys:      []string{a.ID.String()},
		Facts:     map[string]int64{"bytes": int64(a.Size)},
		Lists:     map[string][]LinkCount{"used_in": used},
	}, nil
}

func (r *Repository) memberSubject(ctx context.Context, key string, _ bool) (*Subject, error) {
	id, err := xid.FromString(key)
	if err != nil {
		return nil, notFound(ctx)
	}

	a, err := r.db.Account.Query().
		Where(account.ID(id), account.DeletedAtIsNil(), account.HandleNEQ(deletedPlaceholderHandle)).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	thread := func() *ent.PostQuery {
		return r.db.Post.Query().Where(
			post.AccountPosts(id), post.DeletedAtIsNil(), post.RootPostIDIsNil(),
			post.VisibilityNEQ(post.VisibilityDraft),
		)
	}
	reply := func() *ent.PostQuery {
		return r.db.Post.Query().Where(
			post.AccountPosts(id), post.DeletedAtIsNil(), post.RootPostIDNotNil(),
			post.HasRootWith(post.DeletedAtIsNil()),
		)
	}
	facts, err := countAll(ctx, map[string]func(context.Context) (int, error){
		"threads":     thread().Count,
		"replies":     reply().Count,
		"likes_given": r.db.LikePost.Query().Where(likepost.AccountID(id)).Count,
		"likes": r.db.LikePost.Query().
			Where(likepost.HasPostWith(post.AccountPosts(id), post.DeletedAtIsNil())).Count,
		"uploads":     r.db.Asset.Query().Where(asset.AccountID(id), asset.ParentAssetIDIsNil()).Count,
		"active_days": r.db.AccountActivity.Query().Where(accountactivity.AccountID(id)).Count,
	})
	if err != nil {
		return nil, err
	}

	categories, err := r.writtenIn(ctx, thread(), reply())
	if err != nil {
		return nil, err
	}

	s := &Subject{
		Link:      Link{Kind: SubjectMember, Key: a.ID.String(), Name: a.Name, Path: "/m/" + a.Handle},
		ID:        a.ID,
		CreatedAt: a.CreatedAt,
		Metadata:  a.Metadata,
		Facts:     facts,
		Lists:     map[string][]LinkCount{"categories": categories},
	}
	last, err := r.db.AccountActivity.Query().
		Where(accountactivity.AccountID(id)).
		Order(accountactivity.ByLastSeenAt(sql.OrderDesc())).
		First(ctx)
	if err == nil {
		s.LastAt = &last.LastSeenAt
	} else if !ent.IsNotFound(err) {
		return nil, err
	}
	return s, nil
}

func (r *Repository) writtenIn(ctx context.Context, threads, replies *ent.PostQuery) ([]LinkCount, error) {
	counts := map[xid.ID]*LinkCount{}
	add := func(c *ent.Category) {
		if c == nil {
			return
		}
		if counts[c.ID] == nil {
			counts[c.ID] = &LinkCount{Link: *categoryLink(c)}
		}
		counts[c.ID].Count++
	}

	rows, err := threads.Select(post.FieldID, post.FieldCategoryID).WithCategory().All(ctx)
	if err != nil {
		return nil, err
	}
	for _, p := range rows {
		add(p.Edges.Category)
	}

	rows, err = replies.
		Select(post.FieldID, post.FieldRootPostID).
		WithRoot(func(pq *ent.PostQuery) {
			pq.Select(post.FieldID, post.FieldCategoryID).WithCategory()
		}).
		All(ctx)
	if err != nil {
		return nil, err
	}
	for _, p := range rows {
		if p.Edges.Root != nil {
			add(p.Edges.Root.Edges.Category)
		}
	}

	out := make([]LinkCount, 0, len(counts))
	for _, c := range counts {
		out = append(out, *c)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

func (r *Repository) ActivityOf(ctx context.Context, id xid.ID, from, to string) ([]ActivityRow, error) {
	rows, err := r.db.AccountActivity.Query().
		Where(accountactivity.AccountID(id), accountactivity.DayGTE(from), accountactivity.DayLTE(to)).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make([]ActivityRow, len(rows))
	for i, row := range rows {
		out[i] = ActivityRow{
			ActivityKey: ActivityKey{AccountID: row.AccountID, Day: row.Day},
			Activity:    mapActivity(row),
		}
	}
	return out, nil
}

// Moments are the times something happened within a subject, per metric.
func (r *Repository) Moments(ctx context.Context, s *Subject, from, to time.Time) (map[string][]time.Time, error) {
	posts := map[string]*ent.PostQuery{}
	likes := map[string]*ent.LikePostQuery{}

	switch s.Kind {
	case SubjectThread:
		posts["reply"] = r.db.Post.Query().Where(post.RootPostID(s.ID), post.DeletedAtIsNil())
		likes["like"] = r.db.LikePost.Query().
			Where(likepost.HasPostWith(post.DeletedAtIsNil(), post.Or(post.ID(s.ID), post.RootPostID(s.ID))))
	case SubjectMember:
		posts["thread"] = r.db.Post.Query().Where(
			post.AccountPosts(s.ID), post.DeletedAtIsNil(), post.RootPostIDIsNil(),
			post.VisibilityNEQ(post.VisibilityDraft),
		)
		posts["reply"] = r.db.Post.Query().Where(
			post.AccountPosts(s.ID), post.DeletedAtIsNil(), post.RootPostIDNotNil(),
			post.HasRootWith(post.DeletedAtIsNil()),
		)
		likes["like"] = r.db.LikePost.Query().
			Where(likepost.HasPostWith(post.AccountPosts(s.ID), post.DeletedAtIsNil()))
	}

	type row struct {
		CreatedAt time.Time `json:"created_at"`
	}
	out := map[string][]time.Time{}
	read := func(metric string, q scanner) error {
		rows := []row{}
		if err := q.Scan(ctx, &rows); err != nil {
			return fault.Wrap(err, fctx.With(ctx))
		}
		out[metric] = make([]time.Time, len(rows))
		for i, v := range rows {
			out[metric][i] = v.CreatedAt
		}
		return nil
	}

	for metric, q := range posts {
		if err := read(metric, q.Where(post.CreatedAtGTE(from), post.CreatedAtLT(to)).Select(post.FieldCreatedAt)); err != nil {
			return nil, err
		}
	}
	for metric, q := range likes {
		if err := read(metric, q.Where(likepost.CreatedAtGTE(from), likepost.CreatedAtLT(to)).Select(likepost.FieldCreatedAt)); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// FindSubjects looks for content and, if everything may be seen, members by
// their name.
func (r *Repository) FindSubjects(ctx context.Context, q string, limit int, everything bool) ([]Link, error) {
	out := []Link{}

	if everything {
		members, err := r.db.Account.Query().
			Where(
				account.Or(account.NameContainsFold(q), account.HandleContainsFold(q)),
				account.DeletedAtIsNil(),
				account.HandleNEQ(deletedPlaceholderHandle),
				account.Not(account.HandleHasPrefix(anonymisedHandlePrefix)),
			).
			Order(account.ByName()).Limit(limit).All(ctx)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		for _, a := range members {
			out = append(out, *memberLink(a))
		}
	}

	categories := r.db.Category.Query().Where(category.NameContainsFold(q))
	threads := r.db.Post.Query().Where(
		post.TitleContainsFold(q), post.RootPostIDIsNil(), post.DeletedAtIsNil(),
		post.VisibilityNEQ(post.VisibilityDraft),
	)
	nodes := r.db.Node.Query().Where(node.NameContainsFold(q))
	files := r.db.Asset.Query().Where(asset.FilenameContainsFold(mark.Slugify(q)), asset.ParentAssetIDIsNil())
	if !everything {
		categories.Where(category.Hidden(false))
		threads.Where(publicThread())
		nodes.Where(node.VisibilityEQ(node.VisibilityPublished))
		files.Where(publicAsset())
	}

	cs, err := categories.Order(category.ByName()).Limit(limit).All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	for _, c := range cs {
		out = append(out, *categoryLink(c))
	}

	ts, err := threads.Order(post.ByLastReplyAt(sql.OrderDesc())).Limit(limit).
		Select(post.FieldID, post.FieldTitle, post.FieldSlug).All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	for _, p := range ts {
		out = append(out, threadLink(p))
	}

	ns, err := nodes.Order(node.ByName()).Limit(limit).
		Select(node.FieldID, node.FieldName, node.FieldSlug).All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	for _, n := range ns {
		out = append(out, nodeLink(n))
	}

	fs, err := files.Order(asset.ByCreatedAt(sql.OrderDesc())).Limit(limit).
		Select(asset.FieldID, asset.FieldFilename).All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	for _, a := range fs {
		out = append(out, fileLink(a))
	}

	return out, nil
}

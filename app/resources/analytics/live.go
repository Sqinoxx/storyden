package analytics

import (
	"context"
	"sort"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/mark"
	"github.com/Southclaws/storyden/internal/ent"
	"github.com/Southclaws/storyden/internal/ent/account"
	"github.com/Southclaws/storyden/internal/ent/accountactivity"
	"github.com/Southclaws/storyden/internal/ent/listing"
	"github.com/Southclaws/storyden/internal/ent/node"
	"github.com/Southclaws/storyden/internal/ent/nodeversion"
	"github.com/Southclaws/storyden/internal/ent/post"
)

// Happening is something everybody can see in the forum anyway.
type Happening struct {
	Kind string
	At   time.Time
	Name string
	Path string

	TargetKind string
	TargetKey  string
}

const (
	HappeningThread      = "thread"
	HappeningReply       = "reply"
	HappeningSignup      = "signup"
	HappeningLibraryEdit = "library_edit"
	HappeningListing     = "listing"
)

func (r *Repository) Happenings(ctx context.Context, since time.Time, limit int, everything bool) ([]Happening, error) {
	out := []Happening{}

	for _, load := range []func(context.Context, time.Time, int, bool) ([]Happening, error){
		r.recentThreads, r.recentReplies, r.recentSignups, r.recentLibraryEdits, r.recentListings,
	} {
		part, err := load(ctx, since, limit, everything)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		out = append(out, part...)
	}

	sort.SliceStable(out, func(i, j int) bool { return out[i].At.After(out[j].At) })
	return out[:min(len(out), limit)], nil
}

func threadPath(p *ent.Post) string {
	return "/t/" + mark.NewMark(p.ID, p.Slug).String()
}

func (r *Repository) recentThreads(ctx context.Context, since time.Time, limit int, everything bool) ([]Happening, error) {
	query := r.db.Post.Query().Where(
		post.RootPostIDIsNil(),
		post.DeletedAtIsNil(),
		post.VisibilityNEQ(post.VisibilityDraft),
		post.CreatedAtGTE(since),
	)
	if !everything {
		query.Where(publicThread())
	}

	rows, err := query.
		Order(post.ByCreatedAt(sql.OrderDesc())).
		Limit(limit).
		Select(post.FieldID, post.FieldCreatedAt, post.FieldTitle, post.FieldSlug).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make([]Happening, len(rows))
	for i, p := range rows {
		out[i] = Happening{
			Kind: HappeningThread, At: p.CreatedAt, Name: p.Title, Path: threadPath(p),
			TargetKind: "thread", TargetKey: p.ID.String(),
		}
	}
	return out, nil
}

func (r *Repository) recentReplies(ctx context.Context, since time.Time, limit int, everything bool) ([]Happening, error) {
	query := r.db.Post.Query().Where(
		post.RootPostIDNotNil(),
		post.DeletedAtIsNil(),
		post.CreatedAtGTE(since),
		post.HasRootWith(post.DeletedAtIsNil()),
	)
	if !everything {
		query.Where(post.VisibilityEQ(post.VisibilityPublished), post.HasRootWith(publicThread()))
	}

	rows, err := query.
		Order(post.ByCreatedAt(sql.OrderDesc())).
		Limit(limit).
		Select(post.FieldID, post.FieldCreatedAt, post.FieldRootPostID).
		WithRoot(func(pq *ent.PostQuery) {
			pq.Select(post.FieldID, post.FieldTitle, post.FieldSlug)
		}).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := []Happening{}
	for _, p := range rows {
		root := p.Edges.Root
		if root == nil {
			continue
		}
		out = append(out, Happening{
			Kind: HappeningReply, At: p.CreatedAt, Name: root.Title, Path: threadPath(root),
			TargetKind: "thread", TargetKey: root.ID.String(),
		})
	}
	return out, nil
}

func (r *Repository) recentSignups(ctx context.Context, since time.Time, limit int, _ bool) ([]Happening, error) {
	rows, err := r.db.Account.Query().
		Where(
			account.CreatedAtGTE(since),
			account.DeletedAtIsNil(),
			account.KindNEQ(account.KindBot),
			account.HandleNEQ(deletedPlaceholderHandle),
			account.Not(account.HandleHasPrefix(anonymisedHandlePrefix)),
		).
		Order(account.ByCreatedAt(sql.OrderDesc())).
		Limit(limit).
		Select(account.FieldID, account.FieldCreatedAt, account.FieldName, account.FieldHandle).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make([]Happening, len(rows))
	for i, a := range rows {
		out[i] = Happening{
			Kind: HappeningSignup, At: a.CreatedAt, Name: a.Name, Path: "/m/" + a.Handle,
			TargetKind: "member", TargetKey: a.ID.String(),
		}
	}
	return out, nil
}

func (r *Repository) recentLibraryEdits(ctx context.Context, since time.Time, limit int, everything bool) ([]Happening, error) {
	query := r.db.NodeVersion.Query().Where(nodeversion.CreatedAtGTE(since), nodeversion.StatusNEQ(nodeversion.StatusDraft))
	if !everything {
		query.Where(nodeversion.HasNodeWith(node.VisibilityEQ(node.VisibilityPublished)))
	}

	rows, err := query.
		Order(nodeversion.ByCreatedAt(sql.OrderDesc())).
		Limit(limit).
		Select(nodeversion.FieldID, nodeversion.FieldCreatedAt, nodeversion.FieldNodeID).
		WithNode(func(nq *ent.NodeQuery) {
			nq.Select(node.FieldID, node.FieldName, node.FieldSlug)
		}).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := []Happening{}
	for _, v := range rows {
		n := v.Edges.Node
		if n == nil {
			continue
		}
		out = append(out, Happening{
			Kind: HappeningLibraryEdit, At: v.CreatedAt, Name: n.Name, Path: "/l/" + n.Slug,
			TargetKind: "node", TargetKey: n.ID.String(),
		})
	}
	return out, nil
}

func (r *Repository) recentListings(ctx context.Context, since time.Time, limit int, _ bool) ([]Happening, error) {
	rows, err := r.db.Listing.Query().
		Where(listing.CreatedAtGTE(since), listing.DeletedAtIsNil(), listing.StatusEQ(listing.StatusActive)).
		Order(listing.ByCreatedAt(sql.OrderDesc())).
		Limit(limit).
		Select(listing.FieldID, listing.FieldCreatedAt, listing.FieldTitle, listing.FieldSlug).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make([]Happening, len(rows))
	for i, l := range rows {
		out[i] = Happening{Kind: HappeningListing, At: l.CreatedAt, Name: l.Title, Path: "/flohmarkt/" + l.Slug}
	}
	return out, nil
}

// Attendance is a member and what is known about their day.
type Attendance struct {
	AccountID xid.ID
	Name      string
	Handle    string
	Activity  Activity
}

func (r *Repository) AttendanceOn(ctx context.Context, day string) ([]Attendance, error) {
	rows, err := r.db.AccountActivity.Query().
		Where(
			accountactivity.Day(day),
			accountactivity.HasAccountWith(account.DeletedAtIsNil(), account.KindNEQ(account.KindBot)),
		).
		Order(accountactivity.ByLastSeenAt(sql.OrderDesc())).
		WithAccount(func(aq *ent.AccountQuery) {
			aq.Select(account.FieldID, account.FieldName, account.FieldHandle)
		}).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := []Attendance{}
	for _, row := range rows {
		a := row.Edges.Account
		if a == nil {
			continue
		}
		out = append(out, Attendance{
			AccountID: a.ID,
			Name:      a.Name,
			Handle:    a.Handle,
			Activity:  mapActivity(row),
		})
	}
	return out, nil
}

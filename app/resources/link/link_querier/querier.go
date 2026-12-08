package link_querier

import (
	"context"
	"math"

	"github.com/Southclaws/dt"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/opt"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/account/role/role_hydrate"
	"github.com/Southclaws/storyden/app/resources/library"
	"github.com/Southclaws/storyden/app/resources/link"
	"github.com/Southclaws/storyden/app/resources/link/link_ref"
	"github.com/Southclaws/storyden/internal/ent"
	link_ent "github.com/Southclaws/storyden/internal/ent/link"
	ent_node "github.com/Southclaws/storyden/internal/ent/node"
	ent_post "github.com/Southclaws/storyden/internal/ent/post"
	"github.com/Southclaws/storyden/internal/ent/predicate"
)

type LinkQuerier struct {
	db          *ent.Client
	roleQuerier *role_hydrate.Hydrator
}

func New(db *ent.Client, roleQuerier *role_hydrate.Hydrator) *LinkQuerier {
	return &LinkQuerier{
		db:          db,
		roleQuerier: roleQuerier,
	}
}

type Result struct {
	PageSize    int
	Results     int
	TotalPages  int
	CurrentPage int
	NextPage    opt.Optional[int]
	Links       []*link_ref.LinkRef
}

type Filter func(*ent.LinkQuery)

func WithURL(s string) Filter {
	return func(lq *ent.LinkQuery) {
		lq.Where(link_ent.URLContainsFold(s))
	}
}

func WithKeyword(s string) Filter {
	return func(lq *ent.LinkQuery) {
		lq.Where(link_ent.Or(
			link_ent.TitleContainsFold(s),
			link_ent.DescriptionContainsFold(s),
			link_ent.URLContainsFold(s),
		))
	}
}

type Viewer struct {
	AccountID      opt.Optional[account.AccountID]
	CanReviewNodes bool
	CanReviewPosts bool
}

func (v Viewer) nodePredicate() predicate.Node {
	visible := ent_node.VisibilityEQ(ent_node.VisibilityPublished)

	if id, ok := v.AccountID.Get(); ok {
		if v.CanReviewNodes {
			visible = ent_node.Or(
				ent_node.AccountID(xid.ID(id)),
				ent_node.VisibilityIn(ent_node.VisibilityPublished, ent_node.VisibilityReview),
			)
		} else {
			visible = ent_node.Or(
				ent_node.AccountID(xid.ID(id)),
				ent_node.VisibilityEQ(ent_node.VisibilityPublished),
			)
		}
	}

	return ent_node.And(ent_node.DeletedAtIsNil(), visible)
}

func (v Viewer) postPredicate() predicate.Post {
	visible := ent_post.VisibilityEQ(ent_post.VisibilityPublished)

	if id, ok := v.AccountID.Get(); ok {
		if v.CanReviewPosts {
			visible = ent_post.Or(
				ent_post.AccountPosts(xid.ID(id)),
				ent_post.VisibilityIn(ent_post.VisibilityPublished, ent_post.VisibilityReview),
			)
		} else {
			visible = ent_post.Or(
				ent_post.AccountPosts(xid.ID(id)),
				ent_post.VisibilityEQ(ent_post.VisibilityPublished),
			)
		}
	}

	return ent_post.And(ent_post.DeletedAtIsNil(), visible)
}

func (d *LinkQuerier) Get(ctx context.Context, slug string, viewer Viewer) (*link.Link, error) {
	postVisible := viewer.postPredicate()

	query := d.db.Link.Query().
		Where(link_ent.SlugEqualFold(slug)).
		WithAssets().
		WithPrimaryImage().
		WithFaviconImage().
		WithPosts(func(pq *ent.PostQuery) {
			pq.Where(
				postVisible,
				ent_post.Or(
					ent_post.RootPostIDIsNil(),
					ent_post.HasRootWith(postVisible),
				),
			)
			pq.WithAuthor()
			pq.WithCategory()
			pq.WithRoot()
		}).
		WithNodes(func(nq *ent.NodeQuery) {
			nq.Where(viewer.nodePredicate())
			nq.WithOwner()
		})

	r, err := query.First(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if err := d.roleQuerier.HydrateRoleEdges(ctx, roleHydrationTargets(r)...); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	link, err := link.Map(r)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return link, nil
}

func roleHydrationTargets(r *ent.Link) []*ent.Account {
	targets := make([]*ent.Account, 0, len(r.Edges.Posts)+len(r.Edges.Nodes))

	for _, p := range r.Edges.Posts {
		if p != nil && p.Edges.Author != nil {
			targets = append(targets, p.Edges.Author)
		}
	}

	for _, n := range r.Edges.Nodes {
		targets = append(targets, library.RoleHydrationTargetsFromNode(n)...)
	}

	return targets
}

func (d *LinkQuerier) GetByID(ctx context.Context, id link.LinkID) (*link_ref.LinkRef, error) {
	r, err := d.db.Link.Query().
		WithAssets().
		Where(link_ent.ID(xid.ID(id))).
		First(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	link := link_ref.Map(r)

	return link, nil
}

func (d *LinkQuerier) Search(ctx context.Context, page int, size int, filters ...Filter) (*Result, error) {
	total, err := d.db.Link.Query().Count(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	query := d.db.Link.Query().
		WithPrimaryImage().
		WithFaviconImage().
		Limit(size + 1).
		Offset(page * size).
		Order(ent.Desc(link_ent.FieldCreatedAt))

	for _, fn := range filters {
		fn(query)
	}

	query.WithAssets()

	r, err := query.All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	isNextPage := len(r) >= size
	nextPage := opt.NewSafe(page+1, isNextPage)

	if isNextPage {
		r = r[:len(r)-1]
	}

	links := dt.Map(r, link_ref.Map)

	return &Result{
		PageSize:    size,
		Results:     len(links),
		TotalPages:  int(math.Ceil(float64(total) / float64(size))),
		CurrentPage: page,
		NextPage:    nextPage,
		Links:       links,
	}, nil
}

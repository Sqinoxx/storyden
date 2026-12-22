package trash

import (
	"context"
	"slices"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/Southclaws/dt"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/ftag"
	"github.com/Southclaws/opt"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/account/role/role_hydrate"
	"github.com/Southclaws/storyden/app/resources/datagraph"
	"github.com/Southclaws/storyden/app/resources/library"
	"github.com/Southclaws/storyden/app/resources/pagination"
	"github.com/Southclaws/storyden/app/resources/profile"
	"github.com/Southclaws/storyden/internal/ent"
	ent_account "github.com/Southclaws/storyden/internal/ent/account"
	ent_listing "github.com/Southclaws/storyden/internal/ent/listing"
	ent_node "github.com/Southclaws/storyden/internal/ent/node"
	ent_post "github.com/Southclaws/storyden/internal/ent/post"
	"github.com/Southclaws/storyden/internal/ent/predicate"
	"github.com/Southclaws/storyden/internal/infrastructure/db/softdelete"
)

var ErrNotFound = fault.New("item is not in the trash", ftag.With(ftag.NotFound))

type Repository struct {
	db    *ent.Client
	roles *role_hydrate.Hydrator
}

func New(db *ent.Client, roles *role_hydrate.Hydrator) *Repository {
	return &Repository{db: db, roles: roles}
}

type row struct {
	item      Item
	owner     *ent.Account
	deletedBy xid.ID
}

func (r *Repository) List(ctx context.Context, v Viewer, scope Scope, page pagination.Parameters) (*pagination.Result[*Item], error) {
	ctx = softdelete.Include(ctx)

	posts := r.db.Post.Query().Where(postAccess(v)...)
	nodes := r.db.Node.Query().Where(nodeAccess(v)...)
	listings := r.db.Listing.Query().Where(listingAccess(v)...)

	if scope.OnlyOwnDeletions {
		me := xid.ID(v.AccountID)
		posts.Where(ent_post.DeletedBy(me))
		nodes.Where(ent_node.DeletedBy(me))
		listings.Where(ent_listing.DeletedBy(me))
	}

	total := 0
	for _, count := range []func(context.Context) (int, error){posts.Count, nodes.Count, listings.Count} {
		n, err := count(ctx)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		total += n
	}

	// Every kind may fill the page by itself, so read up to the end of the page
	// from each of them and merge.
	limit := page.Offset() + page.Limit()
	newest := sql.OrderDesc()

	rows, err := r.collect(ctx,
		posts.Order(ent_post.ByDeletedAt(newest), ent_post.ByID(newest)).Limit(limit),
		nodes.Order(ent_node.ByDeletedAt(newest), ent_node.ByID(newest)).Limit(limit),
		listings.Order(ent_listing.ByDeletedAt(newest), ent_listing.ByID(newest)).Limit(limit),
	)
	if err != nil {
		return nil, err
	}

	slices.SortFunc(rows, func(a, b row) int {
		if c := b.item.DeletedAt.Compare(a.item.DeletedAt); c != 0 {
			return c
		}
		return b.item.ID.Compare(a.item.ID)
	})

	rows = rows[min(page.Offset(), len(rows)):min(limit, len(rows))]

	items, err := r.hydrate(ctx, rows)
	if err != nil {
		return nil, err
	}

	result := pagination.NewPageResult(page, total, items)

	return &result, nil
}

func (r *Repository) Get(ctx context.Context, v Viewer, id xid.ID) (*Item, error) {
	ctx = softdelete.Include(ctx)

	rows, err := r.collect(ctx,
		r.db.Post.Query().Where(postAccess(v)...).Where(ent_post.ID(id)),
		r.db.Node.Query().Where(nodeAccess(v)...).Where(ent_node.ID(id)),
		r.db.Listing.Query().Where(listingAccess(v)...).Where(ent_listing.ID(id)),
	)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fault.Wrap(ErrNotFound, fctx.With(ctx))
	}

	items, err := r.hydrate(ctx, rows)
	if err != nil {
		return nil, err
	}

	return items[0], nil
}

func (r *Repository) collect(ctx context.Context, pq *ent.PostQuery, nq *ent.NodeQuery, lq *ent.ListingQuery) ([]row, error) {
	posts, err := pq.WithAuthor().WithRoot().All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	nodes, err := nq.WithOwner().All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	listings, err := lq.WithOwner().All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return slices.Concat(
		dt.Map(posts, mapPost),
		dt.Map(nodes, mapNode),
		dt.Map(listings, mapListing),
	), nil
}

func mapPost(p *ent.Post) row {
	item := Item{
		ID:          p.ID,
		Kind:        datagraph.KindThread,
		Slug:        p.Slug,
		Title:       p.Title,
		Description: p.Short,
		Published:   p.Visibility == ent_post.VisibilityPublished,
		DeletedAt:   *p.DeletedAt,
	}
	if root := p.Edges.Root; root != nil {
		item.Kind = datagraph.KindReply
		item.Slug = root.Slug
		item.Title = root.Title
		item.ThreadID = opt.New(root.ID)
	}

	return row{item: item, owner: p.Edges.Author, deletedBy: *p.DeletedBy}
}

func mapNode(n *ent.Node) row {
	return row{
		item: Item{
			ID:          n.ID,
			Kind:        datagraph.KindNode,
			Slug:        library.OriginalSlug(n.ID, n.Slug),
			Title:       n.Name,
			Description: opt.NewPtr(n.Description).OrZero(),
			Published:   n.Visibility == ent_node.VisibilityPublished,
			DeletedAt:   *n.DeletedAt,
		},
		owner:     n.Edges.Owner,
		deletedBy: *n.DeletedBy,
	}
}

func mapListing(l *ent.Listing) row {
	return row{
		item: Item{
			ID:          l.ID,
			Kind:        datagraph.KindListing,
			Slug:        l.Slug,
			Title:       l.Title,
			Description: l.Description,
			Published:   true,
			DeletedAt:   *l.DeletedAt,
		},
		owner:     l.Edges.Owner,
		deletedBy: *l.DeletedBy,
	}
}

func (r *Repository) hydrate(ctx context.Context, rows []row) ([]*Item, error) {
	deleterIDs := dt.Map(rows, func(r row) xid.ID { return r.deletedBy })

	accounts, err := r.db.Account.Query().Where(ent_account.IDIn(deleterIDs...)).All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	deleters := make(map[xid.ID]*ent.Account, len(accounts))
	for _, a := range accounts {
		deleters[a.ID] = a
	}

	owners := dt.Map(rows, func(r row) *ent.Account { return r.owner })
	if err := r.roles.HydrateRoleEdges(ctx, slices.Concat(owners, accounts)...); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return dt.MapErr(rows, func(r row) (*Item, error) {
		item := r.item

		owner, err := profile.MapRef(r.owner)
		if err != nil {
			return nil, err
		}
		item.Owner = *owner

		if d, ok := deleters[r.deletedBy]; ok {
			ref, err := profile.MapRef(d)
			if err != nil {
				return nil, err
			}
			item.DeletedBy = opt.New(*ref)
		}

		return &item, nil
	})
}

func postAccess(v Viewer) []predicate.Post {
	me := xid.ID(v.AccountID)

	access := ent_post.And(ent_post.DeletedBy(me), ent_post.AccountPosts(me))
	if v.ManagePosts {
		access = ent_post.Or(access, ent_post.VisibilityIn(ent_post.VisibilityPublished, ent_post.VisibilityReview))
	}

	predicates := []predicate.Post{
		access,
		ent_post.DeletedByNotNil(),
		ent_post.DeletedAtGT(time.Now().Add(-Retention)),
		ent_post.Or(ent_post.RootPostIDIsNil(), ent_post.HasRootWith(ent_post.DeletedAtIsNil())),
	}
	if len(v.HiddenCategories) > 0 {
		hidden := ent_post.CategoryIDIn(v.HiddenCategories...)
		predicates = append(predicates,
			ent_post.Or(ent_post.CategoryIDIsNil(), ent_post.CategoryIDNotIn(v.HiddenCategories...)),
			ent_post.Not(ent_post.HasRootWith(hidden)),
		)
	}

	return predicates
}

func nodeAccess(v Viewer) []predicate.Node {
	me := xid.ID(v.AccountID)

	access := ent_node.And(ent_node.DeletedBy(me), ent_node.AccountID(me))
	if v.ManageLibrary {
		access = ent_node.Or(access, ent_node.VisibilityIn(ent_node.VisibilityPublished, ent_node.VisibilityReview))
	}

	return []predicate.Node{
		access,
		ent_node.DeletedByNotNil(),
		ent_node.DeletedAtGT(time.Now().Add(-Retention)),
	}
}

func listingAccess(v Viewer) []predicate.Listing {
	me := xid.ID(v.AccountID)

	predicates := []predicate.Listing{
		ent_listing.DeletedByNotNil(),
		ent_listing.DeletedAtGT(time.Now().Add(-Retention)),
	}
	if !v.ManageListings {
		predicates = append(predicates, ent_listing.DeletedBy(me), ent_listing.AccountID(me))
	}

	return predicates
}

package notify_querier

import (
	"context"
	"log/slog"

	"github.com/Southclaws/dt"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/opt"
	"github.com/rs/xid"
	"github.com/samber/lo"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/account/notification"
	"github.com/Southclaws/storyden/app/resources/account/role/role_hydrate"
	"github.com/Southclaws/storyden/app/resources/datagraph"
	"github.com/Southclaws/storyden/app/resources/library"
	"github.com/Southclaws/storyden/app/resources/library/node_querier"
	"github.com/Southclaws/storyden/app/resources/listing"
	"github.com/Southclaws/storyden/app/resources/listing/listing_repo"
	"github.com/Southclaws/storyden/app/resources/post"
	"github.com/Southclaws/storyden/app/resources/post/post_search"
	"github.com/Southclaws/storyden/app/resources/profile"
	"github.com/Southclaws/storyden/app/resources/profile/profile_querier"
	"github.com/Southclaws/storyden/internal/ent"
	entnotification "github.com/Southclaws/storyden/internal/ent/notification"
)

type Querier struct {
	db             *ent.Client
	postSearcher   post_search.Repository
	nodeQuerier    *node_querier.Querier
	roleQuerier    *role_hydrate.Hydrator
	profileQuerier *profile_querier.Querier
	listingRepo    *listing_repo.Repository
	logger         *slog.Logger
}

func New(
	db *ent.Client,
	postSearcher post_search.Repository,
	nodeQuerier *node_querier.Querier,
	roleQuerier *role_hydrate.Hydrator,
	profileQuerier *profile_querier.Querier,
	listingRepo *listing_repo.Repository,
	logger *slog.Logger,
) *Querier {
	return &Querier{
		db:             db,
		postSearcher:   postSearcher,
		nodeQuerier:    nodeQuerier,
		roleQuerier:    roleQuerier,
		profileQuerier: profileQuerier,
		listingRepo:    listingRepo,
		logger:         logger,
	}
}

func (n *Querier) ListNotifications(ctx context.Context, accountID account.AccountID, read opt.Optional[bool]) (notification.Notifications, error) {
	q := n.db.Notification.Query().
		Where(entnotification.OwnerAccountID(xid.ID(accountID)))

	if r, ok := read.Get(); ok {
		q.Where(entnotification.Read(r))
	}

	r, err := q.
		Order(ent.Desc(entnotification.FieldCreatedAt)).
		WithSource().
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	roleTargets := make([]*ent.Account, 0, len(r))
	for _, row := range r {
		if row.Edges.Source != nil {
			roleTargets = append(roleTargets, row.Edges.Source)
		}
	}
	if err := n.roleQuerier.HydrateRoleEdges(ctx, roleTargets...); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	refs, err := dt.MapErr(r, notification.Map)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	ns, err := n.hydrateRefs(ctx, refs)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return ns, nil
}

func (n *Querier) hydrateRefs(ctx context.Context, refs notification.NotificationRefs) (notification.Notifications, error) {
	grouped := lo.GroupBy(refs, func(n *notification.NotificationRef) datagraph.Kind {
		return n.ItemRef.OrZero().Kind
	})

	pids := dt.Map(grouped[datagraph.KindPost], func(n *notification.NotificationRef) post.ID {
		return post.ID(n.ItemRef.OrZero().ID)
	})
	posts, err := n.postSearcher.GetMany(ctx, pids...)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	pg := lo.KeyBy(posts, func(p *post.Post) post.ID { return p.ID })

	nodeIDs := dt.Map(grouped[datagraph.KindNode], func(n *notification.NotificationRef) library.NodeID {
		return library.NodeID(n.ItemRef.OrZero().ID)
	})
	nodes, err := n.nodeQuerier.ProbeMany(ctx, nodeIDs...)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	nodeLookup := lo.KeyBy(nodes, func(n *library.Node) library.NodeID { return library.NodeID(n.GetID()) })

	profileIDs := dt.Map(grouped[datagraph.KindProfile], func(n *notification.NotificationRef) account.AccountID {
		return account.AccountID(n.ItemRef.OrZero().ID)
	})
	profiles, err := n.profileQuerier.GetMany(ctx, profileIDs...)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	profileLookup := lo.KeyBy(profiles, func(p *profile.Public) account.AccountID { return p.ID })

	listingIDs := dt.Map(grouped[datagraph.KindListing], func(n *notification.NotificationRef) listing.ID {
		return listing.ID(n.ItemRef.OrZero().ID)
	})
	listings, err := n.listingRepo.GetMany(ctx, listingIDs...)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	listingLookup := lo.KeyBy(listings, func(l *listing.Listing) listing.ID { return l.ID })

	ns := dt.Map(refs, func(r *notification.NotificationRef) *notification.Notification {
		itemRef, hasItem := r.ItemRef.Get()
		if !hasItem {
			return &notification.Notification{
				ID:     r.ID,
				Event:  r.Event,
				Source: r.Source,
				Time:   r.Time,
				Read:   r.Read,
			}
		}

		switch itemRef.Kind {
		case datagraph.KindPost:
			p := pg[post.ID(itemRef.ID)]

			if p == nil {
				// Post was deleted, skip.
				return nil
			}

			return &notification.Notification{
				ID:     r.ID,
				Event:  r.Event,
				Item:   p,
				Source: r.Source,
				Time:   r.Time,
				Read:   r.Read,
			}
		case datagraph.KindNode:
			node := nodeLookup[library.NodeID(itemRef.ID)]
			if node == nil {
				return nil
			}

			return &notification.Notification{
				ID:     r.ID,
				Event:  r.Event,
				Item:   node,
				Source: r.Source,
				Time:   r.Time,
				Read:   r.Read,
			}
		case datagraph.KindProfile:
			p := profileLookup[account.AccountID(itemRef.ID)]
			if p == nil {
				return nil
			}

			return &notification.Notification{
				ID:     r.ID,
				Event:  r.Event,
				Item:   p,
				Source: r.Source,
				Time:   r.Time,
				Read:   r.Read,
			}
		case datagraph.KindListing:
			l := listingLookup[listing.ID(itemRef.ID)]
			if l == nil {
				return nil
			}

			return &notification.Notification{
				ID:     r.ID,
				Event:  r.Event,
				Item:   l,
				Source: r.Source,
				Time:   r.Time,
				Read:   r.Read,
			}
		default:
			n.logger.Warn("unsupported notification datagraph kind",
				slog.String("notification_id", r.ID.String()),
				slog.String("kind", itemRef.Kind.String()),
			)
		}

		return &notification.Notification{
			ID:     r.ID,
			Event:  r.Event,
			Source: r.Source,
			Time:   r.Time,
			Read:   r.Read,
		}
	})

	ns = dt.Filter(ns, func(n *notification.Notification) bool {
		return n != nil
	})

	return ns, nil
}

func (n *Querier) Hydrate(ctx context.Context, ref *notification.NotificationRef) (*notification.Notification, bool, error) {
	ns, err := n.hydrateRefs(ctx, notification.NotificationRefs{ref})
	if err != nil {
		return nil, false, fault.Wrap(err, fctx.With(ctx))
	}
	if len(ns) == 0 || ns[0] == nil {
		return nil, false, nil
	}
	return ns[0], true, nil
}

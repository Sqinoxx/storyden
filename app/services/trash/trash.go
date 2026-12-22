package trash

import (
	"context"
	"log/slog"
	"time"

	"github.com/Southclaws/dt"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/rs/xid"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/datagraph"
	"github.com/Southclaws/storyden/app/resources/library"
	"github.com/Southclaws/storyden/app/resources/library/node_cache"
	"github.com/Southclaws/storyden/app/resources/library/node_writer"
	"github.com/Southclaws/storyden/app/resources/message"
	"github.com/Southclaws/storyden/app/resources/pagination"
	"github.com/Southclaws/storyden/app/resources/post"
	"github.com/Southclaws/storyden/app/resources/post/category"
	"github.com/Southclaws/storyden/app/resources/post/thread_cache"
	"github.com/Southclaws/storyden/app/resources/rbac"
	"github.com/Southclaws/storyden/app/resources/trash"
	"github.com/Southclaws/storyden/app/services/access/access_check"
	"github.com/Southclaws/storyden/app/services/authentication/session"
	"github.com/Southclaws/storyden/internal/infrastructure/pubsub"
)

const sweepInterval = time.Hour

func Build() fx.Option {
	return fx.Options(
		fx.Provide(New),
		fx.Invoke(func(ctx context.Context, lc fx.Lifecycle, s *Service) {
			jobCtx, cancel := context.WithCancel(ctx)
			lc.Append(fx.StartStopHook(
				func() { go s.run(jobCtx) },
				func() { cancel() },
			))
		}),
	)
}

type Service struct {
	logger      *slog.Logger
	repo        *trash.Repository
	nodeWriter  *node_writer.Writer
	threadCache *thread_cache.Cache
	nodeCache   *node_cache.Cache
	bus         *pubsub.Bus
	access      *access_check.Checker
}

func New(
	logger *slog.Logger,
	repo *trash.Repository,
	nodeWriter *node_writer.Writer,
	threadCache *thread_cache.Cache,
	nodeCache *node_cache.Cache,
	bus *pubsub.Bus,
	access *access_check.Checker,
) *Service {
	return &Service{
		logger:      logger,
		repo:        repo,
		nodeWriter:  nodeWriter,
		threadCache: threadCache,
		nodeCache:   nodeCache,
		bus:         bus,
		access:      access,
	}
}

func (s *Service) viewer(ctx context.Context) (trash.Viewer, error) {
	id, err := session.GetAccountID(ctx)
	if err != nil {
		return trash.Viewer{}, fault.Wrap(err, fctx.With(ctx))
	}

	can := func(p rbac.Permission) bool { return session.Authorise(ctx, nil, p) == nil }

	decision, err := s.access.Resolve(ctx)
	if err != nil {
		return trash.Viewer{}, fault.Wrap(err, fctx.With(ctx))
	}

	return trash.Viewer{
		AccountID:        id,
		ManagePosts:      can(rbac.PermissionManagePosts),
		ManageLibrary:    can(rbac.PermissionManageLibrary),
		ManageListings:   can(rbac.PermissionManageListings),
		HiddenCategories: dt.Map(decision.HiddenCategoryIDs(), func(c category.CategoryID) xid.ID { return xid.ID(c) }),
	}, nil
}

func (s *Service) List(ctx context.Context, scope trash.Scope, page pagination.Parameters) (*pagination.Result[*trash.Item], error) {
	v, err := s.viewer(ctx)
	if err != nil {
		return nil, err
	}

	return s.repo.List(ctx, v, scope, page)
}

func (s *Service) Restore(ctx context.Context, id xid.ID) (*trash.Item, error) {
	v, err := s.viewer(ctx)
	if err != nil {
		return nil, err
	}

	item, err := s.repo.Get(ctx, v, id)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	switch item.Kind {
	case datagraph.KindThread:
		err = s.restoreThread(ctx, item)
	case datagraph.KindReply:
		err = s.restoreReply(ctx, item)
	case datagraph.KindNode:
		err = s.restoreNode(ctx, item)
	case datagraph.KindListing:
		err = s.repo.RestoreListing(ctx, item.ID)
	default:
		err = fault.Newf("unexpected kind in trash: %s", item.Kind)
	}
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	s.logger.Info("restored item from trash",
		slog.String("id", item.ID.String()),
		slog.String("kind", item.Kind.String()),
		slog.String("account_id", v.AccountID.String()),
	)

	return item, nil
}

func (s *Service) restoreThread(ctx context.Context, item *trash.Item) error {
	replies, err := s.repo.RestoreThread(ctx, item.ID)
	if err != nil {
		return err
	}

	if err := s.threadCache.Invalidate(ctx, item.ID); err != nil {
		return err
	}

	if !item.Published {
		return nil
	}

	s.reindex(ctx, &message.CommandThreadIndex{ID: post.ID(item.ID)})
	for _, id := range replies {
		s.reindex(ctx, &message.CommandReplyIndex{ID: post.ID(id)})
	}

	return nil
}

func (s *Service) restoreReply(ctx context.Context, item *trash.Item) error {
	if err := s.repo.RestoreReply(ctx, item.ID); err != nil {
		return err
	}

	if err := s.threadCache.Invalidate(ctx, item.ThreadID.OrZero()); err != nil {
		return err
	}

	if item.Published {
		s.reindex(ctx, &message.CommandReplyIndex{ID: post.ID(item.ID)})
	}

	return nil
}

func (s *Service) restoreNode(ctx context.Context, item *trash.Item) error {
	slug, err := s.repo.RestoreNode(ctx, item.ID)
	if err != nil {
		return err
	}
	item.Slug = slug

	if err := s.nodeCache.Invalidate(ctx, slug); err != nil {
		return err
	}

	if item.Published {
		s.reindex(ctx, &message.CommandNodeIndex{ID: library.NodeID(item.ID)})
	}

	return nil
}

func (s *Service) reindex(ctx context.Context, command any) {
	if err := s.bus.SendCommand(ctx, command); err != nil {
		s.logger.Warn("failed to reindex restored item", slog.String("error", err.Error()))
	}
}

func (s *Service) run(ctx context.Context) {
	ticker := time.NewTicker(sweepInterval)
	defer ticker.Stop()

	for {
		if _, err := s.Sweep(ctx, time.Now()); err != nil && ctx.Err() == nil {
			s.logger.Error("failed to purge expired trash", slog.String("error", err.Error()))
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Sweep permanently removes library pages whose retention has passed. Listings
// are swept by listing_purge as their images have to be removed as well, posts
// only disappear from the trash because other content may refer to them.
func (s *Service) Sweep(ctx context.Context, now time.Time) (int, error) {
	ids, err := s.repo.ExpiredNodes(ctx, now)
	if err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		return 0, nil
	}

	if err := s.nodeWriter.Purge(ctx, ids...); err != nil {
		return 0, err
	}

	return len(ids), nil
}

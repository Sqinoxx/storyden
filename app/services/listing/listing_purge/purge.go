package listing_purge

import (
	"context"
	"log/slog"
	"time"

	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/asset"
	"github.com/Southclaws/storyden/app/resources/asset/asset_writer"
	"github.com/Southclaws/storyden/app/resources/listing/listing_repo"
	"github.com/Southclaws/storyden/internal/infrastructure/object"
)

const (
	sweepInterval = time.Hour
	SoldRetention = 100 * 24 * time.Hour
)

func Build() fx.Option {
	return fx.Options(
		fx.Provide(New),
		fx.Invoke(func(*Purger) {}),
	)
}

type Purger struct {
	logger  *slog.Logger
	repo    *listing_repo.Repository
	assets  *asset_writer.Writer
	objects object.Storer
}

func New(
	ctx context.Context,
	lc fx.Lifecycle,
	logger *slog.Logger,
	repo *listing_repo.Repository,
	assets *asset_writer.Writer,
	objects object.Storer,
) *Purger {
	p := &Purger{
		logger:  logger,
		repo:    repo,
		assets:  assets,
		objects: objects,
	}

	jobCtx, cancel := context.WithCancel(ctx)

	lc.Append(fx.StartHook(func() error {
		go p.run(jobCtx)
		return nil
	}))

	lc.Append(fx.StopHook(func() error {
		cancel()
		return nil
	}))

	return p
}

func (p *Purger) run(ctx context.Context) {
	p.Sweep(ctx, time.Now())

	ticker := time.NewTicker(sweepInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			p.Sweep(ctx, time.Now())
		}
	}
}

func (p *Purger) Sweep(ctx context.Context, now time.Time) int {
	ids, err := p.repo.ListSoldBefore(ctx, now.Add(-SoldRetention))
	if err != nil {
		p.logger.Error("failed to list sold listings for purge", slog.String("error", err.Error()))
		return 0
	}

	purged := 0
	for _, id := range ids {
		assetIDs, err := p.repo.Purge(ctx, id)
		if err != nil {
			p.logger.Error("failed to purge sold listing", slog.String("listing_id", id.String()), slog.String("error", err.Error()))
			continue
		}
		purged++

		deleted, err := p.assets.DeleteUnreferenced(ctx, assetIDs...)
		if err != nil {
			p.logger.Error("failed to delete assets of purged listing", slog.String("listing_id", id.String()), slog.String("error", err.Error()))
		}

		for _, a := range deleted {
			path := asset.BuildAssetPath(a.Name)
			if err := p.objects.Delete(ctx, path); err != nil {
				p.logger.Warn("failed to delete stored object of purged listing asset", slog.String("path", path), slog.String("error", err.Error()))
			}
		}
	}

	if purged > 0 {
		p.logger.Info("purged sold listings", slog.Int("count", purged))
	}

	return purged
}

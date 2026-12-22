package listing_purge

import (
	"context"
	"log/slog"
	"slices"
	"time"

	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/asset"
	"github.com/Southclaws/storyden/app/resources/asset/asset_writer"
	"github.com/Southclaws/storyden/app/resources/listing"
	"github.com/Southclaws/storyden/app/resources/listing/listing_repo"
	"github.com/Southclaws/storyden/app/resources/settings"
	"github.com/Southclaws/storyden/app/resources/trash"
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
	logger   *slog.Logger
	repo     *listing_repo.Repository
	assets   *asset_writer.Writer
	objects  object.Storer
	settings *settings.SettingsRepository
}

func New(
	ctx context.Context,
	lc fx.Lifecycle,
	logger *slog.Logger,
	repo *listing_repo.Repository,
	assets *asset_writer.Writer,
	objects object.Storer,
	settings *settings.SettingsRepository,
) *Purger {
	p := &Purger{
		logger:   logger,
		repo:     repo,
		assets:   assets,
		objects:  objects,
		settings: settings,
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
	sold, err := p.repo.ListSoldBefore(ctx, now.Add(-SoldRetention))
	if err != nil {
		p.logger.Error("failed to list sold listings for purge", slog.String("error", err.Error()))
	}

	var expired []listing.ID
	if s, err := p.settings.Get(ctx); err != nil {
		p.logger.Error("failed to load settings for listing purge", slog.String("error", err.Error()))
	} else {
		expired, err = p.repo.ListExpiredUnsoldBefore(ctx, now.Add(-s.ExpiredListingRetention()))
		if err != nil {
			p.logger.Error("failed to list expired listings for purge", slog.String("error", err.Error()))
		}
	}

	trashed, err := p.repo.ListTrashedBefore(ctx, now.Add(-trash.Retention))
	if err != nil {
		p.logger.Error("failed to list trashed listings for purge", slog.String("error", err.Error()))
	}

	purged := 0
	for _, id := range slices.Concat(sold, expired, trashed) {
		if p.purge(ctx, id) {
			purged++
		}
	}

	if purged > 0 {
		p.logger.Info("purged listings", slog.Int("sold", len(sold)), slog.Int("expired", len(expired)), slog.Int("trashed", len(trashed)), slog.Int("count", purged))
	}

	return purged
}

func (p *Purger) purge(ctx context.Context, id listing.ID) bool {
	if err := p.Purge(ctx, id); err != nil {
		p.logger.Error("failed to purge listing", slog.String("listing_id", id.String()), slog.String("error", err.Error()))
		return false
	}
	return true
}

func (p *Purger) Purge(ctx context.Context, id listing.ID) error {
	assetIDs, err := p.repo.Purge(ctx, id)
	if err != nil {
		return err
	}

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

	return nil
}

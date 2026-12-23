package analytics

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/analytics"
	"github.com/Southclaws/storyden/app/resources/settings"
	"github.com/Southclaws/storyden/app/services/system/server_metrics"
	"github.com/Southclaws/storyden/internal/infrastructure/ai"
	"github.com/Southclaws/storyden/internal/infrastructure/cache"
	"github.com/Southclaws/storyden/internal/infrastructure/gdrive"
)

const (
	startDelay      = 30 * time.Second
	serverInterval  = time.Minute
	rebuildInterval = 15 * time.Minute
	stopTimeout     = 5 * time.Second
)

func Build() fx.Option {
	return fx.Options(
		fx.Provide(NewCollector, New),
		fx.Invoke(func(ctx context.Context, lc fx.Lifecycle, s *Service, prompter ai.Prompter) {
			ai.ObserveUsage(prompter, s.collector.AI)

			jobCtx, cancel := context.WithCancel(ctx)
			var jobs sync.WaitGroup
			lc.Append(fx.StartStopHook(
				func() {
					jobs.Add(2)
					go func() { defer jobs.Done(); s.runFlush(jobCtx) }()
					go func() { defer jobs.Done(); s.runJobs(jobCtx) }()
				},
				func() {
					cancel()
					jobs.Wait()

					stopCtx, done := context.WithTimeout(context.WithoutCancel(ctx), stopTimeout)
					defer done()
					s.collector.Flush(stopCtx, true)
				},
			))
		}),
	)
}

// Service turns the collected data into a lasting history and cleans it up.
type Service struct {
	logger    *slog.Logger
	repo      *analytics.Repository
	collector *Collector
	metrics   *server_metrics.Service
	drive     gdrive.Client
	cache     cache.Store

	serverAt time.Time

	mu      sync.Mutex
	fullDay string
}

func New(logger *slog.Logger, repo *analytics.Repository, collector *Collector, metrics *server_metrics.Service, drive gdrive.Client, store cache.Store) *Service {
	return &Service{logger: logger, repo: repo, collector: collector, metrics: metrics, drive: drive, cache: store}
}

func (s *Service) runFlush(ctx context.Context) {
	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.collector.Flush(ctx, false)
		}
	}
}

func (s *Service) runJobs(ctx context.Context) {
	select {
	case <-ctx.Done():
		return
	case <-time.After(startDelay):
	}

	server := time.NewTicker(serverInterval)
	defer server.Stop()
	rebuild := time.NewTicker(rebuildInterval)
	defer rebuild.Stop()

	s.maintain(ctx, time.Now())
	for {
		select {
		case <-ctx.Done():
			return
		case <-server.C:
			s.collectServer(ctx)
		case now := <-rebuild.C:
			s.maintain(ctx, now)
		}
	}
}

func (s *Service) maintain(ctx context.Context, now time.Time) {
	if err := s.Maintain(ctx, now); err != nil && ctx.Err() == nil {
		s.logger.Error("failed to update usage statistics", slog.String("error", err.Error()))
	}
}

// Maintain brings the daily counters up to date. The first run of a day goes
// through the whole history and removes what is past its retention.
func (s *Service) Maintain(ctx context.Context, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	cfg := s.collector.Config(ctx)
	today := analytics.Day(now)
	full := s.fullDay != today

	if cfg.Enabled {
		if err := s.rebuild(ctx, now, full); err != nil {
			return fault.Wrap(err, fctx.With(ctx))
		}
	}

	if full {
		if err := s.prune(ctx, now, cfg); err != nil {
			return fault.Wrap(err, fctx.With(ctx))
		}
		s.fullDay = today
	}

	return nil
}

func (s *Service) prune(ctx context.Context, now time.Time, cfg settings.Statistics) error {
	events, err := s.repo.PruneEvents(ctx, now.AddDate(0, 0, -cfg.RawRetentionDays))
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	activity, err := s.repo.PruneActivity(ctx, now.AddDate(0, 0, -cfg.ActivityRetentionDays))
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	if events+activity > 0 {
		s.logger.Info("removed expired usage data", slog.Int("events", events), slog.Int("activity", activity))
	}

	return nil
}

type Status struct {
	analytics.Status
	Config settings.Statistics
}

func (s *Service) Status(ctx context.Context, now time.Time) (*Status, error) {
	st, err := s.repo.Status(ctx, now)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return &Status{Status: *st, Config: s.collector.Config(ctx)}, nil
}

type Scope string

const (
	ScopeEvents   Scope = "raw_events"
	ScopeActivity Scope = "member_activity"
	ScopeAll      Scope = "everything"
)

// Delete removes collected data for good. What comes from posts, members and
// other regular content is worked out again by the next rebuild.
func (s *Service) Delete(ctx context.Context, scope Scope) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	steps := map[Scope][]func(context.Context) error{
		ScopeEvents:   {s.repo.DeleteEvents},
		ScopeActivity: {s.repo.DeleteActivity},
		ScopeAll:      {s.repo.DeleteEvents, s.repo.DeleteActivity, s.repo.DeleteCounters, s.repo.DeleteServerHours},
	}[scope]

	s.collector.discard(scope)
	for _, step := range steps {
		if err := step(ctx); err != nil {
			return fault.Wrap(err, fctx.With(ctx))
		}
	}

	if scope == ScopeAll {
		s.fullDay = ""
	}

	return nil
}

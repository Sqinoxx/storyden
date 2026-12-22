// Package analytics_watch keeps an eye on the statistics: goals, alerts and the
// weekly report, and tells the members who asked for it.
package analytics_watch

import (
	"context"
	"log/slog"
	"net/url"
	"sync"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/fmsg"
	"github.com/Southclaws/fault/ftag"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account/account_querier"
	usage "github.com/Southclaws/storyden/app/resources/analytics"
	"github.com/Southclaws/storyden/app/services/analytics"
	"github.com/Southclaws/storyden/app/services/comms/mailqueue"
	"github.com/Southclaws/storyden/app/services/notification/notify"
	"github.com/Southclaws/storyden/internal/config"
)

const (
	// The first round waits until the daily figures were brought up to date.
	startDelay    = 3 * time.Minute
	checkInterval = 15 * time.Minute
)

func Build() fx.Option {
	return fx.Options(
		fx.Provide(New),
		fx.Invoke(func(ctx context.Context, lc fx.Lifecycle, s *Service) {
			jobCtx, cancel := context.WithCancel(ctx)
			var job sync.WaitGroup
			lc.Append(fx.StartStopHook(
				func() {
					job.Add(1)
					go func() { defer job.Done(); s.run(jobCtx) }()
				},
				func() {
					cancel()
					job.Wait()
				},
			))
		}),
	)
}

type Service struct {
	logger   *slog.Logger
	repo     *usage.Repository
	figures  *analytics.Service
	accounts *account_querier.Querier
	notifier *notify.Notifier
	mail     *mailqueue.Queuer
	address  url.URL
	build    string
}

func New(
	cfg config.Config,
	logger *slog.Logger,
	repo *usage.Repository,
	figures *analytics.Service,
	accounts *account_querier.Querier,
	notifier *notify.Notifier,
	mail *mailqueue.Queuer,
) *Service {
	return &Service{
		logger: logger, repo: repo, figures: figures, accounts: accounts,
		notifier: notifier, mail: mail, address: cfg.PublicWebAddress,
		build: cfg.BuildNumber,
	}
}

func (s *Service) run(ctx context.Context) {
	if err := s.MarkRelease(ctx, time.Now()); err != nil && ctx.Err() == nil {
		s.logger.Error("failed to mark release in statistics", slog.String("error", err.Error()))
	}

	timer := time.NewTimer(startDelay)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			s.Check(ctx, time.Now())
			timer.Reset(checkInterval)
		}
	}
}

// Check goes through all alerts and goals and sends what is due.
func (s *Service) Check(ctx context.Context, now time.Time) {
	for _, step := range []struct {
		name string
		run  func(context.Context, time.Time) error
	}{
		{"alerts", s.checkAlerts},
		{"goals", s.checkGoals},
		{"report", s.sendReports},
	} {
		if err := step.run(ctx, now); err != nil && ctx.Err() == nil {
			s.logger.Error("failed to watch statistics", slog.String("step", step.name), slog.String("error", err.Error()))
		}
	}
}

func invalid(what, desc string) error {
	return fault.New(what, ftag.With(ftag.InvalidArgument), fmsg.WithDesc(what, desc))
}

func startOfDay(t time.Time) time.Time {
	y, m, d := t.In(usage.Location).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, usage.Location)
}

func (s *Service) read(ctx context.Context, m analytics.Measure, from, to time.Time, step analytics.Step, now time.Time) (*analytics.Reading, error) {
	out, err := s.figures.Read(ctx, []analytics.Measure{m}, usage.Day(from), usage.Day(to), step, now)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return &out[0], nil
}

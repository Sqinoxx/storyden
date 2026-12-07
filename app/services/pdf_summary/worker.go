package pdf_summary

import (
	"context"
	"errors"
	"log/slog"
	"runtime/debug"
	"time"

	"github.com/rs/xid"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/asset"
	"github.com/Southclaws/storyden/app/resources/message"
	"github.com/Southclaws/storyden/app/resources/settings"
	ent_asset "github.com/Southclaws/storyden/internal/ent/asset"
	"github.com/Southclaws/storyden/internal/infrastructure/ai"
	"github.com/Southclaws/storyden/internal/infrastructure/pubsub"
)

const (
	idlePoll     = time.Minute
	busyPoll     = 15 * time.Second
	retryWait    = 5 * time.Minute
	maxRetryWait = time.Hour
	maxAttempts  = 3
	jobTimeout   = 90 * time.Minute
)

type Worker struct {
	svc      *Service
	settings *settings.SettingsRepository
	queued   bool
	wake     chan struct{}
	attempts map[asset.AssetID]int
	streak   int
	// largeLoaded is set while the larger model may still sit in memory.
	largeLoaded bool
}

func newWorker(ctx context.Context, lc fx.Lifecycle, svc *Service, settingsRepo *settings.SettingsRepository, bus *pubsub.Bus) *Worker {
	w := &Worker{svc: svc, settings: settingsRepo, wake: make(chan struct{}, 1), attempts: map[asset.AssetID]int{}}
	if ai.IsDisabled(svc.prompter) {
		return w
	}

	wctx, cancel := context.WithCancel(ctx)

	lc.Append(fx.StartHook(func(hctx context.Context) error {
		if bus != nil {
			_, err := pubsub.Subscribe(ctx, bus, "pdf_summary.asset_ocr_completed", func(ctx context.Context, evt *message.EventAssetOCRCompleted) error {
				return w.onOCRCompleted(ctx, evt.AssetID)
			})
			if err != nil {
				return err
			}
		}
		go w.run(wctx)
		return nil
	}))

	lc.Append(fx.StopHook(func() error {
		cancel()
		return nil
	}))

	return w
}

func (w *Worker) onOCRCompleted(ctx context.Context, id xid.ID) error {
	a, err := w.svc.assetQ.GetByID(ctx, asset.AssetID(id))
	if err != nil {
		return nil
	}
	if !isPDF(a) {
		return nil
	}
	if err := w.svc.assetW.SetSummaryStatus(ctx, id, ent_asset.AiSummaryStatusQueued); err != nil {
		return err
	}
	select {
	case w.wake <- struct{}{}:
	default:
	}
	return nil
}

// night is the hour window from start up to end, which may cross midnight.
type night struct {
	start, end int
}

func (n night) contains(t time.Time) bool {
	h := t.Hour()
	if n.start < n.end {
		return h >= n.start && h < n.end
	}
	return h >= n.start || h < n.end
}

func (n night) endAfter(t time.Time) time.Time {
	end := time.Date(t.Year(), t.Month(), t.Day(), n.end, 0, 0, 0, t.Location())
	if !end.After(t) {
		end = end.AddDate(0, 0, 1)
	}
	return end
}

type plan struct {
	run      bool
	large    bool
	deadline time.Time
	// night means the deadline is the end of the night, not the job timeout.
	night bool
}

// planJob decides whether a job may start now, which model it uses and when
// it must stop. The larger model only runs at night and never past it.
func planJob(now time.Time, n night, nightOnly, wantLarge, largeUsable bool) plan {
	isNight := n.contains(now)
	if nightOnly && !isNight {
		return plan{}
	}
	p := plan{
		run:      true,
		large:    isNight && wantLarge && largeUsable,
		deadline: now.Add(jobTimeout),
	}
	if isNight && (nightOnly || p.large) {
		end := n.endAfter(now)
		if end.Before(p.deadline) {
			p.deadline = end
			p.night = true
		}
	}
	return p
}

func (w *Worker) run(ctx context.Context) {
	for {
		wait := w.safeStep(ctx)
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		case <-w.wake:
		}
	}
}

func (w *Worker) safeStep(ctx context.Context) (wait time.Duration) {
	defer func() {
		if r := recover(); r != nil {
			w.svc.logger.Error("pdf summary worker panicked", slog.Any("panic", r), slog.String("stack", string(debug.Stack())))
			wait = idlePoll
		}
	}()
	return w.step(ctx)
}

func (w *Worker) step(ctx context.Context) time.Duration {
	set, err := w.settings.Get(ctx)
	if err != nil {
		return idlePoll
	}
	if !set.AIPDFSummaryBackgroundEnabled() {
		w.releaseLarge(ctx)
		return idlePoll
	}
	from, until := set.AIPDFSummaryNight()
	p := planJob(w.svc.now(), night{from, until}, set.AIPDFSummaryNightOnly(), set.AIPDFSummaryLargeModel(), w.svc.largeUsable())
	if !p.large {
		w.releaseLarge(ctx)
	}
	if !p.run {
		return idlePoll
	}

	if !w.queued {
		n, err := w.svc.assetW.QueueOutdatedPDFSummaries(ctx, Version)
		if err != nil {
			return idlePoll
		}
		w.queued = true
		if n > 0 {
			w.svc.logger.Info("queued pdfs for new summaries", slog.Int("count", n), slog.String("version", Version))
		}
	}

	if w.svc.cfg.OCREnabled {
		processing, err := w.svc.assetQ.CountProcessingOCR(ctx)
		if err == nil && processing > 0 {
			return busyPoll
		}
	}

	a, err := w.svc.assetQ.NextQueuedSummary(ctx)
	if err != nil || a == nil {
		w.releaseLarge(ctx)
		return idlePoll
	}

	jctx, cancel := context.WithDeadline(ctx, p.deadline)
	defer cancel()

	j := &job{large: p.large}
	w.largeLoaded = w.largeLoaded || p.large
	start := w.svc.now()
	err = w.svc.summariseFull(jctx, a, j)
	switch {
	case err == nil:
		delete(w.attempts, a.ID)
		w.streak = 0
		w.svc.logger.Info("pdf summary prepared", slog.String("asset", a.ID.String()), slog.Bool("large_model", j.large), slog.Duration("took", w.svc.now().Sub(start)))
		return 0
	case ctx.Err() != nil:
		return busyPoll
	case p.night && errors.Is(jctx.Err(), context.DeadlineExceeded):
		w.svc.logger.Info("pdf summary paused until the next night", slog.String("asset", a.ID.String()))
		return idlePoll
	case interrupted(jctx, err):
		w.svc.logger.Info("pdf summary paused", slog.String("asset", a.ID.String()), slog.String("reason", err.Error()))
		return busyPoll
	default:
		return w.failed(ctx, a, err)
	}
}

// releaseLarge frees the larger model's memory as soon as it has nothing left
// to do, instead of leaving it loaded for the model server's keep-alive.
func (w *Worker) releaseLarge(ctx context.Context) {
	if !w.largeLoaded {
		return
	}
	w.largeLoaded = false
	if err := w.svc.unloadLarge(ctx); err != nil {
		w.svc.logger.Warn("failed to unload large pdf summary model", slog.String("model", w.svc.LargeModel()), slog.String("error", err.Error()))
		return
	}
	w.svc.logger.Info("unloaded large pdf summary model", slog.String("model", w.svc.LargeModel()))
}

// failed keeps the PDF queued for a few attempts, because most errors come
// from the model server rather than the document, and waits longer after each
// failure in a row so a broken model server is not hammered.
func (w *Worker) failed(ctx context.Context, a *asset.Asset, err error) time.Duration {
	w.attempts[a.ID]++
	w.streak++
	wait := min(retryWait<<min(w.streak-1, 8), maxRetryWait)

	if n := w.attempts[a.ID]; n < maxAttempts {
		w.svc.logger.Warn("pdf summary failed, retrying later",
			slog.String("asset", a.ID.String()),
			slog.Int("attempt", n),
			slog.Duration("wait", wait),
			slog.String("error", err.Error()))
		return wait
	}

	delete(w.attempts, a.ID)
	w.svc.logger.Warn("pdf summary failed", slog.String("asset", a.ID.String()), slog.String("error", err.Error()))
	w.svc.forget(xid.ID(a.ID))
	if err := w.svc.assetW.SetSummaryStatus(ctx, xid.ID(a.ID), ent_asset.AiSummaryStatusFailed); err != nil {
		w.svc.logger.Error("failed to mark pdf summary as failed", slog.String("asset", a.ID.String()), slog.String("error", err.Error()))
	}
	return wait
}

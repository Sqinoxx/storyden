package error_tracker

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/Southclaws/opt"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/server_error"
	"github.com/Southclaws/storyden/internal/config"
	"github.com/Southclaws/storyden/internal/infrastructure/ntfy"
)

const (
	bufferSize      = 256
	maxMessageBytes = 2000
	burstWindow     = 5 * time.Minute
	burstThreshold  = 20
	burstCooldown   = time.Hour
	alertWindow     = time.Hour
	maxAlerts       = 6
	pruneInterval   = 24 * time.Hour
	pruneAge        = 30 * 24 * time.Hour
)

type Event struct {
	Method  string
	Route   string
	Status  int
	Message string
	Panic   bool
	TraceID string
}

type Alerter interface {
	Enabled() bool
	Send(ctx context.Context, m ntfy.Message) error
}

type Tracker struct {
	logger   *slog.Logger
	repo     *server_error.Repository
	alerter  Alerter
	adminURL string
	events   chan Event
	now      func() time.Time

	mu         sync.Mutex
	recent     []time.Time
	alerts     []time.Time
	lastBurst  time.Time
	suppressed int
}

func Build() fx.Option {
	return fx.Options(
		fx.Provide(func(logger *slog.Logger, repo *server_error.Repository, sender *ntfy.Sender, cfg config.Config) *Tracker {
			return New(logger, repo, sender, cfg)
		}),
		fx.Invoke(func(ctx context.Context, lc fx.Lifecycle, t *Tracker) {
			jobCtx, cancel := context.WithCancel(ctx)
			done := make(chan struct{})
			lc.Append(fx.StartHook(func() {
				go func() {
					defer close(done)
					t.Run(jobCtx)
				}()
			}))
			lc.Append(fx.StopHook(func() {
				cancel()
				<-done
			}))
		}),
	)
}

func New(logger *slog.Logger, repo *server_error.Repository, alerter Alerter, cfg config.Config) *Tracker {
	admin := cfg.PublicWebAddress
	admin.Path = strings.TrimSuffix(admin.Path, "/") + "/admin"
	admin.RawQuery = url.Values{"tab": {"errors"}}.Encode()

	return &Tracker{
		logger:   logger,
		repo:     repo,
		alerter:  alerter,
		adminURL: admin.String(),
		events:   make(chan Event, bufferSize),
		now:      time.Now,
	}
}

func (t *Tracker) Record(e Event) {
	if t == nil {
		return
	}

	select {
	case t.events <- e:
	default:
		t.logger.Warn("error tracker buffer full, dropping event", slog.String("route", e.Route))
	}
}

func (t *Tracker) Run(ctx context.Context) {
	prune := time.NewTicker(pruneInterval)
	defer prune.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case e := <-t.events:
			t.Process(ctx, e)
		case <-prune.C:
			if n, err := t.repo.PruneResolved(ctx, t.now().Add(-pruneAge)); err != nil {
				t.logger.Warn("failed to prune resolved server errors", slog.String("error", err.Error()))
			} else if n > 0 {
				t.logger.Info("pruned resolved server errors", slog.Int("count", n))
			}
		}
	}
}

func (t *Tracker) Process(ctx context.Context, e Event) {
	at := t.now()
	route := NormaliseRoute(e.Route)
	message := truncate(strings.TrimSpace(e.Message), maxMessageBytes)

	outcome, err := t.repo.Record(ctx, server_error.Occurrence{
		Fingerprint: Fingerprint(e.Method, route, e.Status, message),
		Method:      e.Method,
		Route:       route,
		Status:      e.Status,
		Message:     message,
		Panic:       e.Panic,
		TraceID:     opt.NewSafe(e.TraceID, validTraceID(e.TraceID)),
		At:          at,
	})
	if err != nil {
		t.logger.Warn("failed to record server error", slog.String("error", err.Error()), slog.String("route", route))
	}

	label := fmt.Sprintf("%s %s (%d)", e.Method, route, e.Status)
	if e.Panic {
		label += " – Absturz"
	}

	switch {
	case outcome != nil && outcome.New:
		t.alert(ctx, at, ntfy.Message{
			Title:    "Forum: neuer Serverfehler",
			Body:     label,
			Priority: ntfy.PriorityHigh,
			Tags:     []string{"warning"},
		})
	case outcome != nil && outcome.Reopened:
		t.alert(ctx, at, ntfy.Message{
			Title:    "Forum: Serverfehler ist wieder aufgetreten",
			Body:     fmt.Sprintf("%s – bisher %d-mal", label, outcome.Error.Count),
			Priority: ntfy.PriorityHigh,
			Tags:     []string{"warning"},
		})
	}

	if n, burst := t.observe(at); burst {
		t.alert(ctx, at, ntfy.Message{
			Title:    "Forum: viele Serverfehler",
			Body:     fmt.Sprintf("%d Fehler in den letzten %d Minuten, zuletzt %s", n, int(burstWindow.Minutes()), label),
			Priority: ntfy.PriorityUrgent,
			Tags:     []string{"rotating_light"},
		})
	}
}

func (t *Tracker) observe(at time.Time) (int, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.recent = append(keepAfter(t.recent, at.Add(-burstWindow)), at)

	if len(t.recent) >= burstThreshold && at.Sub(t.lastBurst) >= burstCooldown {
		t.lastBurst = at
		return len(t.recent), true
	}

	return len(t.recent), false
}

func (t *Tracker) alert(ctx context.Context, at time.Time, m ntfy.Message) {
	if t.alerter == nil || !t.alerter.Enabled() {
		return
	}

	t.mu.Lock()
	t.alerts = keepAfter(t.alerts, at.Add(-alertWindow))
	if len(t.alerts) >= maxAlerts {
		t.suppressed++
		t.mu.Unlock()
		return
	}
	t.alerts = append(t.alerts, at)
	if t.suppressed > 0 {
		m.Body += fmt.Sprintf("\n(%d weitere Meldungen wurden unterdrückt)", t.suppressed)
		t.suppressed = 0
	}
	t.mu.Unlock()

	m.Body += "\nDetails: Admin → Serverfehler"
	m.Click = t.adminURL

	sendCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancel()

	if err := t.alerter.Send(sendCtx, m); err != nil {
		t.logger.Warn("failed to send ntfy alert", slog.String("error", err.Error()))
	}
}

func validTraceID(id string) bool {
	return id != "" && id != "unknown" && strings.Trim(id, "0") != ""
}

func keepAfter(ts []time.Time, cutoff time.Time) []time.Time {
	i := 0
	for i < len(ts) && !ts[i].After(cutoff) {
		i++
	}
	return append(ts[:0], ts[i:]...)
}

var (
	reUUID   = regexp.MustCompile(`(?i)\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b`)
	reXID    = regexp.MustCompile(`\b[0-9a-v]{20}\b`)
	reHex    = regexp.MustCompile(`(?i)\b[0-9a-f]{16,}\b`)
	reNumber = regexp.MustCompile(`\b\d+\b`)
	reDigits = regexp.MustCompile(`\d+`)
	reQuoted = regexp.MustCompile(`"[^"]*"|'[^']*'`)
	reSpace  = regexp.MustCompile(`\s+`)
)

func normaliseVariable(s string) string {
	s = reUUID.ReplaceAllString(s, "<id>")
	s = reXID.ReplaceAllString(s, "<id>")
	s = reHex.ReplaceAllString(s, "<hex>")
	s = reNumber.ReplaceAllString(s, "<n>")
	return s
}

func NormaliseRoute(route string) string {
	if route == "" {
		return "/"
	}
	if i := strings.IndexByte(route, '?'); i >= 0 {
		route = route[:i]
	}
	return normaliseVariable(route)
}

func NormaliseMessage(message string) string {
	message = reQuoted.ReplaceAllString(message, "<s>")
	message = normaliseVariable(message)
	message = reDigits.ReplaceAllString(message, "<n>")
	message = reSpace.ReplaceAllString(message, " ")
	return truncate(strings.TrimSpace(message), 300)
}

func Fingerprint(method, route string, status int, message string) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%d|%s", method, NormaliseRoute(route), status, NormaliseMessage(message))))
	return hex.EncodeToString(h[:16])
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	s = s[:max]
	for !utf8.ValidString(s) {
		s = s[:len(s)-1]
	}
	return s + "…"
}

package error_tracker

import (
	"context"
	"io"
	"log/slog"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/Southclaws/storyden/internal/config"
	"github.com/Southclaws/storyden/internal/infrastructure/ntfy"
)

func TestNormaliseRoute(t *testing.T) {
	assert.Equal(t, "/api/threads/:thread_mark", NormaliseRoute("/api/threads/:thread_mark"))
	assert.Equal(t, "/api/nodes/<id>/v/<n>", NormaliseRoute("/api/nodes/d0ga5ptmv1nfqk9mfbe0/v/12?page=2"))
	assert.Equal(t, "/x/<id>", NormaliseRoute("/x/123e4567-e89b-12d3-a456-426614174000"))
	assert.Equal(t, "/", NormaliseRoute(""))
}

func TestFingerprintIgnoresVariableParts(t *testing.T) {
	a := Fingerprint("GET", "/api/t/:id", 500, `thread d0ga5ptmv1nfqk9mfbe0 not loaded after 120ms: "abc"`)
	b := Fingerprint("GET", "/api/t/:id", 500, `thread d0ga5ptmv1nfqk9mfbf0 not loaded after 98ms: "xyz"`)
	c := Fingerprint("POST", "/api/t/:id", 500, `thread d0ga5ptmv1nfqk9mfbe0 not loaded after 120ms: "abc"`)
	d := Fingerprint("GET", "/api/t/:id", 500, "something else")

	assert.Equal(t, a, b)
	assert.NotEqual(t, a, c)
	assert.NotEqual(t, a, d)
}

func TestTruncateKeepsValidUTF8(t *testing.T) {
	s := truncate("äöü", 3)
	assert.Equal(t, "ä…", s)
}

type countingAlerter struct{ n int }

func (c *countingAlerter) Enabled() bool                            { return true }
func (c *countingAlerter) Send(context.Context, ntfy.Message) error { c.n++; return nil }

func newTestTracker(alerter Alerter) *Tracker {
	cfg := config.Config{PublicWebAddress: url.URL{Scheme: "https", Host: "forum.example"}}
	return New(slog.New(slog.NewTextHandler(io.Discard, nil)), nil, alerter, cfg)
}

func TestAlertsAreRateLimited(t *testing.T) {
	alerter := &countingAlerter{}
	tr := newTestTracker(alerter)
	at := time.Now()

	for i := 0; i < maxAlerts+4; i++ {
		tr.alert(context.Background(), at.Add(time.Duration(i)*time.Second), ntfy.Message{Title: "x"})
	}
	assert.Equal(t, maxAlerts, alerter.n)

	tr.alert(context.Background(), at.Add(alertWindow+time.Minute), ntfy.Message{Title: "x"})
	assert.Equal(t, maxAlerts+1, alerter.n)
	assert.Equal(t, 0, tr.suppressed)
}

func TestBurstDetection(t *testing.T) {
	tr := newTestTracker(nil)
	at := time.Now()

	fired := 0
	for i := 0; i < burstThreshold*2; i++ {
		if _, burst := tr.observe(at.Add(time.Duration(i) * time.Second)); burst {
			fired++
		}
	}
	assert.Equal(t, 1, fired)

	_, burst := tr.observe(at.Add(burstCooldown + burstWindow + time.Minute))
	assert.False(t, burst, "old events fall out of the window")
}

func TestAdminURL(t *testing.T) {
	tr := newTestTracker(nil)
	assert.Equal(t, "https://forum.example/admin?tab=errors", tr.adminURL)
}

package pdf_summary

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/rs/xid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Southclaws/storyden/internal/config"
	"github.com/Southclaws/storyden/internal/infrastructure/ai"
)

func at(hour, minute int) time.Time {
	return time.Date(2026, 11, 30, hour, minute, 0, 0, time.Local)
}

var defaultNight = night{23, 5}

func TestNightContains(t *testing.T) {
	for _, h := range []int{23, 0, 2, 4} {
		assert.True(t, defaultNight.contains(at(h, 30)), h)
	}
	for _, h := range []int{5, 7, 12, 22} {
		assert.False(t, defaultNight.contains(at(h, 0)), h)
	}

	sameDay := night{1, 4}
	assert.True(t, sameDay.contains(at(1, 0)))
	assert.True(t, sameDay.contains(at(3, 59)))
	assert.False(t, sameDay.contains(at(4, 0)))
	assert.False(t, sameDay.contains(at(23, 0)))
}

func TestPlanJobNightOnly(t *testing.T) {
	assert.False(t, planJob(at(12, 0), defaultNight, true, true, true).run)
	assert.False(t, planJob(at(5, 0), defaultNight, true, false, false).run)
	assert.False(t, planJob(at(22, 59), defaultNight, true, false, false).run)

	p := planJob(at(2, 0), defaultNight, true, false, false)
	assert.True(t, p.run)
	assert.False(t, p.large)
	assert.Equal(t, at(3, 30), p.deadline)
	assert.False(t, p.night)

	p = planJob(at(4, 10), defaultNight, true, false, false)
	assert.Equal(t, at(5, 0), p.deadline)
	assert.True(t, p.night)

	p = planJob(at(23, 0), defaultNight, true, false, false)
	assert.True(t, p.run)
	assert.Equal(t, at(23, 0).Add(jobTimeout), p.deadline)
	assert.False(t, p.night)
}

func TestPlanJobCustomWindow(t *testing.T) {
	n := night{1, 3}
	assert.False(t, planJob(at(0, 30), n, true, false, false).run)
	assert.False(t, planJob(at(3, 0), n, true, false, false).run)

	p := planJob(at(2, 15), n, false, true, true)
	assert.True(t, p.large)
	assert.Equal(t, at(3, 0), p.deadline)
	assert.True(t, p.night)
}

func TestPlanJobLargeModelOnlyAtNight(t *testing.T) {
	p := planJob(at(14, 0), defaultNight, false, true, true)
	assert.True(t, p.run)
	assert.False(t, p.large)
	assert.Equal(t, at(15, 30), p.deadline)

	assert.False(t, planJob(at(6, 0), defaultNight, false, true, true).large)

	p = planJob(at(4, 30), defaultNight, false, true, true)
	assert.True(t, p.large)
	assert.Equal(t, at(5, 0), p.deadline)
	assert.True(t, p.night)

	p = planJob(at(23, 45), defaultNight, false, true, true)
	assert.True(t, p.large)
	assert.False(t, p.night)

	assert.False(t, planJob(at(2, 0), defaultNight, true, false, true).large)
	assert.False(t, planJob(at(2, 0), defaultNight, true, true, false).large)
}

func TestNightEndAfterCrossesMidnight(t *testing.T) {
	assert.Equal(t, at(5, 0).AddDate(0, 0, 1), defaultNight.endAfter(at(23, 10)))
	assert.Equal(t, at(5, 0), defaultNight.endAfter(at(1, 0)))
}

func TestReleaseLargeUnloadsOnceAfterUse(t *testing.T) {
	var mu sync.Mutex
	var unloads []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, "/api/generate", r.URL.Path)
		mu.Lock()
		unloads = append(unloads, body)
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	now := at(2, 0)
	w := &Worker{svc: testService(t, srv, &now)}

	w.releaseLarge(context.Background())
	assert.Empty(t, unloads)

	w.largeLoaded = true
	w.releaseLarge(context.Background())
	w.releaseLarge(context.Background())

	require.Len(t, unloads, 1)
	assert.Equal(t, "large", unloads[0]["model"])
	assert.EqualValues(t, 0, unloads[0]["keep_alive"])
	assert.False(t, w.largeLoaded)
}

type modelServer struct {
	mu    sync.Mutex
	calls []string
}

func (m *modelServer) models() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string{}, m.calls...)
}

func newModelServer(t *testing.T) (*modelServer, *httptest.Server) {
	m := &modelServer{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Model string `json:"model"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		m.mu.Lock()
		m.calls = append(m.calls, body.Model)
		m.mu.Unlock()

		if body.Model == "large" {
			http.Error(w, `{"error":{"message":"model requires more system memory"}}`, http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "x", "object": "chat.completion", "created": 1, "model": body.Model,
			"choices": []map[string]any{{
				"index": 0, "finish_reason": "stop",
				"message": map[string]any{"role": "assistant", "content": `{"themen":["Endodontie"]}`},
			}},
		})
	}))
	t.Cleanup(srv.Close)
	return m, srv
}

func testService(t *testing.T, srv *httptest.Server, now *time.Time) *Service {
	cfg := config.Config{
		LanguageModelProvider:        "openai",
		OpenAIBaseURL:                srv.URL + "/v1",
		LanguageModelChatModel:       "chat",
		LanguageModelBackgroundModel: "large",
	}
	p, err := ai.New(cfg)
	require.NoError(t, err)
	return &Service{
		logger:   slog.New(slog.DiscardHandler),
		cfg:      cfg,
		prompter: p,
		now:      func() time.Time { return *now },
		progress: map[xid.ID]*progress{},
	}
}

func TestAskFallsBackToChatModelWhenLargeModelFails(t *testing.T) {
	m, srv := newModelServer(t)
	now := at(2, 0)
	s := testService(t, srv, &now)

	require.Equal(t, "large", s.LargeModel())
	require.True(t, s.largeUsable())

	j := &job{large: true}
	n, err := ask(context.Background(), s, j, "Notizen zu einem Abschnitt", "Text", chunkNotes{}, ai.WithLowPriority())
	require.NoError(t, err)
	assert.Equal(t, []string{"Endodontie"}, n.Topics)
	assert.False(t, j.large)

	large := 0
	for _, model := range m.models() {
		if model == "large" {
			large++
		}
	}
	assert.GreaterOrEqual(t, large, 1)
	assert.Equal(t, "chat", m.models()[len(m.models())-1])

	assert.False(t, s.largeUsable())
	now = now.Add(largeCooldown)
	assert.True(t, s.largeUsable())
}

func TestLargeModelEmptyWhenSameAsChat(t *testing.T) {
	_, srv := newModelServer(t)
	now := at(2, 0)
	s := testService(t, srv, &now)
	s.cfg.LanguageModelBackgroundModel = "chat"
	assert.Equal(t, "", s.LargeModel())
	assert.False(t, s.largeUsable())

	s.cfg.LanguageModelBackgroundModel = ""
	assert.Equal(t, "", s.LargeModel())
}

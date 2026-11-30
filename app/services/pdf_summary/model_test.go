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

func TestPlanJobNightOnly(t *testing.T) {
	assert.False(t, planJob(at(12, 0), true, true, true).run)
	assert.False(t, planJob(at(7, 0), true, false, false).run)

	p := planJob(at(3, 0), true, false, false)
	assert.True(t, p.run)
	assert.False(t, p.large)
	assert.Equal(t, at(4, 30), p.deadline)
	assert.False(t, p.night)

	p = planJob(at(6, 10), true, false, false)
	assert.Equal(t, at(7, 0), p.deadline)
	assert.True(t, p.night)
}

func TestPlanJobLargeModelOnlyAtNight(t *testing.T) {
	p := planJob(at(14, 0), false, true, true)
	assert.True(t, p.run)
	assert.False(t, p.large)
	assert.Equal(t, at(15, 30), p.deadline)

	p = planJob(at(6, 30), false, true, true)
	assert.True(t, p.large)
	assert.Equal(t, at(7, 0), p.deadline)
	assert.True(t, p.night)

	assert.False(t, planJob(at(2, 0), true, false, true).large)
	assert.False(t, planJob(at(2, 0), true, true, false).large)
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

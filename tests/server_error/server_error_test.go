package server_error_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/resources/server_error"
	"github.com/Southclaws/storyden/app/services/system/error_tracker"
	"github.com/Southclaws/storyden/app/services/system/health"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/config"
	"github.com/Southclaws/storyden/internal/infrastructure/ntfy"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/tests"
)

type fakeAlerter struct {
	mu   sync.Mutex
	sent []ntfy.Message
}

func (f *fakeAlerter) Enabled() bool { return true }

func (f *fakeAlerter) Send(_ context.Context, m ntfy.Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, m)
	return nil
}

func (f *fakeAlerter) take() []ntfy.Message {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.sent
	f.sent = nil
	return out
}

func TestServerErrors(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cfg config.Config,
		logger *slog.Logger,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
		repo *server_error.Repository,
		tracker *error_tracker.Tracker,
	) {
		lc.Append(fx.StartHook(func() {
			a := assert.New(t)
			r := require.New(t)

			adminCtx, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			adminSession := sh.WithSession(adminCtx)

			memberCtx, _ := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
			memberSession := sh.WithSession(memberCtx)

			alerts := &fakeAlerter{}
			local := error_tracker.New(logger, repo, alerts, cfg)

			listOpen := func() []openapi.ServerError {
				resolved := false
				resp, err := cl.AdminServerErrorListWithResponse(root, &openapi.AdminServerErrorListParams{Resolved: &resolved}, adminSession)
				tests.Ok(t, err, resp)
				return resp.JSON200.ServerErrors
			}

			find := func(list []openapi.ServerError, route string) *openapi.ServerError {
				for i := range list {
					if list[i].Route == route {
						return &list[i]
					}
				}
				return nil
			}

			t.Run("member_cannot_access", func(t *testing.T) {
				resp, err := cl.AdminServerErrorListWithResponse(root, nil, memberSession)
				tests.Status(t, err, resp, http.StatusForbidden)

				resolveAll, err := cl.AdminServerErrorResolveAllWithResponse(root, memberSession)
				tests.Status(t, err, resolveAll, http.StatusForbidden)
			})

			t.Run("new_error_is_grouped_and_alerted_once", func(t *testing.T) {
				local.Process(root, error_tracker.Event{
					Method:  http.MethodGet,
					Route:   "/api/threads/:thread_mark",
					Status:  http.StatusInternalServerError,
					Message: "failed to query thread d0ga5ptmv1nfqk9mfbe0: connection reset",
				})
				local.Process(root, error_tracker.Event{
					Method:  http.MethodGet,
					Route:   "/api/threads/:thread_mark",
					Status:  http.StatusInternalServerError,
					Message: "failed to query thread d0ga5ptmv1nfqk9mfbg0: connection reset",
					TraceID: "4bf92f3577b34da6a3ce929d0e0e4736",
				})

				sent := alerts.take()
				r.Len(sent, 1)
				a.Contains(sent[0].Title, "neuer Serverfehler")
				a.Contains(sent[0].Body, "GET /api/threads/:thread_mark (500)")
				a.NotContains(sent[0].Body, "connection reset")
				a.Contains(sent[0].Click, "/admin?tab=errors")

				got := find(listOpen(), "/api/threads/:thread_mark")
				r.NotNil(got)
				a.Equal(2, got.Count)
				a.Equal("GET", got.Method)
				a.Contains(got.Message, "d0ga5ptmv1nfqk9mfbg0")
				r.NotNil(got.LastTraceId)
				a.Equal("4bf92f3577b34da6a3ce929d0e0e4736", *got.LastTraceId)
				a.Nil(got.ResolvedAt)
			})

			t.Run("resolved_error_reopens_and_alerts", func(t *testing.T) {
				got := find(listOpen(), "/api/threads/:thread_mark")
				r.NotNil(got)

				upd, err := cl.AdminServerErrorUpdateWithResponse(root, got.Id, openapi.ServerErrorMutableProps{Resolved: true}, adminSession)
				tests.Ok(t, err, upd)
				a.NotNil(upd.JSON200.ResolvedAt)
				a.Nil(find(listOpen(), "/api/threads/:thread_mark"))

				local.Process(root, error_tracker.Event{
					Method:  http.MethodGet,
					Route:   "/api/threads/:thread_mark",
					Status:  http.StatusInternalServerError,
					Message: "failed to query thread d0ga5ptmv1nfqk9mfbh0: connection reset",
				})

				sent := alerts.take()
				r.Len(sent, 1)
				a.Contains(sent[0].Title, "wieder aufgetreten")

				reopened := find(listOpen(), "/api/threads/:thread_mark")
				r.NotNil(reopened)
				a.Equal(3, reopened.Count)
			})

			t.Run("panic_on_raw_path_is_normalised", func(t *testing.T) {
				local.Process(root, error_tracker.Event{
					Method:  http.MethodPost,
					Route:   "/api/nodes/d0ga5ptmv1nfqk9mfbe0/assets/42?x=1",
					Status:  http.StatusInternalServerError,
					Message: "runtime error: invalid memory address or nil pointer dereference",
					Panic:   true,
				})

				got := find(listOpen(), "/api/nodes/<id>/assets/<n>")
				r.NotNil(got)
				a.True(got.Panic)

				sent := alerts.take()
				r.Len(sent, 1)
				a.Contains(sent[0].Body, "Absturz")
			})

			t.Run("tracker_records_asynchronously", func(t *testing.T) {
				runCtx, stop := context.WithCancel(root)
				defer stop()
				go tracker.Run(runCtx)

				tracker.Record(error_tracker.Event{
					Method:  http.MethodDelete,
					Route:   "/api/async/test",
					Status:  http.StatusInternalServerError,
					Message: "async failure",
				})

				r.Eventually(func() bool {
					return find(listOpen(), "/api/async/test") != nil
				}, 5*time.Second, 50*time.Millisecond)
			})

			t.Run("resolve_all_and_delete", func(t *testing.T) {
				resp, err := cl.AdminServerErrorResolveAllWithResponse(root, adminSession)
				tests.Status(t, err, resp, http.StatusNoContent)
				a.Empty(listOpen())

				resolved := true
				list, err := cl.AdminServerErrorListWithResponse(root, &openapi.AdminServerErrorListParams{Resolved: &resolved}, adminSession)
				tests.Ok(t, err, list)
				r.NotEmpty(list.JSON200.ServerErrors)

				target := list.JSON200.ServerErrors[0]
				del, err := cl.AdminServerErrorDeleteWithResponse(root, target.Id, adminSession)
				tests.Status(t, err, del, http.StatusNoContent)

				del, err = cl.AdminServerErrorDeleteWithResponse(root, target.Id, adminSession)
				tests.Status(t, err, del, http.StatusNotFound)
			})
		}))
	}))
}

func TestHealthz(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		ts *httptest.Server,
	) {
		lc.Append(fx.StartHook(func() {
			resp, err := http.Get(ts.URL + "/healthz")
			require.NoError(t, err)
			defer resp.Body.Close()

			require.Equal(t, http.StatusOK, resp.StatusCode)
			assert.Equal(t, "no-store", resp.Header.Get("Cache-Control"))

			var report health.Report
			require.NoError(t, json.NewDecoder(resp.Body).Decode(&report))
			assert.Equal(t, health.StatusOK, report.Status)
			require.NotEmpty(t, report.Checks)
			assert.Equal(t, "database", report.Checks[0].Name)
			assert.Equal(t, health.StatusOK, report.Checks[0].Status)
		}))
	}))
}

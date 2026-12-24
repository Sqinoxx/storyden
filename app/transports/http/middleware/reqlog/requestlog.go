package reqlog

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"runtime/debug"
	"strings"
	"time"

	"github.com/Southclaws/storyden/app/services/reqinfo"
	"github.com/Southclaws/storyden/app/services/system/error_tracker"
	"github.com/Southclaws/storyden/app/services/system/server_metrics"
	"github.com/Southclaws/storyden/app/transports/http/middleware/origin"
	"github.com/Southclaws/storyden/internal/infrastructure/instrumentation/kv"
	"github.com/Southclaws/storyden/internal/infrastructure/instrumentation/spanner"
)

const redacted = "[redacted]"

// redactedQueryKeys lists query parameters that carry a bearer-equivalent
// secret (OAuth codes/state/tokens, password reset/verification tokens): a
// value that, on its own, lets whoever reads the logs act as the request's
// caller. Logs are often shipped to, retained by, and accessed through
// systems with a much wider audience than the app or its database, so these
// must never appear in them even though the request itself is legitimate.
var redactedQueryKeys = map[string]bool{
	"code":          true,
	"state":         true,
	"token":         true,
	"user_code":     true,
	"access_token":  true,
	"refresh_token": true,
}

// redactedQuery renders a URL's query string with sensitive values replaced,
// preserving every key (including repeated ones) so the shape of the request
// is still visible for debugging.
func redactedQuery(u *url.URL) string {
	values := u.Query()

	for key := range values {
		if redactedQueryKeys[key] {
			for i := range values[key] {
				values[key][i] = redacted
			}
		}
	}

	return values.Encode()
}

type Middleware struct {
	ins      spanner.Instrumentation
	requests *server_metrics.Requests
	tracker  *error_tracker.Tracker
}

func New(ins spanner.Builder, requests *server_metrics.Requests, tracker *error_tracker.Tracker) *Middleware {
	return &Middleware{
		ins:      ins.Build(),
		requests: requests,
		tracker:  tracker,
	}
}

var unmeteredPaths = []string{"/api/admin/server/metrics", "/sse/"}

var quietPaths = []string{"/_next/static/", "/api/assets/", "/api/info/icon", "/api/info/banner"}

func quiet(path string, status int) bool {
	if status >= http.StatusBadRequest {
		return false
	}
	for _, p := range quietPaths {
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}

func metered(path string) bool {
	for _, p := range unmeteredPaths {
		if strings.HasPrefix(path, p) {
			return false
		}
	}
	return true
}

type withStatus struct {
	http.ResponseWriter
	statusCode int
}

func (w *withStatus) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (lrw *withStatus) WriteHeader(code int) {
	lrw.statusCode = code
	lrw.ResponseWriter.WriteHeader(code)
}

func (m *Middleware) WithLogger() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			origin := origin.GetOrigin(r.Context())

			// log entries should be in the form "GET /a/b/c".
			title := r.Method + " " + r.URL.Path

			wr := &withStatus{ResponseWriter: w}
			clientAddress := reqinfo.GetClientAddress(r.Context())
			if clientAddress == "" {
				clientAddress = r.RemoteAddr
			}

			ctx, span := m.ins.InstrumentNamed(r.Context(), title,
				kv.String("http.request.header.origin", origin),
				kv.String("client.address", clientAddress),
				kv.String("http.request.method", r.Method),
				kv.String("url.query", redactedQuery(r.URL)),
				kv.Int("http.request.body.size", int(r.ContentLength)),
			)
			defer span.End()

			defer func() {
				duration := time.Since(start)
				if metered(r.URL.Path) {
					status := wr.statusCode
					if status == 0 {
						status = http.StatusOK
					}
					m.requests.Observe(duration, status)
				}

				span.Annotate(
					kv.Duration("duration", duration),
					kv.Int("http.response.status_code", wr.statusCode),
				)

				logger := span.Logger()

				if quiet(r.URL.Path, wr.statusCode) {
					logger.Debug(title)
				} else {
					logger.Info(title)
				}

				if recovery := recover(); recovery != nil {
					if recovery == http.ErrAbortHandler {
						panic(recovery)
					}

					err :=func(v any) error {
						if e, ok := v.(error); ok {
							return e
						} else {
							return fmt.Errorf("%v", v)
						}
					}(recovery)

					trace := debug.Stack()

					errorlog := title + ": " + err.Error()

					err = span.Wrap(err, errorlog)

					logger.Error(errorlog,
						slog.String("error", err.Error()),
						slog.Any("trace", trace),
					)

					m.tracker.Record(error_tracker.Event{
						Method:  r.Method,
						Route:   r.URL.Path,
						Status:  http.StatusInternalServerError,
						Message: fmt.Sprintf("%v", recovery),
						Panic:   true,
						TraceID: spanner.TraceID(ctx),
					})

					w.WriteHeader(http.StatusInternalServerError)
					return
				}
			}()

			next.ServeHTTP(wr, r.WithContext(ctx))
		})
	}
}

package gdrive

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

const content = "0123456789abcdefghijklmnopqrstuvwxyz"

func resettingDrive(t *testing.T, handler http.HandlerFunc) *googleClient {
	srv := httptest.NewUnstartedServer(handler)
	srv.EnableHTTP2 = true
	srv.StartTLS()
	t.Cleanup(srv.Close)

	svc, err := drive.NewService(context.Background(),
		option.WithEndpoint(srv.URL+"/"),
		option.WithHTTPClient(srv.Client()),
	)
	require.NoError(t, err)

	return &googleClient{svc: svc}
}

func sendThenReset(w http.ResponseWriter, data string) {
	_, _ = io.WriteString(w, data)
	w.(http.Flusher).Flush()
	panic(http.ErrAbortHandler)
}

func rangeStart(r *http.Request) int {
	start, _ := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(r.Header.Get("Range"), "bytes="), "-"))
	return start
}

func TestOpenResumesAfterStreamReset(t *testing.T) {
	t.Parallel()

	client := resettingDrive(t, func(w http.ResponseWriter, r *http.Request) {
		start := rangeStart(r)
		if start > 0 {
			w.WriteHeader(http.StatusPartialContent)
		}

		if rest := content[start:]; len(rest) > 10 {
			sendThenReset(w, rest[:10])
		} else {
			_, _ = io.WriteString(w, rest)
		}
	})

	body, _, err := client.Open(context.Background(), &File{ID: "f", MimeType: "application/pdf"})
	require.NoError(t, err)
	defer body.Close()

	got, err := io.ReadAll(body)
	require.NoError(t, err)
	assert.Equal(t, content, string(got))
}

func TestOpenFailsWhenResumeMakesNoProgress(t *testing.T) {
	t.Parallel()

	client := resettingDrive(t, func(w http.ResponseWriter, r *http.Request) {
		if rangeStart(r) > 0 {
			w.WriteHeader(http.StatusPartialContent)
			sendThenReset(w, "")
		}

		sendThenReset(w, content[:10])
	})

	body, _, err := client.Open(context.Background(), &File{ID: "f", MimeType: "application/pdf"})
	require.NoError(t, err)
	defer body.Close()

	got, err := io.ReadAll(body)
	assert.ErrorContains(t, err, "INTERNAL_ERROR")
	assert.Equal(t, content[:10], string(got))
}

func TestOpenRejectsResumeWhenRangeIsIgnored(t *testing.T) {
	t.Parallel()

	client := resettingDrive(t, func(w http.ResponseWriter, r *http.Request) {
		sendThenReset(w, content[:10])
	})

	body, _, err := client.Open(context.Background(), &File{ID: "f", MimeType: "application/pdf"})
	require.NoError(t, err)
	defer body.Close()

	got, err := io.ReadAll(body)
	assert.ErrorContains(t, err, "INTERNAL_ERROR")
	assert.Equal(t, content[:10], string(got))
}

func TestOpenRetriesExportAfterStreamReset(t *testing.T) {
	t.Parallel()

	attempts := 0
	client := resettingDrive(t, func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts == 1 {
			sendThenReset(w, content[:10])
		}

		_, _ = io.WriteString(w, content)
	})

	body, mime, err := client.Open(context.Background(), &File{ID: "f", MimeType: "application/vnd.google-apps.document"})
	require.NoError(t, err)
	defer body.Close()

	got, err := io.ReadAll(body)
	require.NoError(t, err)
	assert.Equal(t, content, string(got))
	assert.Equal(t, "application/pdf", mime)
}

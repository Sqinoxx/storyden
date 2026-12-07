package pdf_summary_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Southclaws/opt"
	"github.com/rs/xid"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	"github.com/Southclaws/storyden/app/resources/asset/asset_querier"
	"github.com/Southclaws/storyden/app/resources/asset/asset_writer"
	"github.com/Southclaws/storyden/app/resources/message"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/services/pdf_summary"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/config"
	ent_asset "github.com/Southclaws/storyden/internal/ent/asset"
	"github.com/Southclaws/storyden/internal/infrastructure/pubsub"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/tests"
)

const (
	mapSchema    = "Notizen zu einem Abschnitt"
	reduceSchema = "Übersicht über ein Dokument"
)

type call struct {
	kind      string
	model     string
	maxTokens int
	system    string
	prompt    string
}

type recorder struct {
	mu    sync.Mutex
	calls []call
}

func (r *recorder) all() []call {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]call{}, r.calls...)
}

func (r *recorder) of(kind string) []call {
	var out []call
	for _, c := range r.all() {
		if c.kind == kind {
			out = append(out, c)
		}
	}
	return out
}

const mapAnswer = `{"themen":["Endodontie","Wurzelkanalaufbereitung"],"loesungen_enthalten":false,"dozent":"Prof. Dr. Erfunden","uni":"Universität Musterstadt"}`

const reduceAnswer = `{"dokumentart":"Altklausur","fach":"Zahnerhaltung","kurzbeschreibung":"Eine Altklausur aus der Zahnerhaltung mit Fragen zur Aufbereitung des Wurzelkanals und zu den Komplikationen bei der Spülung.","themen":["Endodontie","Wurzelkanalaufbereitung","Spülung"]}`

// fakeModel answers map and reduce calls; reduce answers are taken from
// reduces in order, the last one repeating.
func fakeModel(t *testing.T, reduces ...string) (*httptest.Server, *recorder) {
	if len(reduces) == 0 {
		reduces = []string{reduceAnswer}
	}
	rec := &recorder{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			http.NotFound(w, r)
			return
		}
		var body struct {
			Model     string `json:"model"`
			MaxTokens int    `json:"max_tokens"`
			Messages  []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
			ResponseFormat struct {
				JSONSchema struct {
					Description string `json:"description"`
				} `json:"json_schema"`
			} `json:"response_format"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))

		c := call{kind: body.ResponseFormat.JSONSchema.Description, model: body.Model, maxTokens: body.MaxTokens, prompt: body.Messages[len(body.Messages)-1].Content}
		if body.Messages[0].Role == "system" {
			c.system = body.Messages[0].Content
		}

		rec.mu.Lock()
		rec.calls = append(rec.calls, c)
		n := 0
		for _, prev := range rec.calls {
			if prev.kind == reduceSchema {
				n++
			}
		}
		rec.mu.Unlock()

		answer := mapAnswer
		if c.kind == reduceSchema {
			answer = reduces[min(n, len(reduces))-1]
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "x", "object": "chat.completion", "created": 1, "model": body.Model,
			"choices": []map[string]any{{
				"index": 0, "finish_reason": "stop",
				"message": map[string]any{"role": "assistant", "content": answer},
			}},
		})
	}))
	t.Cleanup(srv.Close)
	return srv, rec
}

func modelConfig(srv *httptest.Server) *config.Config {
	return &config.Config{
		LanguageModelProvider:        "openai",
		OpenAIBaseURL:                srv.URL + "/v1",
		LanguageModelChatModel:       "chat",
		LanguageModelFastModel:       "fast",
		LanguageModelBackgroundModel: "night",
		LanguageModelEmbeddingModel:  "e",
	}
}

var examText = "Altklausur Zahnerhaltung WS 22/23 – Universität Musterstadt\n" + strings.Repeat("Aufgabe: Endodontie\nBeschreiben Sie die Aufbereitung des Wurzelkanals mit rotierenden Instrumenten und nennen Sie typische Komplikationen bei der Spülung.\nWelche Spüllösung verwenden Sie?\n", 4)

func longExam() string {
	var b strings.Builder
	b.WriteString("Altklausur Zahnerhaltung WS 22/23 – Universität Musterstadt\n")
	for i := range 60 {
		fmt.Fprintf(&b, "Aufgabe %d: Endodontie\nBeschreiben Sie bei Zahn %d die Aufbereitung des Wurzelkanals mit rotierenden Instrumenten und nennen Sie typische Komplikationen bei der Spülung mit Natriumhypochlorit.\nWelche Spüllösung verwenden Sie bei Befund %d?\n", i+1, i, i)
	}
	return b.String()
}

// pagesPDF builds a valid PDF with the given number of empty pages.
func pagesPDF(pages int) []byte {
	kids := make([]string, pages)
	for i := range kids {
		kids[i] = fmt.Sprintf("%d 0 R", i+3)
	}
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), pages),
	}
	for range pages {
		objects = append(objects, "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] >>")
	}

	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objects)+1)
	for i, obj := range objects {
		offsets[i+1] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", i+1, obj)
	}
	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for i := 1; i <= len(objects); i++ {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offsets[i])
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF", len(objects)+1, xref)
	return buf.Bytes()
}

type env struct {
	root    context.Context
	cl      *openapi.ClientWithResponses
	admin   openapi.RequestEditorFn
	member  openapi.RequestEditorFn
	other   openapi.RequestEditorFn
	assets  *asset_writer.Writer
	assetsQ *asset_querier.Querier
	cat     string
}

func (e env) upload(t *testing.T, name, text string, pages int) string {
	data := pagesPDF(pages)
	up := tests.AssertRequest(e.cl.AssetUploadWithBodyWithResponse(
		e.root,
		&openapi.AssetUploadParams{ContentLength: int64(len(data)), Filename: opt.New(name).Ptr()},
		"application/octet-stream",
		bytes.NewReader(data),
		e.member,
	))(t, http.StatusOK)
	id, err := xid.FromString(up.JSON200.Id)
	require.NoError(t, err)
	if text != "" {
		_, err = e.assets.UpdateOCRCompleted(e.root, id, text)
		require.NoError(t, err)
	}
	return up.JSON200.Id
}

func (e env) thread(t *testing.T, vis openapi.Visibility, assetIDs ...string) string {
	th := tests.AssertRequest(e.cl.ThreadCreateWithResponse(e.root, openapi.ThreadInitialProps{
		Title:      "Altklausur Endo " + xid.New().String(),
		Category:   &e.cat,
		Body:       opt.New("<p>Hier die Altklausur</p>").Ptr(),
		Visibility: opt.New(vis).Ptr(),
	}, e.member))(t, http.StatusOK)
	if len(assetIDs) > 0 {
		tests.AssertRequest(e.cl.ReplyCreateWithResponse(e.root, th.JSON200.Slug, openapi.ReplyInitialProps{
			Body:     "<p>Anhang</p>",
			AssetIds: &assetIDs,
		}, e.member))(t, http.StatusOK)
	}
	return th.JSON200.Slug
}

func (e env) enable(t *testing.T, ai openapi.AIServiceSettings) {
	tests.AssertRequest(e.cl.AdminSettingsUpdateWithResponse(e.root, openapi.AdminSettingsUpdateJSONRequestBody{
		Services: &openapi.AdminSettingsServiceProps{Ai: &ai},
	}, e.admin))(t, http.StatusOK)
}

func (e env) enableBackground(t *testing.T) {
	e.enable(t, openapi.AIServiceSettings{
		PdfSummary:          opt.New(true).Ptr(),
		PdfSummaryNightOnly: opt.New(false).Ptr(),
	})
}

func (e env) get(t *testing.T, slug, id string) *openapi.AttachmentSummary {
	return tests.AssertRequest(e.cl.ThreadAttachmentSummaryGetWithResponse(e.root, slug, id, e.member))(t, http.StatusOK).JSON200
}

func (e env) ready(t *testing.T, slug, id string) string {
	var summary string
	require.Eventually(t, func() bool {
		res := e.get(t, slug, id)
		if res.Status != openapi.AttachmentSummaryStatusReady || res.Summary == nil {
			return false
		}
		summary = *res.Summary
		return true
	}, 20*time.Second, 100*time.Millisecond)
	return summary
}

func setup(t *testing.T, cfg *config.Config, run func(e env, bus *pubsub.Bus)) {
	integration.Test(t, cfg, e2e.Setup(), fx.Invoke(func(
		root context.Context,
		lc fx.Lifecycle,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
		assets *asset_writer.Writer,
		assetsQ *asset_querier.Querier,
		bus *pubsub.Bus,
		_ *pdf_summary.Worker,
	) {
		lc.Append(fx.StartHook(func() {
			adminCtx, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			memberCtx, _ := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
			otherCtx, _ := e2e.WithAccount(root, aw, seed.Account_004_Loki)
			admin := sh.WithSession(adminCtx)
			cat := tests.AssertRequest(cl.CategoryCreateWithResponse(root, openapi.CategoryInitialProps{Name: xid.New().String(), Colour: "#000"}, admin))(t, http.StatusOK)
			run(env{
				root:    root,
				cl:      cl,
				cat:     cat.JSON200.Id,
				admin:   admin,
				member:  sh.WithSession(memberCtx),
				other:   sh.WithSession(otherCtx),
				assets:  assets,
				assetsQ: assetsQ,
			}, bus)
		}))
	}))
}

func TestPDFSummaryPreview(t *testing.T) {
	t.Parallel()

	srv, rec := fakeModel(t)

	setup(t, modelConfig(srv), func(e env, _ *pubsub.Bus) {
		pdf := e.upload(t, "altklausur-endo.pdf", examText, 3)
		slug := e.thread(t, openapi.VisibilityPublished, pdf)

		t.Run("disabled_by_default", func(t *testing.T) {
			res, err := e.cl.ThreadAttachmentSummaryGetWithResponse(e.root, slug, pdf, e.member)
			tests.Status(t, err, res, http.StatusForbidden)

			info := tests.AssertRequest(e.cl.GetInfoWithResponse(e.root))(t, http.StatusOK)
			require.False(t, info.JSON200.AiFeatures.PdfSummary)
		})

		e.enable(t, openapi.AIServiceSettings{
			PdfSummary:           opt.New(true).Ptr(),
			PdfSummaryBackground: opt.New(false).Ptr(),
		})

		t.Run("settings_round_trip", func(t *testing.T) {
			info := tests.AssertRequest(e.cl.GetInfoWithResponse(e.root))(t, http.StatusOK)
			require.True(t, info.JSON200.AiFeatures.PdfSummary)

			res := tests.AssertRequest(e.cl.AdminSettingsGetWithResponse(e.root, e.admin))(t, http.StatusOK)
			require.True(t, *res.JSON200.Services.Ai.PdfSummary)
			require.False(t, *res.JSON200.Services.Ai.PdfSummaryBackground)
			require.Nil(t, res.JSON200.Services.Ai.PdfSummaryLargeModel)

			e.enable(t, openapi.AIServiceSettings{
				PdfSummary:           opt.New(true).Ptr(),
				PdfSummaryBackground: opt.New(false).Ptr(),
				PdfSummaryLargeModel: opt.New(true).Ptr(),
				PdfSummaryNightStart: opt.New(22).Ptr(),
				PdfSummaryNightEnd:   opt.New(4).Ptr(),
			})
			res = tests.AssertRequest(e.cl.AdminSettingsGetWithResponse(e.root, e.admin))(t, http.StatusOK)
			require.True(t, *res.JSON200.Services.Ai.PdfSummaryLargeModel)
			require.Equal(t, 22, *res.JSON200.Services.Ai.PdfSummaryNightStart)
			require.Equal(t, 4, *res.JSON200.Services.Ai.PdfSummaryNightEnd)
		})

		t.Run("preview_has_computed_facts_without_model", func(t *testing.T) {
			res := e.get(t, slug, pdf)
			require.Equal(t, openapi.AttachmentSummaryStatusPending, res.Status)
			require.Nil(t, res.Summary)
			require.Contains(t, res.Preview, "<strong>Seitenanzahl:</strong> 3")
			require.Contains(t, res.Preview, "<strong>Dokumentart:</strong> Altklausur")
			require.Contains(t, res.Preview, "<strong>Semester:</strong> WS 22/23")
			require.Contains(t, res.Preview, "<strong>Fragen/Aufgaben:</strong> ca. 1")
			require.Empty(t, rec.all())

			id, _ := xid.FromString(pdf)
			a, err := e.assetsQ.GetByID(e.root, id)
			require.NoError(t, err)
			require.Equal(t, 3, a.PageCount.OrZero())
		})

		t.Run("attachment_not_in_thread", func(t *testing.T) {
			stranger := e.upload(t, "fremd.pdf", examText, 1)
			res, err := e.cl.ThreadAttachmentSummaryGetWithResponse(e.root, slug, stranger, e.member)
			tests.Status(t, err, res, http.StatusNotFound)
		})

		t.Run("no_text_is_unavailable", func(t *testing.T) {
			scan := e.upload(t, "scan.pdf", "", 1)
			other := e.thread(t, openapi.VisibilityPublished, scan)
			res := e.get(t, other, scan)
			require.Equal(t, openapi.AttachmentSummaryStatusUnavailable, res.Status)
		})

		t.Run("draft_of_another_member_is_hidden", func(t *testing.T) {
			draft := e.thread(t, openapi.VisibilityDraft, pdf)
			res, err := e.cl.ThreadAttachmentSummaryGetWithResponse(e.root, draft, pdf, e.other)
			require.NoError(t, err)
			require.GreaterOrEqual(t, res.StatusCode(), 400)
		})
	})
}

func TestPDFSummaryBackground(t *testing.T) {
	t.Parallel()

	srv, rec := fakeModel(t)

	setup(t, modelConfig(srv), func(e env, bus *pubsub.Bus) {
		e.enableBackground(t)

		text := longExam()
		pdf := e.upload(t, "altklausur-endo.pdf", text, 4)
		slug := e.thread(t, openapi.VisibilityPublished, pdf)

		id, _ := xid.FromString(pdf)
		bus.Publish(e.root, &message.EventAssetOCRCompleted{AssetID: id})

		summary := e.ready(t, slug, pdf)

		t.Run("reads_every_chunk_with_the_chat_model_unless_the_large_model_is_enabled", func(t *testing.T) {
			maps, reduces := rec.of(mapSchema), rec.of(reduceSchema)
			require.GreaterOrEqual(t, len(maps), 2)
			require.Len(t, reduces, 1)
			require.Contains(t, maps[0].prompt, "Abschnitt 1 von")
			require.Contains(t, maps[len(maps)-1].prompt, "Aufgabe 60")

			for _, c := range rec.all() {
				require.Equal(t, "chat", c.model)
				require.NotEmpty(t, c.system)
			}
			require.Equal(t, 250, maps[0].maxTokens)
			require.Equal(t, 500, reduces[0].maxTokens)
			require.Contains(t, reduces[0].prompt, "Seitenanzahl: 4")
			require.Contains(t, reduces[0].prompt, "- Endodontie")
		})

		t.Run("summary_has_the_fixed_format", func(t *testing.T) {
			for _, want := range []string{
				"<strong>Seitenanzahl:</strong> 4",
				"<strong>Dokumentart:</strong> Altklausur",
				"<strong>Fach:</strong> Zahnerhaltung",
				"<strong>Semester:</strong> WS 22/23",
				"<strong>Dozent/Uni:</strong> Universität Musterstadt",
				"<strong>Lösungen enthalten:</strong> nein",
				"<strong>Fragen/Aufgaben:</strong> ca. 120",
				"<strong>Kurzbeschreibung:</strong> Eine Altklausur",
				"<li>Wurzelkanalaufbereitung</li>",
			} {
				require.Contains(t, summary, want)
			}
			require.NotContains(t, summary, "Erfunden")

			res := e.get(t, slug, pdf)
			require.Equal(t, openapi.AttachmentSummaryQuality("full"), *res.Quality)
		})

		t.Run("stats_count_current_summaries", func(t *testing.T) {
			stats := tests.AssertRequest(e.cl.AdminOCRStatsWithResponse(e.root, e.admin))(t, http.StatusOK)
			require.Equal(t, "night", *stats.JSON200.PdfSummaryLargeModel)
			require.GreaterOrEqual(t, *stats.JSON200.PdfSummariesDone, 1)
			require.GreaterOrEqual(t, *stats.JSON200.PdfSummariesTotal, *stats.JSON200.PdfSummariesDone)
		})

		t.Run("outdated_summaries_are_queued_again", func(t *testing.T) {
			old := e.upload(t, "alt.pdf", examText, 1)
			oldID, _ := xid.FromString(old)
			require.NoError(t, e.assets.SetSummary(e.root, oldID, "<ul><li>alt</li></ul>", "h", "pdf-v1"))

			n, err := e.assets.QueueOutdatedPDFSummaries(e.root, pdf_summary.Version)
			require.NoError(t, err)
			require.GreaterOrEqual(t, n, 1)

			a, err := e.assetsQ.GetByID(e.root, oldID)
			require.NoError(t, err)
			require.Equal(t, string(ent_asset.AiSummaryStatusQueued), a.SummaryStatus)

			cur, err := e.assetsQ.GetByID(e.root, id)
			require.NoError(t, err)
			require.Equal(t, string(ent_asset.AiSummaryStatusDone), cur.SummaryStatus)
		})

		t.Run("changed_text_invalidates", func(t *testing.T) {
			_, err := e.assets.UpdateOCRCompleted(e.root, id, text+"\nNachtrag: Lösungsskizze zu Aufgabe 2 mit Kofferdam und Längenbestimmung.")
			require.NoError(t, err)
			res := e.get(t, slug, pdf)
			require.Equal(t, openapi.AttachmentSummaryStatusPending, res.Status)
		})
	})
}

func TestPDFSummaryBackgroundRetriesPoorAnswer(t *testing.T) {
	t.Parallel()

	english := `{"dokumentart":"Altklausur","fach":"Zahnerhaltung","kurzbeschreibung":"This is an old exam and it is about the root canal that is treated with the instruments.","themen":["Endodontie"]}`
	srv, rec := fakeModel(t, "kein json", english, reduceAnswer)

	setup(t, modelConfig(srv), func(e env, bus *pubsub.Bus) {
		e.enableBackground(t)

		pdf := e.upload(t, "altklausur-endo.pdf", examText, 1)
		slug := e.thread(t, openapi.VisibilityPublished, pdf)

		id, _ := xid.FromString(pdf)
		bus.Publish(e.root, &message.EventAssetOCRCompleted{AssetID: id})

		summary := e.ready(t, slug, pdf)
		require.Contains(t, summary, "Eine Altklausur aus der Zahnerhaltung")
		require.Len(t, rec.of(reduceSchema), 3)
	})
}

func TestPDFSummaryBackgroundGivesUp(t *testing.T) {
	t.Parallel()

	srv, rec := fakeModel(t, "kein json")

	setup(t, modelConfig(srv), func(e env, bus *pubsub.Bus) {
		e.enableBackground(t)

		pdf := e.upload(t, "altklausur-endo.pdf", examText, 1)
		e.thread(t, openapi.VisibilityPublished, pdf)

		id, _ := xid.FromString(pdf)
		bus.Publish(e.root, &message.EventAssetOCRCompleted{AssetID: id})

		require.Eventually(t, func() bool {
			a, err := e.assetsQ.GetByID(e.root, id)
			return err == nil && a.SummaryStatus == string(ent_asset.AiSummaryStatusFailed)
		}, 20*time.Second, 100*time.Millisecond)
		require.Len(t, rec.of(reduceSchema), 3)
	})
}

func TestPDFSummaryBackgroundKeepsQueuedWhenModelServerFails(t *testing.T) {
	t.Parallel()

	var mu sync.Mutex
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests++
		mu.Unlock()
		http.Error(w, `{"error":{"message":"model not found"}}`, http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)

	setup(t, modelConfig(srv), func(e env, bus *pubsub.Bus) {
		e.enableBackground(t)

		pdf := e.upload(t, "altklausur-endo.pdf", examText, 1)
		slug := e.thread(t, openapi.VisibilityPublished, pdf)

		id, _ := xid.FromString(pdf)
		bus.Publish(e.root, &message.EventAssetOCRCompleted{AssetID: id})

		require.Eventually(t, func() bool {
			mu.Lock()
			defer mu.Unlock()
			return requests > 0
		}, 20*time.Second, 100*time.Millisecond)

		require.Never(t, func() bool {
			a, err := e.assetsQ.GetByID(e.root, id)
			return err != nil || a.SummaryStatus != string(ent_asset.AiSummaryStatusQueued)
		}, 2*time.Second, 100*time.Millisecond)

		res := e.get(t, slug, pdf)
		require.Equal(t, openapi.AttachmentSummaryStatusPending, res.Status)
		require.NotEmpty(t, res.Preview)
	})
}

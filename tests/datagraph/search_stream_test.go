package search_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Southclaws/opt"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/services/semdex/semdex_indexer"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/config"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/tests"
)

type streamedResult struct {
	Items []struct {
		Ref struct {
			ID string `json:"id"`
		} `json:"ref"`
	} `json:"items"`
	SemanticMatches []string `json:"semantic_matches"`
}

func (r streamedResult) ids() []string {
	out := []string{}
	for _, item := range r.Items {
		out = append(out, item.Ref.ID)
	}
	return out
}

func TestSearchStream(t *testing.T) {
	t.Parallel()

	srv := meaningModelWithDelay(t, func() time.Duration { return 300 * time.Millisecond })

	integration.Test(t, &config.Config{
		LanguageModelProvider:       "openai",
		OpenAIBaseURL:               srv.URL + "/v1",
		LanguageModelChatModel:      "m",
		LanguageModelEmbeddingModel: "e",
		SemdexProvider:              "chromem",
		SemdexLocalPath:             t.TempDir(),
	}, e2e.Setup(), fx.Invoke(func(
		root context.Context,
		lc fx.Lifecycle,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
		idx *semdex_indexer.Indexer,
	) {
		lc.Append(fx.StartHook(func() {
			adminCtx, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			memberCtx, _ := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
			admin := sh.WithSession(adminCtx)
			member := sh.WithSession(memberCtx)

			cat, err := cl.CategoryCreateWithResponse(root, openapi.CategoryInitialProps{Name: uuid.NewString(), Colour: "#000"}, admin)
			tests.Ok(t, err, cat)

			create := func(title string, visibility openapi.Visibility) string {
				res, err := cl.ThreadCreateWithResponse(root, openapi.ThreadInitialProps{
					Title:      title,
					Body:       opt.New("<p>" + title + "</p>").Ptr(),
					Category:   opt.New(cat.JSON200.Id).Ptr(),
					Visibility: opt.New(visibility).Ptr(),
				}, admin)
				tests.Ok(t, err, res)
				return res.JSON200.Id
			}

			keyword := create("Spanngummi bestellen", openapi.VisibilityPublished)
			meaning := create("Kofferdam anlegen", openapi.VisibilityPublished)
			draft := create("Spanngummi Entwurf", openapi.VisibilityDraft)

			_, err = idx.Sync(root)
			require.NoError(t, err)

			stream := func(t *testing.T, params openapi.DatagraphSearchStreamParams) ([]string, []streamedResult) {
				res, err := cl.DatagraphSearchStream(root, &params, member)
				require.NoError(t, err)
				defer res.Body.Close()
				require.Equal(t, http.StatusOK, res.StatusCode)
				require.Contains(t, res.Header.Get("Content-Type"), "text/event-stream")
				body, err := io.ReadAll(res.Body)
				require.NoError(t, err)

				var events []string
				var results []streamedResult
				for block := range strings.SplitSeq(strings.TrimSpace(string(body)), "\n\n") {
					head, data, ok := strings.Cut(block, "\ndata: ")
					require.True(t, ok, block)
					event := strings.TrimPrefix(head, "event: ")
					events = append(events, event)
					if event == "results" {
						var r streamedResult
						require.NoError(t, json.Unmarshal([]byte(data), &r))
						results = append(results, r)
					}
				}
				return events, results
			}

			t.Run("word_matches_arrive_before_related_topics", func(t *testing.T) {
				events, results := stream(t, openapi.DatagraphSearchStreamParams{Q: opt.New("Spanngummi").Ptr()})

				require.Equal(t, "done", events[len(events)-1])
				require.GreaterOrEqual(t, len(results), 2)

				first, last := results[0], results[len(results)-1]
				require.Empty(t, first.SemanticMatches)
				require.NotContains(t, first.ids(), meaning)

				require.Contains(t, last.ids(), keyword)
				require.Contains(t, last.ids(), meaning)
				require.Equal(t, []string{meaning}, last.SemanticMatches)

				for _, r := range results {
					require.NotContains(t, r.ids(), draft)
				}
			})

			t.Run("ends_with_the_same_results_as_the_plain_search", func(t *testing.T) {
				_, results := stream(t, openapi.DatagraphSearchStreamParams{Q: opt.New("Spanngummi").Ptr()})
				plain, err := cl.DatagraphSearchWithResponse(root, &openapi.DatagraphSearchParams{Q: opt.New("Spanngummi").Ptr()}, member)
				tests.Ok(t, err, plain)

				var want streamedResult
				require.NoError(t, json.Unmarshal(plain.Body, &want))
				require.Equal(t, want, results[len(results)-1])
			})

			t.Run("no_matches_still_finishes", func(t *testing.T) {
				events, results := stream(t, openapi.DatagraphSearchStreamParams{Q: opt.New("zz").Ptr()})
				require.Equal(t, "done", events[len(events)-1])
				require.Empty(t, results[len(results)-1].Items)
			})

			t.Run("invalid_filter_is_a_regular_error", func(t *testing.T) {
				res, err := cl.DatagraphSearchStream(root, &openapi.DatagraphSearchStreamParams{
					Categories: &openapi.DatagraphCategoryQuery{"not-an-id"},
				}, member)
				require.NoError(t, err)
				defer res.Body.Close()
				require.GreaterOrEqual(t, res.StatusCode, 400)
				require.Less(t, res.StatusCode, 500)
			})
		}))
	}))
}

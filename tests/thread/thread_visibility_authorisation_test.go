package thread_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/Southclaws/opt"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/resources/settings"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/infrastructure/pubsub"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/tests"
)

func TestThreadVisibilityAuthorisation(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
	) {
		lc.Append(fx.StartHook(func() {
			memberCtx, _ := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
			adminCtx, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			sessionMember := sh.WithSession(memberCtx)
			sessionAdmin := sh.WithSession(adminCtx)
			category := createCategory(t, root, cl, sessionAdmin)

			setVisibility := func(slug string, v openapi.Visibility, session openapi.RequestEditorFn) (*openapi.ThreadUpdateResponse, error) {
				return cl.ThreadUpdateWithResponse(root, slug, openapi.ThreadMutableProps{
					Visibility: opt.New(v).Ptr(),
				}, session)
			}

			t.Run("author_cannot_leave_review", func(t *testing.T) {
				r := require.New(t)

				thr := tests.AssertRequest(cl.ThreadCreateWithResponse(root, openapi.ThreadInitialProps{
					Body:       opt.New("<p>Clean content</p>").Ptr(),
					Title:      "Held for review",
					Visibility: opt.New(openapi.VisibilityPublished).Ptr(),
					Category:   category,
				}, sessionMember))(t, http.StatusOK)

				held := tests.AssertRequest(setVisibility(thr.JSON200.Slug, openapi.VisibilityReview, sessionAdmin))(t, http.StatusOK)
				r.Equal(openapi.VisibilityReview, held.JSON200.Visibility)

				res, err := setVisibility(thr.JSON200.Slug, openapi.VisibilityPublished, sessionMember)
				tests.Status(t, err, res, http.StatusForbidden)

				res, err = setVisibility(thr.JSON200.Slug, openapi.VisibilityDraft, sessionMember)
				tests.Status(t, err, res, http.StatusForbidden)

				edited := tests.AssertRequest(cl.ThreadUpdateWithResponse(root, thr.JSON200.Slug, openapi.ThreadMutableProps{
					Body: opt.New("<p>Clean content, edited</p>").Ptr(),
				}, sessionMember))(t, http.StatusOK)
				r.Equal(openapi.VisibilityReview, edited.JSON200.Visibility)

				approved := tests.AssertRequest(setVisibility(thr.JSON200.Slug, openapi.VisibilityPublished, sessionAdmin))(t, http.StatusOK)
				r.Equal(openapi.VisibilityPublished, approved.JSON200.Visibility)
			})

			t.Run("author_can_publish_and_unpublish_own_draft", func(t *testing.T) {
				r := require.New(t)

				thr := tests.AssertRequest(cl.ThreadCreateWithResponse(root, openapi.ThreadInitialProps{
					Body:       opt.New("<p>Draft content</p>").Ptr(),
					Title:      "Own draft",
					Visibility: opt.New(openapi.VisibilityDraft).Ptr(),
					Category:   category,
				}, sessionMember))(t, http.StatusOK)

				published := tests.AssertRequest(setVisibility(thr.JSON200.Slug, openapi.VisibilityPublished, sessionMember))(t, http.StatusOK)
				r.Equal(openapi.VisibilityPublished, published.JSON200.Visibility)

				drafted := tests.AssertRequest(setVisibility(thr.JSON200.Slug, openapi.VisibilityDraft, sessionMember))(t, http.StatusOK)
				r.Equal(openapi.VisibilityDraft, drafted.JSON200.Visibility)
			})

			t.Run("author_cannot_set_review_or_unlisted", func(t *testing.T) {
				thr := tests.AssertRequest(cl.ThreadCreateWithResponse(root, openapi.ThreadInitialProps{
					Body:       opt.New("<p>Some content</p>").Ptr(),
					Title:      "Restricted transitions",
					Visibility: opt.New(openapi.VisibilityDraft).Ptr(),
					Category:   category,
				}, sessionMember))(t, http.StatusOK)

				res, err := setVisibility(thr.JSON200.Slug, openapi.VisibilityReview, sessionMember)
				tests.Status(t, err, res, http.StatusForbidden)

				res, err = setVisibility(thr.JSON200.Slug, openapi.VisibilityUnlisted, sessionMember)
				tests.Status(t, err, res, http.StatusForbidden)
			})
		}))
	}))
}

func TestThreadPublishContentCheck(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
		settingsRepo *settings.SettingsRepository,
		bus *pubsub.Bus,
	) {
		lc.Append(fx.StartHook(func() {
			memberCtx, member := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
			adminCtx, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			sessionMember := sh.WithSession(memberCtx)
			category := createCategory(t, root, cl, sh.WithSession(adminCtx))

			updateModerationSettings(t, root, settingsRepo, bus, settings.ModerationServiceSettings{
				WordBlockList:  opt.New([]string{"banned"}),
				WordReportList: opt.New([]string{"flagged"}),
			})

			createDraft := func(t *testing.T, title, body string) *openapi.ThreadCreateResponse {
				thr := tests.AssertRequest(cl.ThreadCreateWithResponse(root, openapi.ThreadInitialProps{
					Body:       opt.New(body).Ptr(),
					Title:      title,
					Visibility: opt.New(openapi.VisibilityDraft).Ptr(),
					Category:   category,
				}, sessionMember))(t, http.StatusOK)
				require.Equal(t, openapi.VisibilityDraft, thr.JSON200.Visibility)
				return thr
			}

			publish := func(slug string) (*openapi.ThreadUpdateResponse, error) {
				return cl.ThreadUpdateWithResponse(root, slug, openapi.ThreadMutableProps{
					Visibility: opt.New(openapi.VisibilityPublished).Ptr(),
				}, sessionMember)
			}

			requireRejected := func(t *testing.T, res *openapi.ThreadUpdateResponse, err error) {
				tests.Status(t, err, res, http.StatusBadRequest)
				require.NotNil(t, res.JSONDefault)
				require.NotNil(t, res.JSONDefault.Title)
				require.Equal(t, "Content violates community guidelines", *res.JSONDefault.Title)
			}

			t.Run("draft_with_blocked_body_cannot_be_published", func(t *testing.T) {
				thr := createDraft(t, "Draft with blocked body", "<p>This mentions a banned topic</p>")

				res, err := publish(thr.JSON200.Slug)
				requireRejected(t, res, err)

				get := tests.AssertRequest(cl.ThreadGetWithResponse(root, thr.JSON200.Slug, nil, sessionMember))(t, http.StatusOK)
				require.Equal(t, openapi.VisibilityDraft, get.JSON200.Visibility)
			})

			t.Run("draft_with_blocked_title_cannot_be_published", func(t *testing.T) {
				thr := createDraft(t, "A banned title", "<p>Harmless body</p>")

				res, err := publish(thr.JSON200.Slug)
				requireRejected(t, res, err)
			})

			t.Run("draft_with_report_word_stays_draft_until_published", func(t *testing.T) {
				thr := createDraft(t, "Draft with report word", "<p>This should be flagged</p>")

				edited := tests.AssertRequest(cl.ThreadUpdateWithResponse(root, thr.JSON200.Slug, openapi.ThreadMutableProps{
					Body: opt.New("<p>This should still be flagged</p>").Ptr(),
				}, sessionMember))(t, http.StatusOK)
				require.Equal(t, openapi.VisibilityDraft, edited.JSON200.Visibility)

				published := tests.AssertRequest(publish(thr.JSON200.Slug))(t, http.StatusOK)
				require.Equal(t, openapi.VisibilityReview, published.JSON200.Visibility)
				require.Equal(t, member.ID.String(), published.JSON200.Author.Id)
			})

			t.Run("clean_draft_publishes", func(t *testing.T) {
				thr := createDraft(t, "Clean draft", "<p>Nothing to see here</p>")

				published := tests.AssertRequest(publish(thr.JSON200.Slug))(t, http.StatusOK)
				require.Equal(t, openapi.VisibilityPublished, published.JSON200.Visibility)
			})

			t.Run("clean_published_create_is_unaffected", func(t *testing.T) {
				thr := tests.AssertRequest(cl.ThreadCreateWithResponse(root, openapi.ThreadInitialProps{
					Body:       opt.New("<p>Nothing to see here</p>").Ptr(),
					Title:      "Clean published thread",
					Visibility: opt.New(openapi.VisibilityPublished).Ptr(),
					Category:   category,
				}, sessionMember))(t, http.StatusOK)
				require.Equal(t, openapi.VisibilityPublished, thr.JSON200.Visibility)
			})

			t.Run("published_create_with_blocked_title_and_no_body_is_rejected", func(t *testing.T) {
				res, err := cl.ThreadCreateWithResponse(root, openapi.ThreadInitialProps{
					Title:      "Banned without a body",
					Visibility: opt.New(openapi.VisibilityPublished).Ptr(),
					Category:   category,
				}, sessionMember)
				tests.Status(t, err, res, http.StatusBadRequest)

				list := tests.AssertRequest(cl.ThreadListWithResponse(root, &openapi.ThreadListParams{
					Author: opt.New(member.Handle).Ptr(),
				}, sessionMember))(t, http.StatusOK)
				for _, th := range list.JSON200.Threads {
					require.NotEqual(t, "Banned without a body", th.Title, "a rejected thread must not be left published")
				}
			})
		}))
	}))
}

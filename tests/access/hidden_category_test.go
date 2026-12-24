package access_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/Southclaws/opt"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	"github.com/Southclaws/storyden/app/resources/account/notification"
	"github.com/Southclaws/storyden/app/resources/account/notification/notify_writer"
	"github.com/Southclaws/storyden/app/resources/datagraph"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/tests"
)

func TestHiddenCategories(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
		nw *notify_writer.Writer,
	) {
		lc.Append(fx.StartHook(func() {
			adminCtx, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			memberCtx, member := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
			staffCtx, staffAccount := e2e.WithAccount(root, aw, seed.Account_004_Loki)
			admin := sh.WithSession(adminCtx)
			memberSession := sh.WithSession(memberCtx)
			staff := sh.WithSession(staffCtx)

			role := tests.AssertRequest(cl.RoleCreateWithResponse(root, openapi.RoleCreateJSONRequestBody{
				Name:        "Moderation " + uuid.NewString(),
				Colour:      "blue",
				Permissions: openapi.PermissionList{openapi.MANAGECATEGORIES, openapi.MANAGEPOSTS},
			}, admin))(t, http.StatusOK).JSON200
			tests.AssertRequest(cl.AccountAddRoleWithResponse(root, staffAccount.Handle, role.Id, admin))(t, http.StatusOK)

			category := func(name string, parent *openapi.Identifier) *openapi.Category {
				return tests.AssertRequest(cl.CategoryCreateWithResponse(root, openapi.CategoryInitialProps{
					Colour: "#fe4efd", Description: name, Name: name + " " + uuid.NewString(), Parent: parent,
				}, admin))(t, http.StatusOK).JSON200
			}
			thread := func(title string, cat *openapi.Category, session openapi.RequestEditorFn) *openapi.Thread {
				return tests.AssertRequest(cl.ThreadCreateWithResponse(root, openapi.ThreadInitialProps{
					Title:      title,
					Body:       opt.New("<p>" + secret + "</p>").Ptr(),
					Category:   &cat.Id,
					Visibility: opt.New(openapi.VisibilityPublished).Ptr(),
				}, session))(t, http.StatusOK).JSON200
			}

			books := category("Buecher", nil)
			novels := category("Romane", &books.Id)
			open := category("Offen", nil)
			linked := openapi.CategoryRelatedIDs{books.Id}
			tests.AssertRequest(cl.CategoryUpdateWithResponse(root, open.Slug, openapi.CategoryMutableProps{Related: &linked}, admin))(t, http.StatusOK)

			inNovels := thread("Roman Thread", novels, memberSession)
			inOpen := thread("Offener Thread", open, memberSession)
			memberReply := tests.AssertRequest(cl.ReplyCreateWithResponse(root, inNovels.Slug, openapi.ReplyInitialProps{Body: "<p>antwort</p>"}, memberSession))(t, http.StatusOK).JSON200

			setHidden := func(t *testing.T, v bool) {
				res := tests.AssertRequest(cl.CategoryUpdateWithResponse(root, books.Slug, openapi.CategoryMutableProps{Hidden: &v}, admin))(t, http.StatusOK)
				require.Equal(t, v, *res.JSON200.Hidden)
			}
			categoryIDs := func(t *testing.T, eds ...openapi.RequestEditorFn) []string {
				res := tests.AssertRequest(cl.CategoryListWithResponse(root, eds...))(t, http.StatusOK)
				return lo.Map(res.JSON200.Categories, func(c openapi.Category, _ int) string { return c.Id })
			}
			threadList := func(t *testing.T, params *openapi.ThreadListParams, eds ...openapi.RequestEditorFn) *openapi.ThreadListResult {
				return tests.AssertRequest(cl.ThreadListWithResponse(root, params, eds...))(t, http.StatusOK).JSON200
			}
			threadIDs := func(l *openapi.ThreadListResult) []string {
				return lo.Map(l.Threads, func(x openapi.ThreadReference, _ int) string { return x.Id })
			}

			t.Run("only_administrators_may_hide", func(t *testing.T) {
				for _, s := range []openapi.RequestEditorFn{staff, memberSession} {
					tests.AssertRequest(cl.CategoryUpdateWithResponse(root, books.Slug, openapi.CategoryMutableProps{Hidden: lo.ToPtr(true)}, s))(t, http.StatusForbidden)
				}
				require.Contains(t, categoryIDs(t, memberSession), books.Id)
			})

			setHidden(t, true)

			outsiders := map[string][]openapi.RequestEditorFn{"member": {memberSession}, "staff": {staff}}

			for name, eds := range outsiders {
				t.Run("withheld_from_"+name, func(t *testing.T) {
					r := require.New(t)

					ids := categoryIDs(t, eds...)
					r.NotContains(ids, books.Id)
					r.NotContains(ids, novels.Id)
					r.Contains(ids, open.Id)

					tests.AssertRequest(cl.CategoryGetWithResponse(root, books.Slug, eds...))(t, http.StatusNotFound)
					tests.AssertRequest(cl.CategoryGetWithResponse(root, novels.Slug, eds...))(t, http.StatusNotFound)

					openCat := tests.AssertRequest(cl.CategoryGetWithResponse(root, open.Slug, eds...))(t, http.StatusOK)
					r.Empty(*openCat.JSON200.Related)

					all := threadList(t, nil, eds...)
					r.Equal([]string{inOpen.Id}, threadIDs(all))
					r.Equal(1, all.Results)
					r.Empty(threadList(t, &openapi.ThreadListParams{Categories: &openapi.CategorySlugListQuery{novels.Slug}}, eds...).Threads)

					tests.AssertRequest(cl.ThreadGetWithResponse(root, inNovels.Slug, nil, eds...))(t, http.StatusNotFound)
					tests.AssertRequest(cl.PostLocationGetWithResponse(root, &openapi.PostLocationGetParams{Id: memberReply.Id}, eds...))(t, http.StatusNotFound)

					search := tests.AssertRequest(cl.DatagraphSearchWithResponse(root, &openapi.DatagraphSearchParams{Q: lo.ToPtr(openapi.SearchQuery("Thread"))}, eds...))(t, http.StatusOK)
					r.NotContains(string(search.Body), inNovels.Id)

					stream := tests.AssertRequest(cl.DatagraphSearchStreamWithResponse(root, &openapi.DatagraphSearchStreamParams{Q: lo.ToPtr(openapi.SearchQuery("Thread"))}, eds...))(t, http.StatusOK)
					r.Contains(string(stream.Body), inOpen.Id)
					r.NotContains(string(stream.Body), inNovels.Id)
				})
			}

			t.Run("withheld_from_guest", func(t *testing.T) {
				res, err := cl.ThreadGetWithResponse(root, inNovels.Slug, nil)
				require.NoError(t, err)
				require.NotEqual(t, http.StatusOK, res.StatusCode())
				require.NotContains(t, string(res.Body), secret)
			})

			t.Run("writes_are_refused", func(t *testing.T) {
				create, err := cl.ThreadCreateWithResponse(root, openapi.ThreadInitialProps{
					Title: "Neu", Category: &novels.Id, Visibility: opt.New(openapi.VisibilityPublished).Ptr(),
				}, memberSession)
				tests.AssertRequest(create, err)(t, http.StatusNotFound)

				tests.AssertRequest(cl.ReplyCreateWithResponse(root, inNovels.Slug, openapi.ReplyInitialProps{Body: "<p>x</p>"}, memberSession))(t, http.StatusNotFound)
				tests.AssertRequest(cl.ThreadUpdateWithResponse(root, inNovels.Slug, openapi.ThreadMutableProps{Title: lo.ToPtr("x")}, memberSession))(t, http.StatusNotFound)
				tests.AssertRequest(cl.PostUpdateWithResponse(root, memberReply.Id, openapi.PostMutableProps{Body: lo.ToPtr("<p>x</p>")}, memberSession))(t, http.StatusNotFound)
				tests.AssertRequest(cl.CategoryUpdateWithResponse(root, novels.Slug, openapi.CategoryMutableProps{Name: lo.ToPtr("x")}, staff))(t, http.StatusNotFound)
				tests.AssertRequest(cl.CategoryDeleteWithResponse(root, books.Slug, openapi.CategoryDeleteProps{MoveTo: open.Id}, staff))(t, http.StatusNotFound)
			})

			t.Run("staff_edit_keeps_hidden_links", func(t *testing.T) {
				tests.AssertRequest(cl.CategoryUpdateWithResponse(root, open.Slug, openapi.CategoryMutableProps{Related: &openapi.CategoryRelatedIDs{}}, staff))(t, http.StatusOK)

				got := tests.AssertRequest(cl.CategoryGetWithResponse(root, open.Slug, admin))(t, http.StatusOK)
				require.Len(t, *got.JSON200.Related, 1)
			})

			t.Run("notifications_are_dropped", func(t *testing.T) {
				_, err := nw.Notification(root, member.ID, notification.EventThreadReply,
					opt.New[datagraph.ItemRef](&datagraph.Ref{ID: openapi.ParseID(inNovels.Id), Kind: datagraph.KindPost}),
					opt.NewEmpty[account.AccountID]())
				require.NoError(t, err)

				list := tests.AssertRequest(cl.NotificationListWithResponse(root, nil, memberSession))(t, http.StatusOK)
				require.Empty(t, list.JSON200.Notifications)
			})

			t.Run("administrator_still_sees_everything", func(t *testing.T) {
				r := require.New(t)

				list := tests.AssertRequest(cl.CategoryListWithResponse(root, admin))(t, http.StatusOK)
				got, ok := lo.Find(list.JSON200.Categories, func(c openapi.Category) bool { return c.Id == books.Id })
				r.True(ok)
				r.True(*got.Hidden)

				r.ElementsMatch([]string{inOpen.Id, inNovels.Id}, threadIDs(threadList(t, nil, admin)))
				tests.AssertRequest(cl.ThreadGetWithResponse(root, inNovels.Slug, nil, admin))(t, http.StatusOK)
			})

			t.Run("showing_again_restores_access", func(t *testing.T) {
				setHidden(t, false)

				require.Contains(t, categoryIDs(t, memberSession), novels.Id)
				tests.AssertRequest(cl.ThreadGetWithResponse(root, inNovels.Slug, nil, memberSession))(t, http.StatusOK)
				list := tests.AssertRequest(cl.NotificationListWithResponse(root, nil, memberSession))(t, http.StatusOK)
				require.NotEmpty(t, list.JSON200.Notifications)
			})
		}))
	}))
}

package trash_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/Southclaws/dt"
	"github.com/Southclaws/opt"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/services/trash"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/ent"
	"github.com/Southclaws/storyden/internal/infrastructure/db/softdelete"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/tests"
	"github.com/Southclaws/storyden/tests/library"
)

type client struct {
	t    *testing.T
	ctx  context.Context
	cl   *openapi.ClientWithResponses
	sess openapi.RequestEditorFn
}

func (c client) list(scope openapi.TrashListParamsScope) []openapi.TrashItem {
	c.t.Helper()
	return tests.AssertRequest(c.cl.TrashListWithResponse(c.ctx, &openapi.TrashListParams{Scope: &scope}, c.sess))(c.t, http.StatusOK).JSON200.Items
}

func (c client) ids(scope openapi.TrashListParamsScope) []string {
	c.t.Helper()
	return dt.Map(c.list(scope), func(i openapi.TrashItem) string { return i.Id })
}

func (c client) restore(id string, status int) *openapi.TrashItem {
	c.t.Helper()
	return tests.AssertRequest(c.cl.TrashRestoreWithResponse(c.ctx, id, c.sess))(c.t, status).JSON200
}

const (
	mine = openapi.TrashListParamsScopeMine
	all  = openapi.TrashListParamsScopeAll
)

func TestTrashPosts(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
	) {
		lc.Append(fx.StartHook(func() {
			adminCtx, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			memberCtx, _ := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
			otherCtx, _ := e2e.WithAccount(root, aw, seed.Account_005_Þórr)
			adminSession := sh.WithSession(adminCtx)
			memberSession := sh.WithSession(memberCtx)

			created := tests.AssertRequest(cl.CategoryCreateWithResponse(root, openapi.CategoryInitialProps{
				Colour:      "#fff",
				Description: "trash",
				Name:        "Trash " + uuid.NewString(),
			}, adminSession))(t, http.StatusOK).JSON200
			category := created.Id

			as := func(t *testing.T, ctx context.Context) client {
				return client{t: t, ctx: root, cl: cl, sess: sh.WithSession(ctx)}
			}
			createThread := func(t *testing.T, v openapi.Visibility) *openapi.Thread {
				return tests.AssertRequest(cl.ThreadCreateWithResponse(root, openapi.ThreadInitialProps{
					Title:      "Thread " + uuid.NewString(),
					Body:       opt.New("<p>body</p>").Ptr(),
					Category:   &category,
					Visibility: &v,
				}, memberSession))(t, http.StatusOK).JSON200
			}
			createReply := func(t *testing.T, slug string) string {
				return tests.AssertRequest(cl.ReplyCreateWithResponse(root, slug, openapi.ReplyInitialProps{
					Body: "<p>reply</p>",
				}, memberSession))(t, http.StatusOK).JSON200.Id
			}
			replyIDs := func(t *testing.T, slug string) []string {
				thr := tests.AssertRequest(cl.ThreadGetWithResponse(root, slug, nil, memberSession))(t, http.StatusOK).JSON200
				return dt.Map(thr.Replies.Replies, func(r openapi.Reply) string { return r.Id })
			}

			t.Run("thread_returns_with_only_the_replies_it_was_deleted_with", func(t *testing.T) {
				r := require.New(t)
				member := as(t, memberCtx)

				thr := createThread(t, openapi.VisibilityPublished)
				gone := createReply(t, thr.Slug)
				kept := createReply(t, thr.Slug)

				tests.AssertRequest(cl.PostDeleteWithResponse(root, gone, memberSession))(t, http.StatusOK)
				r.Contains(member.ids(mine), gone)

				tests.AssertRequest(cl.ThreadDeleteWithResponse(root, thr.Slug, memberSession))(t, http.StatusOK)
				ids := member.ids(mine)
				r.Contains(ids, thr.Id)
				r.NotContains(ids, kept)
				r.NotContains(ids, gone)

				item := member.restore(thr.Id, http.StatusOK)
				r.Equal(openapi.TrashItemKindThread, item.Kind)
				r.Equal(thr.Slug, item.Slug)
				r.Equal([]string{kept}, replyIDs(t, thr.Slug))
				r.NotContains(member.ids(mine), thr.Id)

				reply := member.restore(gone, http.StatusOK)
				r.Equal(openapi.TrashItemKindReply, reply.Kind)
				r.Equal(thr.Slug, reply.Slug)
				r.ElementsMatch([]string{gone, kept}, replyIDs(t, thr.Slug))

				member.restore(thr.Id, http.StatusNotFound)
			})

			t.Run("author_cannot_undo_a_moderator", func(t *testing.T) {
				r := require.New(t)
				member, other, admin := as(t, memberCtx), as(t, otherCtx), as(t, adminCtx)

				thr := createThread(t, openapi.VisibilityPublished)
				tests.AssertRequest(cl.ThreadDeleteWithResponse(root, thr.Slug, adminSession))(t, http.StatusOK)

				_, err := cl.ThreadDeleteWithResponse(root, thr.Slug, memberSession)
				r.NoError(err)
				_, err = cl.PostDeleteWithResponse(root, thr.Id, memberSession)
				r.NoError(err)

				r.NotContains(member.ids(mine), thr.Id)
				r.NotContains(member.ids(all), thr.Id)
				member.restore(thr.Id, http.StatusNotFound)
				other.restore(thr.Id, http.StatusNotFound)

				r.Contains(admin.ids(mine), thr.Id)
				admin.restore(thr.Id, http.StatusOK)
			})

			t.Run("moderator_sees_public_content_of_others_but_not_drafts", func(t *testing.T) {
				r := require.New(t)
				member, other, admin := as(t, memberCtx), as(t, otherCtx), as(t, adminCtx)

				public := createThread(t, openapi.VisibilityPublished)
				draft := createThread(t, openapi.VisibilityDraft)
				tests.AssertRequest(cl.ThreadDeleteWithResponse(root, public.Slug, memberSession))(t, http.StatusOK)
				tests.AssertRequest(cl.ThreadDeleteWithResponse(root, draft.Slug, memberSession))(t, http.StatusOK)

				r.Subset(member.ids(mine), []string{public.Id, draft.Id})
				r.NotContains(admin.ids(mine), public.Id)
				r.Contains(admin.ids(all), public.Id)
				r.NotContains(admin.ids(all), draft.Id)
				r.Empty(other.ids(all))

				admin.restore(draft.Id, http.StatusNotFound)
				other.restore(public.Id, http.StatusNotFound)
				member.restore(draft.Id, http.StatusOK)
			})

			t.Run("posts_in_hidden_categories_are_only_reachable_by_admins", func(t *testing.T) {
				r := require.New(t)
				staffCtx, staffAccount := e2e.WithAccount(root, aw, seed.Account_004_Loki)
				member, staff, admin := as(t, memberCtx), as(t, staffCtx), as(t, adminCtx)

				role := tests.AssertRequest(cl.RoleCreateWithResponse(root, openapi.RoleCreateJSONRequestBody{
					Name:        "Moderation " + uuid.NewString(),
					Colour:      "blue",
					Permissions: openapi.PermissionList{openapi.MANAGEPOSTS},
				}, adminSession))(t, http.StatusOK).JSON200
				tests.AssertRequest(cl.AccountAddRoleWithResponse(root, staffAccount.Handle, role.Id, adminSession))(t, http.StatusOK)

				gone := createThread(t, openapi.VisibilityPublished)
				open := createThread(t, openapi.VisibilityPublished)
				reply := createReply(t, open.Slug)
				tests.AssertRequest(cl.ThreadDeleteWithResponse(root, gone.Slug, memberSession))(t, http.StatusOK)
				tests.AssertRequest(cl.PostDeleteWithResponse(root, reply, memberSession))(t, http.StatusOK)
				ids := []string{gone.Id, reply}
				r.Subset(staff.ids(all), ids)

				setHidden := func(v bool) {
					tests.AssertRequest(cl.CategoryUpdateWithResponse(root, created.Slug, openapi.CategoryMutableProps{Hidden: &v}, adminSession))(t, http.StatusOK)
				}
				setHidden(true)
				defer setHidden(false)

				for _, id := range ids {
					r.NotContains(staff.ids(all), id)
					r.NotContains(member.ids(mine), id)
					staff.restore(id, http.StatusNotFound)
					member.restore(id, http.StatusNotFound)
				}
				r.Subset(admin.ids(all), ids)
				admin.restore(gone.Id, http.StatusOK)
			})

			t.Run("requires_authentication", func(t *testing.T) {
				res, err := cl.TrashListWithResponse(root, nil)
				tests.Status(t, err, res, http.StatusUnauthorized)
			})
		}))
	}))
}

func TestTrashNodes(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
		db *ent.Client,
		service *trash.Service,
	) {
		lc.Append(fx.StartHook(func() {
			adminCtx, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			session := sh.WithSession(adminCtx)

			create := func(t *testing.T, name string) *openapi.NodeCreateOK {
				props := library.UniqueNode(name)
				props.Visibility = opt.New(openapi.VisibilityPublished).Ptr()
				return tests.AssertRequest(cl.NodeCreateWithResponse(root, props, session))(t, http.StatusOK).JSON200
			}
			move := func(t *testing.T, parent, child string) {
				tests.AssertRequest(cl.NodeAddNodeWithResponse(root, parent, child, session))(t, http.StatusOK)
			}
			get := func(t *testing.T, slug string) *openapi.NodeWithChildren {
				return tests.AssertRequest(cl.NodeGetWithResponse(root, slug, &openapi.NodeGetParams{}, session))(t, http.StatusOK).JSON200
			}
			children := func(t *testing.T, slug string) []string {
				return dt.Map(get(t, slug).Children, func(n openapi.NodeWithChildren) string { return n.Id })
			}
			remove := func(t *testing.T, slug string, target *string) {
				tests.AssertRequest(cl.NodeDeleteWithResponse(root, slug, &openapi.NodeDeleteParams{TargetNode: target}, session))(t, http.StatusOK)
			}

			t.Run("restores_position_and_children", func(t *testing.T) {
				r := require.New(t)
				admin := client{t: t, ctx: root, cl: cl, sess: session}

				parent, page := create(t, "parent"), create(t, "page")
				child, moved := create(t, "child"), create(t, "moved")
				move(t, parent.Slug, page.Slug)
				move(t, page.Slug, child.Slug)
				move(t, page.Slug, moved.Slug)

				remove(t, page.Slug, nil)

				res, err := cl.NodeGetWithResponse(root, page.Slug, &openapi.NodeGetParams{}, session)
				tests.Status(t, err, res, http.StatusNotFound)
				r.Empty(children(t, parent.Slug))
				tree := tests.AssertRequest(cl.NodeListWithResponse(root, &openapi.NodeListParams{}, session))(t, http.StatusOK).JSON200.Nodes
				roots := dt.Map(tree, func(n openapi.NodeWithChildren) string { return n.Id })
				r.NotContains(roots, page.Id)
				r.Contains(roots, child.Id)

				move(t, parent.Slug, moved.Slug)

				items := admin.list(mine)
				r.Len(items, 1)
				r.Equal(page.Slug, items[0].Slug)

				r.Equal(page.Slug, admin.restore(page.Id, http.StatusOK).Slug)
				r.ElementsMatch([]string{page.Id, moved.Id}, children(t, parent.Slug))
				r.Equal([]string{child.Id}, children(t, page.Slug))
				r.Empty(admin.list(mine))
			})

			t.Run("restores_children_that_went_to_a_target", func(t *testing.T) {
				r := require.New(t)
				admin := client{t: t, ctx: root, cl: cl, sess: session}

				target, page, child := create(t, "target"), create(t, "page"), create(t, "child")
				move(t, page.Slug, child.Slug)
				remove(t, page.Slug, &target.Slug)
				r.Equal([]string{child.Id}, children(t, target.Slug))

				admin.restore(page.Id, http.StatusOK)
				r.Empty(children(t, target.Slug))
				r.Equal([]string{child.Id}, children(t, page.Slug))
			})

			t.Run("does_not_create_a_cycle", func(t *testing.T) {
				r := require.New(t)
				admin := client{t: t, ctx: root, cl: cl, sess: session}

				parent, page, child := create(t, "parent"), create(t, "page"), create(t, "child")
				move(t, parent.Slug, page.Slug)
				move(t, page.Slug, child.Slug)
				remove(t, page.Slug, nil)
				move(t, child.Slug, parent.Slug)

				admin.restore(page.Id, http.StatusOK)
				r.Equal([]string{parent.Id}, children(t, child.Slug))
				r.Equal([]string{page.Id}, children(t, parent.Slug))
				r.Empty(children(t, page.Slug))
			})

			t.Run("slug_can_be_reused", func(t *testing.T) {
				r := require.New(t)
				admin := client{t: t, ctx: root, cl: cl, sess: session}

				page := create(t, "page")
				remove(t, page.Slug, nil)

				replacement := tests.AssertRequest(cl.NodeCreateWithResponse(root, openapi.NodeInitialProps{
					Name: "replacement", Slug: &page.Slug,
				}, session))(t, http.StatusOK).JSON200

				restored := admin.restore(page.Id, http.StatusOK)
				r.NotEqual(page.Slug, restored.Slug)
				r.Equal(page.Id, get(t, restored.Slug).Id)
				r.Equal(replacement.Id, get(t, page.Slug).Id)
			})

			t.Run("collection_survives_trashed_page", func(t *testing.T) {
				r := require.New(t)

				page := create(t, "page")
				col := tests.AssertRequest(cl.CollectionCreateWithResponse(root, openapi.CollectionInitialProps{Name: "c"}, session))(t, http.StatusOK).JSON200
				tests.AssertRequest(cl.CollectionAddNodeWithResponse(root, col.Slug, page.Id, session))(t, http.StatusOK)
				remove(t, page.Slug, nil)

				got := tests.AssertRequest(cl.CollectionGetWithResponse(root, col.Slug, session))(t, http.StatusOK).JSON200
				r.Empty(got.Items)
			})

			t.Run("purged_after_retention", func(t *testing.T) {
				r := require.New(t)
				admin := client{t: t, ctx: root, cl: cl, sess: session}

				page := create(t, "page")
				remove(t, page.Slug, nil)
				count := len(admin.list(mine))

				n, err := service.Sweep(root, time.Now().Add(29*24*time.Hour))
				r.NoError(err)
				r.Zero(n)

				n, err = service.Sweep(root, time.Now().Add(31*24*time.Hour))
				r.NoError(err)
				r.Equal(count, n)

				_, err = db.Node.Get(softdelete.Include(root), openapi.ParseID(page.Id))
				r.True(ent.IsNotFound(err))
				admin.restore(page.Id, http.StatusNotFound)
			})
		}))
	}))
}

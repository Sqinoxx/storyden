package access_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/rs/xid"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/tests"
)

func TestAccessMembersPermission(t *testing.T) {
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
			admin := sh.WithSession(adminCtx)
			helperCtx, helper := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
			helperSession := sh.WithSession(helperCtx)
			memberCtx, _ := e2e.WithAccount(root, aw, seed.Account_004_Loki)
			memberSession := sh.WithSession(memberCtx)
			_, target := e2e.WithAccount(root, aw, seed.Account_006_Freyja)

			role := tests.AssertRequest(cl.RoleCreateWithResponse(root, openapi.RoleCreateJSONRequestBody{
				Name:        "teilnehmer-" + xid.New().String(),
				Colour:      "green",
				Permissions: openapi.PermissionList{openapi.MANAGEACCESSMEMBERS},
			}, admin))(t, http.StatusOK).JSON200
			tests.AssertRequest(cl.AccountAddRoleWithResponse(root, helper.Handle, role.Id, admin))(t, http.StatusOK)

			pass := tests.AssertRequest(cl.AccessPassCreateWithResponse(root, openapi.AccessPassInitialProps{
				Name: "Z4 " + xid.New().String(),
			}, admin))(t, http.StatusOK).JSON200

			t.Run("helper_cannot_create_edit_or_delete_passes", func(t *testing.T) {
				tests.AssertRequest(cl.AccessPassCreateWithResponse(root, openapi.AccessPassInitialProps{
					Name: "nope",
				}, helperSession))(t, http.StatusForbidden)
				name := "renamed"
				tests.AssertRequest(cl.AccessPassUpdateWithResponse(root, pass.Id, openapi.AccessPassMutableProps{
					Name: &name,
				}, helperSession))(t, http.StatusForbidden)
				tests.AssertRequest(cl.AccessPassDeleteWithResponse(root, pass.Id, helperSession))(t, http.StatusForbidden)
			})

			t.Run("helper_can_grant_list_and_revoke", func(t *testing.T) {
				tests.AssertRequest(cl.AccessGrantSetWithResponse(root, pass.Id, target.Handle, openapi.AccessGrantSetJSONRequestBody{}, helperSession))(t, http.StatusOK)
				tests.AssertRequest(cl.AccessGrantListWithResponse(root, &openapi.AccessGrantListParams{}, helperSession))(t, http.StatusOK)
				tests.AssertRequest(cl.AccessGrantHistoryWithResponse(root, &openapi.AccessGrantHistoryParams{AccountHandle: target.Handle}, helperSession))(t, http.StatusOK)
				tests.AssertRequest(cl.AccessGrantRemoveWithResponse(root, pass.Id, target.Handle, &openapi.AccessGrantRemoveParams{
					Action: openapi.Revoke,
				}, helperSession))(t, http.StatusOK)
			})

			t.Run("member_without_permission_cannot_create_or_grant", func(t *testing.T) {
				tests.AssertRequest(cl.AccessPassCreateWithResponse(root, openapi.AccessPassInitialProps{
					Name: "nope",
				}, memberSession))(t, http.StatusForbidden)
				tests.AssertRequest(cl.AccessGrantSetWithResponse(root, pass.Id, target.Handle, openapi.AccessGrantSetJSONRequestBody{}, memberSession))(t, http.StatusForbidden)
			})

			t.Run("guest_cannot_create", func(t *testing.T) {
				tests.AssertRequest(cl.AccessPassCreateWithResponse(root, openapi.AccessPassInitialProps{
					Name: "nope",
				}))(t, http.StatusUnauthorized)
			})
		}))
	}))
}

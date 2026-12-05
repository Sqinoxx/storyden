package access_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/rs/xid"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/tests"
)

func TestAccessPassCreatePermission(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
	) {
		lc.Append(fx.StartHook(func() {
			r := require.New(t)

			adminCtx, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			admin := sh.WithSession(adminCtx)
			creatorCtx, creator := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
			creatorSession := sh.WithSession(creatorCtx)
			memberCtx, _ := e2e.WithAccount(root, aw, seed.Account_004_Loki)
			memberSession := sh.WithSession(memberCtx)
			_, target := e2e.WithAccount(root, aw, seed.Account_006_Freyja)

			role := tests.AssertRequest(cl.RoleCreateWithResponse(root, openapi.RoleCreateJSONRequestBody{
				Name:        "paket-ersteller-" + xid.New().String(),
				Colour:      "green",
				Permissions: openapi.PermissionList{openapi.CREATEACCESSPASS},
			}, admin))(t, http.StatusOK).JSON200
			tests.AssertRequest(cl.AccountAddRoleWithResponse(root, creator.Handle, role.Id, admin))(t, http.StatusOK)

			t.Run("member_without_permission_cannot_create", func(t *testing.T) {
				tests.AssertRequest(cl.AccessPassCreateWithResponse(root, openapi.AccessPassInitialProps{
					Name: "nope",
				}, memberSession))(t, http.StatusForbidden)
			})

			t.Run("guest_cannot_create", func(t *testing.T) {
				tests.AssertRequest(cl.AccessPassCreateWithResponse(root, openapi.AccessPassInitialProps{
					Name: "nope",
				}))(t, http.StatusUnauthorized)
			})

			created := tests.AssertRequest(cl.AccessPassCreateWithResponse(root, openapi.AccessPassInitialProps{
				Name: "Z4 " + xid.New().String(),
			}, creatorSession))(t, http.StatusOK).JSON200
			r.NotEmpty(created.Id)

			t.Run("creator_cannot_edit_or_delete", func(t *testing.T) {
				name := "renamed"
				tests.AssertRequest(cl.AccessPassUpdateWithResponse(root, created.Id, openapi.AccessPassMutableProps{
					Name: &name,
				}, creatorSession))(t, http.StatusForbidden)
				tests.AssertRequest(cl.AccessPassDeleteWithResponse(root, created.Id, creatorSession))(t, http.StatusForbidden)
			})

			t.Run("creator_cannot_manage_grants", func(t *testing.T) {
				tests.AssertRequest(cl.AccessGrantListWithResponse(root, &openapi.AccessGrantListParams{}, creatorSession))(t, http.StatusForbidden)
				tests.AssertRequest(cl.AccessGrantSetWithResponse(root, created.Id, target.Handle, openapi.AccessGrantSetJSONRequestBody{}, creatorSession))(t, http.StatusForbidden)
			})
		}))
	}))
}

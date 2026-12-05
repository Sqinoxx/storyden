package drive_test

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

func TestDriveManagePermission(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), withFakeDrive(fakeDrive()), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
	) {
		lc.Append(fx.StartHook(func() {
			adminCtx, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			admin := sh.WithSession(adminCtx)

			withPermissions := func(t *testing.T, perms ...openapi.Permission) (context.Context, openapi.RequestEditorFn) {
				role := tests.AssertRequest(cl.RoleCreateWithResponse(root, openapi.RoleCreateJSONRequestBody{
					Name:        "drive-" + xid.New().String(),
					Colour:      "blue",
					Permissions: perms,
				}, admin))(t, http.StatusOK).JSON200

				ctx, acc := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
				tests.AssertRequest(cl.AccountAddRoleWithResponse(root, acc.Handle, role.Id, admin))(t, http.StatusOK)
				return ctx, sh.WithSession(ctx)
			}

			t.Run("manage_drive_can_manage_folders", func(t *testing.T) {
				ctx, session := withPermissions(t, openapi.MANAGEDRIVE)

				adminFolder := createFolder(t, cl, ctx, session, "Staff shelf", outsideRootID, "admin")

				tests.AssertRequest(cl.AdminDriveFolderListWithResponse(ctx, session))(t, http.StatusOK)
				tests.AssertRequest(cl.AdminDriveCredentialsGetWithResponse(ctx, session))(t, http.StatusOK)

				listed := tests.AssertRequest(cl.DriveFolderListWithResponse(ctx, session))(t, http.StatusOK)
				require.Contains(t, folderIDs(listed.JSON200.Folders), adminFolder)

				tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(ctx, openapi.AdminSettingsUpdateJSONRequestBody{
					Title: ptr("Nope"),
				}, session))(t, http.StatusForbidden)
			})

			t.Run("manage_settings_includes_drive", func(t *testing.T) {
				ctx, session := withPermissions(t, openapi.MANAGESETTINGS)

				tests.AssertRequest(cl.AdminDriveFolderListWithResponse(ctx, session))(t, http.StatusOK)
			})

			t.Run("other_settings_permission_cannot_manage_drive", func(t *testing.T) {
				ctx, session := withPermissions(t, openapi.MANAGEMARKETSETTINGS)

				tests.AssertRequest(cl.AdminDriveFolderListWithResponse(ctx, session))(t, http.StatusForbidden)
				tests.AssertRequest(cl.AdminDriveCredentialsGetWithResponse(ctx, session))(t, http.StatusForbidden)
				tests.AssertRequest(
					cl.AdminDriveFolderCreateWithResponse(ctx, openapi.AdminDriveFolderCreateJSONRequestBody{
						Name: "Sneaky",
						Link: rootDriveID,
					}, session),
				)(t, http.StatusForbidden)
			})
		}))
	}))
}

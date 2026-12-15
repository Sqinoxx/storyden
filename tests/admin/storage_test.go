package admin_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
)

func TestAdminStorage(t *testing.T) {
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
			adminSession := sh.WithSession(adminCtx)

			t.Run("admin_sees_primary_volume", func(t *testing.T) {
				resp, err := cl.AdminStorageGetWithResponse(adminCtx, adminSession)
				require.NoError(t, err)
				require.Equal(t, http.StatusOK, resp.StatusCode(), "%s", string(resp.Body))

				require.NotEmpty(t, resp.JSON200.Volumes)
				primary := resp.JSON200.Volumes[0]
				require.True(t, primary.Primary)
				require.True(t, primary.Online)
				require.NotNil(t, primary.Total)
				require.Positive(t, *primary.Total)
			})

			t.Run("admin_toggles_automount", func(t *testing.T) {
				on, off := true, false

				resp, err := cl.AdminStorageUpdateWithResponse(adminCtx, openapi.AdminStorageMutableProps{Automount: &on}, adminSession)
				require.NoError(t, err)
				require.Equal(t, http.StatusOK, resp.StatusCode(), "%s", string(resp.Body))
				require.True(t, resp.JSON200.Automount)

				get, err := cl.AdminStorageGetWithResponse(adminCtx, adminSession)
				require.NoError(t, err)
				require.True(t, get.JSON200.Automount)

				resp, err = cl.AdminStorageUpdateWithResponse(adminCtx, openapi.AdminStorageMutableProps{Automount: &off}, adminSession)
				require.NoError(t, err)
				require.Equal(t, http.StatusOK, resp.StatusCode())
				require.False(t, resp.JSON200.Automount)
			})

			t.Run("member_is_forbidden", func(t *testing.T) {
				memberCtx, _ := e2e.WithAccount(root, aw, seed.Account_004_Loki)
				memberSession := sh.WithSession(memberCtx)
				on := true

				get, err := cl.AdminStorageGetWithResponse(memberCtx, memberSession)
				require.NoError(t, err)
				require.Equal(t, http.StatusForbidden, get.StatusCode())

				upd, err := cl.AdminStorageUpdateWithResponse(memberCtx, openapi.AdminStorageMutableProps{Automount: &on}, memberSession)
				require.NoError(t, err)
				require.Equal(t, http.StatusForbidden, upd.StatusCode())
			})

			t.Run("guest_is_unauthorised", func(t *testing.T) {
				resp, err := cl.AdminStorageGetWithResponse(root)
				require.NoError(t, err)
				require.Equal(t, http.StatusUnauthorized, resp.StatusCode())
			})
		}))
	}))
}

package tests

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
)

func TestPrivateMetadataRequiresSession(t *testing.T) {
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
			admin := sh.WithSession(adminCtx)
			member := sh.WithSession(memberCtx)

			tag := "metadata" + xid.New().String()
			AssertRequest(cl.TagCreateWithResponse(root, openapi.TagCreateProps{Name: tag}, admin))(t, http.StatusOK)

			t.Run("guest", func(t *testing.T) {
				AssertRequest(cl.GetVersionWithResponse(root))(t, http.StatusUnauthorized)
				AssertRequest(cl.GetSpecWithResponse(root))(t, http.StatusUnauthorized)
				AssertRequest(cl.GetDocsWithResponse(root))(t, http.StatusUnauthorized)
				AssertRequest(cl.TagListWithResponse(root, nil))(t, http.StatusUnauthorized)
				AssertRequest(cl.TagGetWithResponse(root, tag))(t, http.StatusUnauthorized)
				AssertRequest(cl.RoleListWithResponse(root))(t, http.StatusUnauthorized)
				AssertRequest(cl.AccessPassListWithResponse(root))(t, http.StatusUnauthorized)
			})

			t.Run("member", func(t *testing.T) {
				AssertRequest(cl.GetVersionWithResponse(root, member))(t, http.StatusOK)
				spec := AssertRequest(cl.GetSpecWithResponse(root, member))(t, http.StatusOK)
				require.Contains(t, string(spec.Body), `"openapi"`)
				AssertRequest(cl.GetDocsWithResponse(root, member))(t, http.StatusOK)
				AssertRequest(cl.TagListWithResponse(root, nil, member))(t, http.StatusOK)
				AssertRequest(cl.TagGetWithResponse(root, tag, member))(t, http.StatusOK)
				AssertRequest(cl.RoleListWithResponse(root, member))(t, http.StatusOK)
				AssertRequest(cl.AccessPassListWithResponse(root, member))(t, http.StatusOK)
			})
		}))
	}))
}

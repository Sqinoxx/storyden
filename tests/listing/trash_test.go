package listing_test

import (
	"context"
	"net/http"
	"path"
	"testing"

	"github.com/Southclaws/opt"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	"github.com/Southclaws/storyden/app/resources/asset"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/config"
	"github.com/Southclaws/storyden/internal/infrastructure/object"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/tests"
)

func TestListingsRestoreFromTrash(t *testing.T) {
	t.Parallel()

	integration.Test(t, &config.Config{OCREnabled: false, OCRBackfillEnabled: false}, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
		objects object.Storer,
	) {
		lc.Append(fx.StartHook(func() {
			sellerCtx, _ := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
			sellerSession := sh.WithSession(sellerCtx)
			strangerCtx, _ := e2e.WithAccount(root, aw, seed.Account_005_Þórr)
			strangerSession := sh.WithSession(strangerCtx)
			adminCtx, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			adminSession := sh.WithSession(adminCtx)

			tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(root, openapi.AdminSettingsUpdateJSONRequestBody{
				Services: &openapi.AdminSettingsServiceProps{
					Market: &openapi.MarketServiceSettings{Enabled: opt.New(true).Ptr()},
				},
			}, adminSession))(t, http.StatusOK)
			tests.AssertRequest(cl.AccountPhoneSetWithResponse(root, openapi.AccountPhoneSetProps{Phone: "+4915112345678"}, sellerSession))(t, http.StatusOK)

			image := uploadPNG(t, root, cl, sellerSession, "trash.png")

			create := func(t *testing.T) *openapi.Listing {
				return tests.AssertRequest(cl.ListingCreateWithResponse(root, openapi.ListingInitialProps{
					Title:     "Lehrbuch",
					Price:     1000,
					PriceType: openapi.ListingPriceTypeFixed,
					Category:  "books",
					Condition: openapi.ListingConditionUsed,
					AssetIds:  &[]string{image.Id},
				}, sellerSession))(t, http.StatusOK).JSON200
			}

			t.Run("seller_restores_with_images", func(t *testing.T) {
				r := require.New(t)

				l := create(t)
				tests.AssertRequest(cl.ListingDeleteWithResponse(root, l.Slug, sellerSession))(t, http.StatusOK)

				res, err := cl.ListingGetWithResponse(root, l.Slug, nil, sellerSession)
				tests.Status(t, err, res, http.StatusNotFound)

				denied, err := cl.TrashRestoreWithResponse(root, l.Id, strangerSession)
				tests.Status(t, err, denied, http.StatusNotFound)

				restored := tests.AssertRequest(cl.TrashRestoreWithResponse(root, l.Id, sellerSession))(t, http.StatusOK).JSON200
				r.Equal(openapi.TrashItemKindListing, restored.Kind)

				got := tests.AssertRequest(cl.ListingGetWithResponse(root, restored.Slug, nil, sellerSession))(t, http.StatusOK).JSON200
				r.Len(got.Assets, 1)
				exists, err := objects.Exists(root, path.Join(asset.AssetsSubdirectory, image.Filename))
				r.NoError(err)
				r.True(exists)
			})

			t.Run("seller_cannot_undo_a_moderator", func(t *testing.T) {
				l := create(t)
				tests.AssertRequest(cl.ListingDeleteWithResponse(root, l.Slug, adminSession))(t, http.StatusOK)

				denied, err := cl.TrashRestoreWithResponse(root, l.Id, sellerSession)
				tests.Status(t, err, denied, http.StatusNotFound)

				tests.AssertRequest(cl.TrashRestoreWithResponse(root, l.Id, adminSession))(t, http.StatusOK)
			})
		}))
	}))
}

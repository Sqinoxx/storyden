package listing_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/Southclaws/opt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	"github.com/Southclaws/storyden/app/resources/listing"
	"github.com/Southclaws/storyden/app/resources/listing/listing_repo"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/services/listing/listing_manager"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/config"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/tests"
)

func TestListingViewAndFavouriteCounts(t *testing.T) {
	t.Parallel()

	integration.Test(t, &config.Config{OCREnabled: false, OCRBackfillEnabled: false}, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
		repo *listing_repo.Repository,
	) {
		lc.Append(fx.StartHook(func() {
			sellerCtx, _ := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
			sellerSession := sh.WithSession(sellerCtx)
			buyerCtx, buyer := e2e.WithAccount(root, aw, seed.Account_004_Loki)
			buyerSession := sh.WithSession(buyerCtx)
			otherCtx, _ := e2e.WithAccount(root, aw, seed.Account_005_Þórr)
			otherSession := sh.WithSession(otherCtx)
			adminCtx, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			adminSession := sh.WithSession(adminCtx)

			tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(root, openapi.AdminSettingsUpdateJSONRequestBody{
				Services: &openapi.AdminSettingsServiceProps{
					Market: &openapi.MarketServiceSettings{Enabled: opt.New(true).Ptr()},
				},
			}, adminSession))(t, http.StatusOK)
			tests.AssertRequest(cl.AccountPhoneSetWithResponse(root, openapi.AccountPhoneSetProps{Phone: "+436641234582"}, sellerSession))(t, http.StatusOK)

			created := tests.AssertRequest(cl.ListingCreateWithResponse(root, openapi.ListingInitialProps{
				Title:     "Winkelstück NSK",
				Price:     5000,
				PriceType: openapi.ListingPriceTypeFixed,
				Category:  "instruments",
				Condition: openapi.ListingConditionUsed,
			}, sellerSession))(t, http.StatusOK).JSON200

			ownerView := func() *openapi.Listing {
				return tests.AssertRequest(cl.ListingGetWithResponse(root, created.Slug, nil, sellerSession))(t, http.StatusOK).JSON200
			}

			t.Run("new_listing_has_zero_counts", func(t *testing.T) {
				l := ownerView()
				require.NotNil(t, l.ViewCount)
				require.NotNil(t, l.FavouriteCount)
				assert.Equal(t, 0, *l.ViewCount)
				assert.Equal(t, 0, *l.FavouriteCount)
			})

			t.Run("owner_views_do_not_count", func(t *testing.T) {
				ownerView()
				assert.Equal(t, 0, *ownerView().ViewCount)
			})

			t.Run("prefetch_does_not_count", func(t *testing.T) {
				params := &openapi.ListingGetParams{Prefetch: opt.New(true).Ptr()}
				tests.AssertRequest(cl.ListingGetWithResponse(root, created.Slug, params, buyerSession))(t, http.StatusOK)
				assert.Equal(t, 0, *ownerView().ViewCount)
			})

			t.Run("counts_hidden_from_others", func(t *testing.T) {
				l := tests.AssertRequest(cl.ListingGetWithResponse(root, created.Slug, nil, buyerSession))(t, http.StatusOK).JSON200
				assert.Nil(t, l.ViewCount)
				assert.Nil(t, l.FavouriteCount)
			})

			t.Run("repeat_views_within_window_count_once", func(t *testing.T) {
				tests.AssertRequest(cl.ListingGetWithResponse(root, created.Slug, nil, buyerSession))(t, http.StatusOK)
				tests.AssertRequest(cl.ListingGetWithResponse(root, created.Slug, nil, buyerSession))(t, http.StatusOK)
				assert.Equal(t, 1, *ownerView().ViewCount)
			})

			t.Run("each_member_counts", func(t *testing.T) {
				tests.AssertRequest(cl.ListingGetWithResponse(root, created.Slug, nil, otherSession))(t, http.StatusOK)
				assert.Equal(t, 2, *ownerView().ViewCount)
			})

			t.Run("view_after_window_counts_again", func(t *testing.T) {
				counted, err := repo.RecordView(root, listing.ID(openapi.ParseID(created.Id)), account.AccountID(buyer.ID), time.Now().Add(listing_manager.ViewWindow+time.Minute), listing_manager.ViewWindow)
				require.NoError(t, err)
				assert.True(t, counted)
				assert.Equal(t, 3, *ownerView().ViewCount)
			})

			t.Run("favourites_counted", func(t *testing.T) {
				tests.AssertRequest(cl.ListingFavouriteAddWithResponse(root, created.Slug, buyerSession))(t, http.StatusOK)
				tests.AssertRequest(cl.ListingFavouriteAddWithResponse(root, created.Slug, otherSession))(t, http.StatusOK)
				assert.Equal(t, 2, *ownerView().FavouriteCount)

				tests.AssertRequest(cl.ListingFavouriteRemoveWithResponse(root, created.Slug, otherSession))(t, http.StatusOK)
				assert.Equal(t, 1, *ownerView().FavouriteCount)
			})

			t.Run("counts_in_mine_list", func(t *testing.T) {
				scope := openapi.ListingListParamsScopeMine
				res := tests.AssertRequest(cl.ListingListWithResponse(root, &openapi.ListingListParams{Scope: &scope}, sellerSession))(t, http.StatusOK).JSON200
				require.Len(t, res.Listings, 1)
				assert.Equal(t, 3, *res.Listings[0].ViewCount)
				assert.Equal(t, 1, *res.Listings[0].FavouriteCount)
			})
		}))
	}))
}

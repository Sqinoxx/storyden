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

	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	"github.com/Southclaws/storyden/app/resources/listing"
	"github.com/Southclaws/storyden/app/resources/listing/listing_repo"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/config"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/tests"
)

func TestListingPriceDropBadge(t *testing.T) {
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
			buyerCtx, _ := e2e.WithAccount(root, aw, seed.Account_004_Loki)
			buyerSession := sh.WithSession(buyerCtx)
			adminCtx, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			adminSession := sh.WithSession(adminCtx)

			tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(root, openapi.AdminSettingsUpdateJSONRequestBody{
				Services: &openapi.AdminSettingsServiceProps{
					Market: &openapi.MarketServiceSettings{Enabled: opt.New(true).Ptr()},
				},
			}, adminSession))(t, http.StatusOK)
			tests.AssertRequest(cl.AccountPhoneSetWithResponse(root, openapi.AccountPhoneSetProps{Phone: "+436641234581"}, sellerSession))(t, http.StatusOK)

			created := tests.AssertRequest(cl.ListingCreateWithResponse(root, openapi.ListingInitialProps{
				Title:     "Lupenbrille Zeiss",
				Price:     12000,
				PriceType: openapi.ListingPriceTypeNegotiable,
				Category:  "instruments",
				Condition: openapi.ListingConditionUsed,
			}, sellerSession))(t, http.StatusOK).JSON200

			update := func(p openapi.ListingMutableProps) *openapi.Listing {
				return tests.AssertRequest(cl.ListingUpdateWithResponse(root, created.Slug, p, sellerSession))(t, http.StatusOK).JSON200
			}
			get := func() *openapi.Listing {
				return tests.AssertRequest(cl.ListingGetWithResponse(root, created.Slug, nil, buyerSession))(t, http.StatusOK).JSON200
			}

			t.Run("new_listing_has_no_drop", func(t *testing.T) {
				assert.Nil(t, created.PriceDrop)
			})

			t.Run("increase_has_no_drop", func(t *testing.T) {
				assert.Nil(t, update(openapi.ListingMutableProps{Price: opt.New(13000).Ptr()}).PriceDrop)
			})

			t.Run("drop_is_visible_to_buyers", func(t *testing.T) {
				r := require.New(t)
				before := time.Now()
				update(openapi.ListingMutableProps{Price: opt.New(10000).Ptr()})

				l := get()
				r.NotNil(l.PriceDrop)
				assert.Equal(t, 13000, l.PriceDrop.PreviousPrice)
				assert.WithinDuration(t, before, l.PriceDrop.DroppedAt, 5*time.Second)
				assert.WithinDuration(t, l.PriceDrop.DroppedAt.Add(10*24*time.Hour), l.PriceDrop.EndsAt, time.Second)
			})

			t.Run("second_drop_keeps_original_price", func(t *testing.T) {
				l := update(openapi.ListingMutableProps{Price: opt.New(8000).Ptr()})
				require.NotNil(t, l.PriceDrop)
				assert.Equal(t, 13000, l.PriceDrop.PreviousPrice)
			})

			t.Run("partial_raise_keeps_drop", func(t *testing.T) {
				l := update(openapi.ListingMutableProps{Price: opt.New(9000).Ptr()})
				require.NotNil(t, l.PriceDrop)
				assert.Equal(t, 13000, l.PriceDrop.PreviousPrice)
			})

			t.Run("raise_to_original_clears_drop", func(t *testing.T) {
				assert.Nil(t, update(openapi.ListingMutableProps{Price: opt.New(13000).Ptr()}).PriceDrop)
			})

			t.Run("drop_hidden_after_ten_days", func(t *testing.T) {
				update(openapi.ListingMutableProps{Price: opt.New(11000).Ptr()})
				require.NotNil(t, get().PriceDrop)

				_, err := repo.Update(root, listing.ID(openapi.ParseID(created.Id)), listing_repo.WithPriceDrop(13000, time.Now().Add(-10*24*time.Hour-time.Minute)))
				require.NoError(t, err)
				assert.Nil(t, get().PriceDrop)
			})

			t.Run("free_hides_drop", func(t *testing.T) {
				l := update(openapi.ListingMutableProps{PriceType: opt.New(openapi.ListingPriceTypeFree).Ptr()})
				assert.Nil(t, l.PriceDrop)
			})

			t.Run("sold_hides_drop", func(t *testing.T) {
				update(openapi.ListingMutableProps{PriceType: opt.New(openapi.ListingPriceTypeFixed).Ptr(), Price: opt.New(13000).Ptr()})
				require.NotNil(t, update(openapi.ListingMutableProps{Price: opt.New(9000).Ptr()}).PriceDrop)
				assert.Nil(t, update(openapi.ListingMutableProps{Status: opt.New(openapi.ListingStatusSold).Ptr()}).PriceDrop)
			})
		}))
	}))
}

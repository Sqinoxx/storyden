package listing_test

import (
	"context"
	"net/http"
	"path"
	"testing"
	"time"

	"github.com/Southclaws/opt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	"github.com/Southclaws/storyden/app/resources/asset"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/resources/settings"
	"github.com/Southclaws/storyden/app/services/listing/listing_purge"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/config"
	"github.com/Southclaws/storyden/internal/ent"
	ent_asset "github.com/Southclaws/storyden/internal/ent/asset"
	ent_listing "github.com/Southclaws/storyden/internal/ent/listing"
	"github.com/Southclaws/storyden/internal/infrastructure/object"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/tests"
)

func TestListingsSoldPurge(t *testing.T) {
	t.Parallel()

	integration.Test(t, &config.Config{OCREnabled: false, OCRBackfillEnabled: false}, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
		db *ent.Client,
		purger *listing_purge.Purger,
		objects object.Storer,
	) {
		lc.Append(fx.StartHook(func() {
			sellerCtx, _ := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
			sellerSession := sh.WithSession(sellerCtx)
			adminCtx, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			adminSession := sh.WithSession(adminCtx)

			tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(root, openapi.AdminSettingsUpdateJSONRequestBody{
				Services: &openapi.AdminSettingsServiceProps{
					Market: &openapi.MarketServiceSettings{Enabled: opt.New(true).Ptr()},
				},
			}, adminSession))(t, http.StatusOK)
			tests.AssertRequest(cl.AccountPhoneSetWithResponse(root, openapi.AccountPhoneSetProps{Phone: "+4915112345678"}, sellerSession))(t, http.StatusOK)

			own := uploadPNG(t, root, cl, sellerSession, "own.png")
			shared := uploadPNG(t, root, cl, sellerSession, "shared.png")

			create := func(title string, assets ...string) *openapi.Listing {
				body := openapi.ListingInitialProps{
					Title:     title,
					Price:     1000,
					PriceType: openapi.ListingPriceTypeFixed,
					Category:  "books",
					Condition: openapi.ListingConditionUsed,
				}
				if len(assets) > 0 {
					body.AssetIds = &assets
				}
				return tests.AssertRequest(cl.ListingCreateWithResponse(root, body, sellerSession))(t, http.StatusOK).JSON200
			}

			setStatus := func(l *openapi.Listing, s openapi.ListingStatus) {
				tests.AssertRequest(cl.ListingUpdateWithResponse(root, l.Slug, openapi.ListingMutableProps{
					Status: opt.New(s).Ptr(),
				}, sellerSession))(t, http.StatusOK)
			}

			soldAt := func(l *openapi.Listing) *time.Time {
				row, err := db.Listing.Get(root, openapi.ParseID(l.Id))
				require.NoError(t, err)
				return row.SoldAt
			}

			assetExists := func(a openapi.Asset) bool {
				ok, err := db.Asset.Query().Where(ent_asset.ID(openapi.ParseID(a.Id))).Exist(root)
				require.NoError(t, err)
				return ok
			}

			fileExists := func(a openapi.Asset) bool {
				ok, err := objects.Exists(root, path.Join(asset.AssetsSubdirectory, a.Filename))
				require.NoError(t, err)
				return ok
			}

			sold := create("Verkauft", own.Id, shared.Id)
			stillListed := create("Noch da", shared.Id)
			reverted := create("Doch nicht verkauft")
			reserved := create("Reserviert")

			t.Run("sold_at_tracks_status", func(t *testing.T) {
				r := require.New(t)

				r.Nil(soldAt(sold))

				setStatus(sold, openapi.ListingStatusSold)
				first := soldAt(sold)
				r.NotNil(first)
				r.WithinDuration(time.Now(), *first, time.Minute)

				setStatus(sold, openapi.ListingStatusSold)
				r.Equal(first.UnixNano(), soldAt(sold).UnixNano())

				setStatus(reverted, openapi.ListingStatusSold)
				r.NotNil(soldAt(reverted))
				setStatus(reverted, openapi.ListingStatusActive)
				r.Nil(soldAt(reverted))

				setStatus(reserved, openapi.ListingStatusReserved)
				r.Nil(soldAt(reserved))
			})

			t.Run("kept_within_retention", func(t *testing.T) {
				a := assert.New(t)

				a.True(fileExists(own))
				a.Equal(0, purger.Sweep(root, time.Now().Add(99*24*time.Hour)))
				tests.AssertRequest(cl.ListingGetWithResponse(root, sold.Slug, nil, sellerSession))(t, http.StatusOK)
			})

			t.Run("purged_after_retention", func(t *testing.T) {
				a := assert.New(t)

				a.Equal(1, purger.Sweep(root, time.Now().Add(101*24*time.Hour)))

				gone, err := cl.ListingGetWithResponse(root, sold.Slug, nil, sellerSession)
				tests.Status(t, err, gone, http.StatusNotFound)

				_, err = db.Listing.Get(root, openapi.ParseID(sold.Id))
				a.True(ent.IsNotFound(err))

				a.False(assetExists(own))
				a.False(fileExists(own))
				ownFile, err := cl.AssetGetWithResponse(root, own.Filename, &openapi.AssetGetParams{}, sellerSession)
				tests.Status(t, err, ownFile, http.StatusNotFound)

				a.True(assetExists(shared))
				a.True(fileExists(shared))
				tests.AssertRequest(cl.AssetGetWithResponse(root, shared.Filename, &openapi.AssetGetParams{}, sellerSession))(t, http.StatusOK)

				for _, l := range []*openapi.Listing{stillListed, reverted, reserved} {
					tests.AssertRequest(cl.ListingGetWithResponse(root, l.Slug, nil, sellerSession))(t, http.StatusOK)
				}

				a.Equal(0, purger.Sweep(root, time.Now().Add(101*24*time.Hour)))
			})
		}))
	}))
}

func TestListingsExpiredPurge(t *testing.T) {
	t.Parallel()

	integration.Test(t, &config.Config{OCREnabled: false, OCRBackfillEnabled: false}, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
		db *ent.Client,
		purger *listing_purge.Purger,
		objects object.Storer,
	) {
		lc.Append(fx.StartHook(func() {
			sellerCtx, _ := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
			sellerSession := sh.WithSession(sellerCtx)
			adminCtx, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			adminSession := sh.WithSession(adminCtx)

			setMarket := func(m openapi.MarketServiceSettings) {
				tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(root, openapi.AdminSettingsUpdateJSONRequestBody{
					Services: &openapi.AdminSettingsServiceProps{Market: &m},
				}, adminSession))(t, http.StatusOK)
			}

			setMarket(openapi.MarketServiceSettings{Enabled: opt.New(true).Ptr()})
			tests.AssertRequest(cl.AccountPhoneSetWithResponse(root, openapi.AccountPhoneSetProps{Phone: "+4915112345678"}, sellerSession))(t, http.StatusOK)

			create := func(title string, assets ...string) *openapi.Listing {
				body := openapi.ListingInitialProps{
					Title:     title,
					Price:     1000,
					PriceType: openapi.ListingPriceTypeFixed,
					Category:  "books",
					Condition: openapi.ListingConditionUsed,
				}
				if len(assets) > 0 {
					body.AssetIds = &assets
				}
				return tests.AssertRequest(cl.ListingCreateWithResponse(root, body, sellerSession))(t, http.StatusOK).JSON200
			}

			setStatus := func(l *openapi.Listing, s openapi.ListingStatus) {
				tests.AssertRequest(cl.ListingUpdateWithResponse(root, l.Slug, openapi.ListingMutableProps{
					Status: opt.New(s).Ptr(),
				}, sellerSession))(t, http.StatusOK)
			}

			exists := func(l *openapi.Listing) bool {
				ok, err := db.Listing.Query().Where(ent_listing.ID(openapi.ParseID(l.Id))).Exist(root)
				require.NoError(t, err)
				return ok
			}

			image := uploadPNG(t, root, cl, sellerSession, "expired.png")
			expired := create("Abgelaufen", image.Id)
			reserved := create("Reserviert und abgelaufen")
			setStatus(reserved, openapi.ListingStatusReserved)
			sold := create("Verkauft")
			setStatus(sold, openapi.ListingStatusSold)

			expiry := expired.ExpiresAt

			t.Run("default_retention_exposed", func(t *testing.T) {
				info := tests.AssertRequest(cl.GetInfoWithResponse(root))(t, http.StatusOK)
				assert.Equal(t, settings.DefaultExpiredRetentionDays, *info.JSON200.MarketplaceExpiredRetentionDays)
			})

			t.Run("shorter_retention_from_admin", func(t *testing.T) {
				a := assert.New(t)

				setMarket(openapi.MarketServiceSettings{ExpiredRetentionDays: opt.New(10).Ptr()})
				get := tests.AssertRequest(cl.AdminSettingsGetWithResponse(root, adminSession))(t, http.StatusOK)
				a.Equal(10, *get.JSON200.Services.Market.ExpiredRetentionDays)
				info := tests.AssertRequest(cl.GetInfoWithResponse(root))(t, http.StatusOK)
				a.Equal(10, *info.JSON200.MarketplaceExpiredRetentionDays)

				a.Equal(0, purger.Sweep(root, expiry.Add(9*24*time.Hour)))
				a.True(exists(expired))
				a.True(exists(sold))

				setMarket(openapi.MarketServiceSettings{ExpiredRetentionDays: opt.New(settings.DefaultExpiredRetentionDays).Ptr()})
			})

			t.Run("kept_within_retention", func(t *testing.T) {
				a := assert.New(t)
				a.Equal(1, purger.Sweep(root, expiry.Add(119*24*time.Hour)))
				a.True(exists(expired))
				a.True(exists(reserved))
				a.False(exists(sold))
			})

			t.Run("purged_after_retention", func(t *testing.T) {
				a := assert.New(t)

				a.Equal(2, purger.Sweep(root, expiry.Add(121*24*time.Hour)))
				a.False(exists(expired))
				a.False(exists(reserved))

				ok, err := db.Asset.Query().Where(ent_asset.ID(openapi.ParseID(image.Id))).Exist(root)
				require.NoError(t, err)
				a.False(ok)
				fileOK, err := objects.Exists(root, path.Join(asset.AssetsSubdirectory, image.Filename))
				require.NoError(t, err)
				a.False(fileOK)

				a.Equal(0, purger.Sweep(root, expiry.Add(121*24*time.Hour)))
			})

			t.Run("unexpired_listing_survives", func(t *testing.T) {
				fresh := create("Noch aktiv")
				assert.Equal(t, 0, purger.Sweep(root, fresh.ExpiresAt.Add(-time.Hour)))
				assert.True(t, exists(fresh))
			})
		}))
	}))
}

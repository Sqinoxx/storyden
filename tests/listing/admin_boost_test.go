package listing_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/Southclaws/opt"
	"github.com/jmoiron/sqlx"
	"github.com/rs/xid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	"github.com/Southclaws/storyden/app/resources/listing/listing_repo"
	"github.com/Southclaws/storyden/app/resources/pagination"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/tests"
)

func TestListingsAdminBoost(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
		repo *listing_repo.Repository,
		db *sqlx.DB,
	) {
		lc.Append(fx.StartHook(func() {
			adminCtx, admin := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			adminSession := sh.WithSession(adminCtx)
			sellerCtx, seller := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
			sellerSession := sh.WithSession(sellerCtx)
			strangerCtx, _ := e2e.WithAccount(root, aw, seed.Account_005_Þórr)
			strangerSession := sh.WithSession(strangerCtx)

			tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(root, openapi.AdminSettingsUpdateJSONRequestBody{
				Services: &openapi.AdminSettingsServiceProps{
					Market: &openapi.MarketServiceSettings{Enabled: opt.New(true).Ptr()},
				},
			}, adminSession))(t, http.StatusOK)

			base := time.Now().Add(-time.Hour)
			expires := time.Now().Add(24 * time.Hour)

			mk := func(ownerAdmin bool, title, category string, price int, minutesAgo int) {
				owner := seller.ID
				if ownerAdmin {
					owner = admin.ID
				}
				l, err := repo.Create(root, owner, title, expires,
					listing_repo.WithCategory(category),
					listing_repo.WithPrice(price),
				)
				require.NoError(t, err)
				_, err = db.ExecContext(root, db.Rebind("UPDATE listings SET created_at = ? WHERE id = ?"), base.Add(-time.Duration(minutesAgo)*time.Minute), xid.ID(l.ID))
				require.NoError(t, err)
			}

			mk(true, "Admin Inserat", "books", 500, 100)
			for i := 0; i < 8; i++ {
				mk(false, fmt.Sprintf("Seller %d", i), "other", 1000+i, i*10)
			}
			mk(false, "Seller Buch", "books", 50, 15)

			titles := func(p openapi.ListingListParams, session openapi.RequestEditorFn) []string {
				resp := tests.AssertRequest(cl.ListingListWithResponse(root, &p, session))(t, http.StatusOK)
				out := []string{}
				for _, l := range resp.JSON200.Listings {
					out = append(out, l.Title)
				}
				return out
			}

			t.Run("admin_in_top_five_by_default", func(t *testing.T) {
				a := assert.New(t)

				got := titles(openapi.ListingListParams{}, strangerSession)
				a.Equal([]string{
					"Seller 0", "Seller 1", "Seller Buch", "Seller 2", "Admin Inserat",
					"Seller 3", "Seller 4", "Seller 5", "Seller 6", "Seller 7",
				}, got)
			})

			t.Run("natural_position_when_already_top_five", func(t *testing.T) {
				a := assert.New(t)

				got := titles(openapi.ListingListParams{Category: opt.New[openapi.ListingCategoryQuery]("books").Ptr()}, strangerSession)
				a.Equal([]string{"Seller Buch", "Admin Inserat"}, got)
			})

			t.Run("price_sort_untouched", func(t *testing.T) {
				a := assert.New(t)

				got := titles(openapi.ListingListParams{Sort: opt.New(openapi.ListingListParamsSortPriceDesc).Ptr()}, strangerSession)
				a.Equal("Admin Inserat", got[len(got)-2])
			})

			t.Run("own_scope_untouched", func(t *testing.T) {
				a := assert.New(t)

				got := titles(openapi.ListingListParams{Scope: opt.New(openapi.ListingListParamsScopeMine).Ptr()}, sellerSession)
				a.NotContains(got, "Admin Inserat")
			})

			t.Run("paging_has_no_gaps_or_duplicates", func(t *testing.T) {
				r := require.New(t)

				all := []string{}
				for page := uint(1); page <= 4; page++ {
					res, err := repo.ListWithAdminBoost(root, pagination.NewPageParams(page, 3), listing_repo.SortNewest, listing_repo.WithActiveAt(time.Now()))
					r.NoError(err)
					r.Equal(4, res.TotalPages)
					for _, l := range res.Items {
						all = append(all, l.Title)
					}
				}

				r.Equal([]string{
					"Seller 0", "Seller 1", "Seller Buch", "Seller 2", "Admin Inserat",
					"Seller 3", "Seller 4", "Seller 5", "Seller 6", "Seller 7",
				}, all)
			})
		}))
	}))
}

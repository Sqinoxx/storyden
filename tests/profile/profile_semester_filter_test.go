package account_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/rs/xid"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/services/account/semester"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/internal/utils"
	"github.com/Southclaws/storyden/tests"
)

func TestProfileSemesterFilter(t *testing.T) {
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

			group := "sem-" + xid.New().String()[12:]

			signup := func(suffix string, meta map[string]any) string {
				handle := group + "-" + suffix
				res := tests.AssertRequest(cl.AuthPasswordSignupWithResponse(root, nil, openapi.AuthPair{
					Identifier: handle,
					Token:      "password",
				}))(t, http.StatusOK)
				id := account.AccountID(utils.Must(xid.FromString(res.JSON200.Id)))
				if meta != nil {
					_, err := aw.Update(root, id, account_writer.SetMetadata(meta))
					require.NoError(t, err)
				}
				return handle
			}

			academic := func(sem int, recorded time.Time) map[string]any {
				return map[string]any{
					semester.MetadataKey: map[string]any{
						"semester": sem,
						"term":     semester.TermFor(recorded).String(),
					},
				}
			}

			now := time.Now()
			lastYear := now.AddDate(-1, 0, 0)

			fifth := signup("fifth", academic(5, now))
			advanced := signup("advanced", academic(3, lastYear))
			eighth := signup("eighth", academic(8, now))
			graduated := signup("graduated", academic(11, lastYear))
			unset := signup("unset", nil)
			malformed := signup("malformed", map[string]any{
				semester.MetadataKey: map[string]any{"semester": "five"},
			})
			suspended := signup("suspended", academic(5, now))
			tests.AssertRequest(cl.AdminAccountBanCreateWithResponse(root, suspended, adminSession))(t, http.StatusOK)

			profiles := func(t *testing.T, params openapi.ProfileListParams) []string {
				t.Helper()
				res := tests.AssertRequest(cl.ProfileListWithResponse(root, &params, adminSession))(t, http.StatusOK)
				require.Equal(t, len(res.JSON200.Profiles), res.JSON200.Results)
				handles := []string{}
				for _, p := range res.JSON200.Profiles {
					handles = append(handles, p.Handle)
				}
				return handles
			}

			accounts := func(t *testing.T, params openapi.AccountListParams) []string {
				t.Helper()
				res := tests.AssertRequest(cl.AccountListWithResponse(root, &params, adminSession))(t, http.StatusOK)
				handles := []string{}
				for _, a := range res.JSON200.Accounts {
					handles = append(handles, a.Handle)
				}
				return handles
			}

			for name, tc := range map[string]struct {
				semester int
				members  []string
				accounts []string
			}{
				"current_and_advanced": {5, []string{fifth, advanced}, []string{fifth, advanced, suspended}},
				"other_semester":       {8, []string{eighth}, []string{eighth}},
				"empty_semester":       {2, []string{}, []string{}},
				"finished":             {semester.Finished, []string{graduated}, []string{graduated}},
				"unknown":              {semester.Unknown, []string{unset, malformed}, []string{unset, malformed}},
			} {
				t.Run(name, func(t *testing.T) {
					r := require.New(t)
					r.ElementsMatch(tc.members, profiles(t, openapi.ProfileListParams{Q: &group, Semester: &tc.semester}))
					r.ElementsMatch(tc.accounts, accounts(t, openapi.AccountListParams{Q: &group, Semester: &tc.semester}))
				})
			}

			t.Run("combines_with_other_filters", func(t *testing.T) {
				five := 5
				require.Equal(t, []string{fifth}, profiles(t, openapi.ProfileListParams{Q: &fifth, Semester: &five}))
			})

			t.Run("matches_the_published_member_counts", func(t *testing.T) {
				stats := tests.AssertRequest(cl.ProfileStatsWithResponse(root, adminSession))(t, http.StatusOK)
				for _, point := range stats.JSON200.BySemester {
					require.Len(t, profiles(t, openapi.ProfileListParams{Semester: &point.Semester}), point.Count)
				}
			})
		}))
	}))
}

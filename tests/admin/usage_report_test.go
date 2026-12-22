package admin_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/rs/xid"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	usage_data "github.com/Southclaws/storyden/app/resources/analytics"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/ent"
	"github.com/Southclaws/storyden/internal/ent/post"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
)

func TestUsageReport(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
		repo *usage_data.Repository,
		db *ent.Client,
	) {
		lc.Append(fx.StartHook(func() {
			r := require.New(t)

			adminCtx, adminAcc := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			admin := sh.WithSession(adminCtx)
			memberCtx, memberAcc := e2e.WithAccount(root, aw, seed.Account_004_Loki)
			member := sh.WithSession(memberCtx)

			hidden, err := db.Category.Create().SetName("Hidden").SetSlug("usage-hidden").SetHidden(true).Save(root)
			r.NoError(err)
			thread, err := db.Post.Create().SetTitle("Secret thread").SetSlug("secret").SetBody("").SetShort("").
				SetUpdatedAt(time.Now()).SetLastReplyAt(time.Now()).SetVisibility(post.VisibilityPublished).
				SetAccountPosts(xid.ID(memberAcc.ID)).SetCategoryID(hidden.ID).Save(root)
			r.NoError(err)

			set := func(day, metric, dimension, key string, count, sum int64) {
				r.NoError(repo.SetCounters(root, usage_data.Counters{
					{Day: day, Metric: metric, Dimension: dimension, Key: key}: {Count: count, Sum: sum},
				}))
			}
			set("2026-03-01", "signup", "", "", 1, 0)
			set("2026-03-02", "thread", "", "", 3, 0)
			set("2026-03-09", "thread", "", "", 4, 0)
			set("2026-03-09", "thread", "audience", "team", 1, 0)
			set("2026-03-10", "thread", "", "", 5, 0)
			set("2026-03-10", "thread", "hour", "14", 5, 0)
			set("2026-03-09", "visit", "", "", 10, 0)
			set("2026-03-09", "visit", "device", "mobile", 7, 0)
			set("2026-03-10", "visit", "device", "mobile", 1, 0)
			set("2026-03-10", "visit", "device", "desktop", 2, 0)
			set("2026-03-10", "page_view", "thread", thread.ID.String(), 6, 0)
			set("2026-03-09", "online_peak", "", "", 8, 0)
			set("2026-03-10", "online_peak", "", "", 5, 0)
			set("2026-03-09", "contributor", "", "", 4, 0)

			at := time.Date(2026, 3, 9, 12, 0, 0, 0, time.UTC)
			for _, day := range []string{"2026-03-09", "2026-03-10"} {
				r.NoError(repo.AddActivity(root, map[usage_data.ActivityKey]usage_data.Activity{
					{AccountID: xid.ID(memberAcc.ID), Day: day}: {FirstSeenAt: at, LastSeenAt: at},
				}))
			}
			r.NoError(repo.AddActivity(root, map[usage_data.ActivityKey]usage_data.Activity{
				{AccountID: xid.ID(adminAcc.ID), Day: "2026-03-10"}: {FirstSeenAt: at, LastSeenAt: at},
			}))

			str := func(s string) *string { return &s }
			previous := openapi.StatisticsReportComparePrevious
			get := func(p openapi.AdminStatisticsReportParams, as openapi.RequestEditorFn) *openapi.AdminStatisticsReportResponse {
				resp, err := cl.AdminStatisticsReportWithResponse(root, &p, as)
				r.NoError(err)
				return resp
			}

			metrics := []string{"thread", "visit", "online_peak", "contributor", "active_members"}
			breakdown := []string{"visit:device", "page_view:thread"}
			resp := get(openapi.AdminStatisticsReportParams{
				From: str("2026-03-08"), To: str("2026-03-14"), Compare: &previous,
				Metric: &metrics, Breakdown: &breakdown, Heatmap: str("thread"),
			}, admin)
			r.Equal(http.StatusOK, resp.StatusCode(), string(resp.Body))
			got := resp.JSON200
			r.Equal("2026-03-01", *got.PreviousFrom)
			r.Equal(openapi.StatisticsReportStepDay, got.Step)

			thr := got.Metrics[0]
			r.EqualValues(9, thr.Current.Count)
			r.EqualValues(3, thr.Previous.Count)
			r.Len(thr.Points, 7)
			r.EqualValues(4, thr.Points[1].Current.Count)
			r.EqualValues(3, thr.Points[1].Previous.Count, "days line up by their position")

			visit := got.Metrics[1]
			r.EqualValues(10, visit.Current.Count)
			r.Nil(visit.Previous, "nothing was counted back then")
			r.Nil(visit.Points[0].Current)
			r.EqualValues(8, got.Metrics[2].Current.Count, "highest day")
			r.InDelta(4.0/7, got.Metrics[3].Current.Count, 0.001, "average per day")
			r.EqualValues(2, got.Metrics[4].Current.Count, "everybody counts once")

			r.EqualValues(10, got.Breakdowns[0].Total)
			r.Equal("mobile", got.Breakdowns[0].Items[0].Key)
			r.EqualValues(8, got.Breakdowns[0].Items[0].Count)
			r.Equal("Secret thread", *got.Breakdowns[1].Items[0].Label)

			r.Len(got.Heatmap, 7*24)
			r.EqualValues(5, got.Heatmap[24+14].Count, "2026-03-10 is a Tuesday")

			team := get(openapi.AdminStatisticsReportParams{
				From: str("2026-03-08"), To: str("2026-03-14"), Segment: str("team"), Metric: &metrics,
			}, admin).JSON200
			r.EqualValues(1, team.Metrics[0].Current.Count)
			r.False(team.Metrics[2].Segmented)
			r.EqualValues(8, team.Metrics[2].Current.Count)
			r.EqualValues(1, team.Metrics[4].Current.Count)

			day := get(openapi.AdminStatisticsReportParams{From: str("2026-03-10"), To: str("2026-03-10"), Metric: &metrics}, admin).JSON200
			r.Equal(openapi.StatisticsReportStepHour, day.Step)
			r.EqualValues(5, day.Metrics[0].Points[14].Current.Count)
			r.EqualValues(0, day.Metrics[0].Points[13].Current.Count)

			all := get(openapi.AdminStatisticsReportParams{Metric: &metrics}, admin).JSON200
			r.Equal("2026-03-01", all.From)
			r.EqualValues(12, all.Metrics[0].Current.Count)

			r.Equal(http.StatusForbidden, get(openapi.AdminStatisticsReportParams{}, member).StatusCode())
			unknown := []string{"nope"}
			r.Equal(http.StatusBadRequest, get(openapi.AdminStatisticsReportParams{Metric: &unknown}, admin).StatusCode())
			r.Equal(http.StatusBadRequest, get(openapi.AdminStatisticsReportParams{Segment: str("nope")}, admin).StatusCode())
			r.Equal(http.StatusBadRequest, get(openapi.AdminStatisticsReportParams{From: str("2026-03-10"), To: str("2026-03-01")}, admin).StatusCode())

			labels, err := repo.Labels(root, "thread", []string{thread.ID.String()}, false)
			r.NoError(err)
			r.Empty(labels, "hidden content stays unnamed for others")
		}))
	}))
}

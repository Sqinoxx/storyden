package admin_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Southclaws/opt"
	"github.com/rs/xid"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	usage_data "github.com/Southclaws/storyden/app/resources/analytics"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/services/analytics"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/ent"
	"github.com/Southclaws/storyden/internal/ent/analyticscounter"
	"github.com/Southclaws/storyden/internal/ent/analyticsevent"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
)

const browserUA = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/142.0.0.0 Safari/537.36"

func TestUsageCollection(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
		db *ent.Client,
		collector *analytics.Collector,
		usage *analytics.Service,
	) {
		lc.Append(fx.StartHook(func() {
			r := require.New(t)

			adminCtx, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			admin := sh.WithSession(adminCtx)
			memberCtx, _ := e2e.WithAccount(root, aw, seed.Account_004_Loki)
			member := sh.WithSession(memberCtx)
			today := usage_data.Day(time.Now())

			browser := func(_ context.Context, req *http.Request) error {
				req.Header.Set("User-Agent", browserUA)
				return nil
			}
			send := func(entries ...analytics.Entry) {
				body, err := json.Marshal(analytics.Report{Events: entries})
				r.NoError(err)
				resp, err := cl.SendBeaconWithBodyWithResponse(root, "text/plain", strings.NewReader(string(body)), member, browser)
				r.NoError(err)
				r.Equal(http.StatusAccepted, resp.StatusCode())
				collector.Flush(root, false)
			}
			count := func(metric string) int64 {
				row, err := db.AnalyticsCounter.Query().Where(
					analyticscounter.Day(today), analyticscounter.Metric(metric),
					analyticscounter.Dimension(""), analyticscounter.Key(""),
				).Only(root)
				if ent.IsNotFound(err) {
					return 0
				}
				r.NoError(err)
				return row.Count
			}

			cat, err := cl.CategoryCreateWithResponse(root, openapi.CategoryInitialProps{Name: "Usage" + xid.New().String(), Colour: "#123456"}, admin)
			r.NoError(err)
			r.Equal(http.StatusOK, cat.StatusCode())
			published := openapi.VisibilityPublished
			thread, err := cl.ThreadCreateWithResponse(root, openapi.ThreadInitialProps{
				Title: "Usage thread", Body: opt.New("<p>Text</p>").Ptr(), Category: &cat.JSON200.Id, Visibility: &published,
			}, member)
			r.NoError(err)
			r.Equal(http.StatusOK, thread.StatusCode())

			view := analytics.Entry{Type: "page_view", Path: "/t/" + thread.JSON200.Slug, First: true}
			send(view)
			send(view)

			r.EqualValues(2, count("page_view"))
			r.EqualValues(1, count("visit"))
			events, err := db.AnalyticsEvent.Query().Where(analyticsevent.Kind("page_view")).All(root)
			r.NoError(err)
			r.Len(events, 2)
			r.Equal(thread.JSON200.Id, events[0].TargetKey)
			activity, err := db.AccountActivity.Query().Only(root)
			r.NoError(err)
			r.Equal(2, activity.PageViews)

			r.NoError(usage.Maintain(root, time.Now()))
			r.EqualValues(1, count("thread"))
			r.EqualValues(1, count("contributor"))
			r.EqualValues(1, count("active"))
			r.EqualValues(1, count("active_30d"))
			r.EqualValues(2, count("signup"))

			before, err := cl.AdminStatisticsWithResponse(root, admin)
			r.NoError(err)
			r.Equal(1, before.JSON200.Totals.Threads)

			deleted, err := cl.ThreadDeleteWithResponse(root, thread.JSON200.Slug, member)
			r.NoError(err)
			r.Equal(http.StatusOK, deleted.StatusCode())
			r.NoError(usage.Maintain(root, time.Now()))
			r.EqualValues(0, count("thread"))

			after, err := cl.AdminStatisticsWithResponse(root, admin)
			r.NoError(err)
			r.Equal(0, after.JSON200.Totals.Threads, "deleted threads do not count")

			status, err := cl.AdminStatisticsCollectionGetWithResponse(root, admin)
			r.NoError(err)
			r.Equal(http.StatusOK, status.StatusCode())
			r.Equal(2, status.JSON200.Events.Count)
			r.Equal(today, *status.JSON200.Events.Since)
			r.True(*status.JSON200.Settings.Pages)

			forbidden, err := cl.AdminStatisticsCollectionGetWithResponse(root, member)
			r.NoError(err)
			r.Equal(http.StatusForbidden, forbidden.StatusCode())

			off := false
			update, err := cl.AdminSettingsUpdateWithResponse(root, openapi.AdminSettingsMutableProps{
				Services: &openapi.AdminSettingsServiceProps{Statistics: &openapi.StatisticsServiceSettings{Pages: &off}},
			}, admin)
			r.NoError(err)
			r.Equal(http.StatusOK, update.StatusCode())
			r.False(*update.JSON200.Services.Statistics.Pages)
			send(view)
			r.EqualValues(2, count("page_view"))

			wiped, err := cl.AdminStatisticsCollectionDeleteWithResponse(root, &openapi.AdminStatisticsCollectionDeleteParams{Scope: openapi.Everything}, admin)
			r.NoError(err)
			r.Equal(http.StatusNoContent, wiped.StatusCode())
			r.EqualValues(0, count("page_view"))
			r.Zero(db.AccountActivity.Query().CountX(root))
			r.NoError(usage.Maintain(root, time.Now()))
			r.EqualValues(2, count("signup"), "regular data is worked out again")
		}))
	}))
}

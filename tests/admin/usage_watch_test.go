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
	"github.com/Southclaws/storyden/app/services/analytics/analytics_watch"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/ent"
	"github.com/Southclaws/storyden/internal/ent/notification"
	"github.com/Southclaws/storyden/internal/infrastructure/mailer"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/tests"
)

func TestUsageWatch(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
		repo *usage_data.Repository,
		watch *analytics_watch.Service,
		mailSender mailer.Sender,
		db *ent.Client,
	) {
		inbox := mailSender.(*mailer.Mock)

		lc.Append(fx.StartHook(func() {
			r := require.New(t)

			adminCtx, adminAcc := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			admin := sh.WithSession(adminCtx)
			memberCtx, _ := e2e.WithAccount(root, aw, seed.Account_004_Loki)
			member := sh.WithSession(memberCtx)
			odin := xid.ID(adminAcc.ID)

			address := xid.New().String() + "@example.com"
			r.NoError(db.Email.Create().SetAccountID(odin).SetEmailAddress(address).
				SetVerificationCode("123456").SetVerified(true).Exec(root))

			now := time.Now()
			searches := func(day time.Time, count int64) {
				r.NoError(repo.SetCounters(root, usage_data.Counters{
					{Day: usage_data.Day(day), Metric: "search"}: {Count: count},
				}))
			}
			for i := range 60 {
				searches(now.AddDate(0, 0, -i), 20)
			}

			forbidden, err := cl.AdminStatisticsWatchWithResponse(root, member)
			r.NoError(err)
			r.Equal(http.StatusForbidden, forbidden.StatusCode())

			view, err := cl.AdminStatisticsViewCreateWithResponse(root, openapi.StatisticsViewInput{Name: " Semesterstart ", Query: "zeitraum=semester", Shared: true}, admin)
			r.NoError(err)
			r.Equal(http.StatusOK, view.StatusCode(), string(view.Body))
			r.Equal("Semesterstart", view.JSON200.Name)
			views, err := cl.AdminStatisticsViewListWithResponse(root, admin)
			r.NoError(err)
			r.True(views.JSON200.Views[0].Own)
			removed, err := cl.AdminStatisticsViewDeleteWithResponse(root, view.JSON200.Id, admin)
			r.NoError(err)
			r.Equal(http.StatusNoContent, removed.StatusCode())
			removed, err = cl.AdminStatisticsViewDeleteWithResponse(root, view.JSON200.Id, admin)
			r.NoError(err)
			r.Equal(http.StatusNotFound, removed.StatusCode())

			goal, err := cl.AdminStatisticsGoalCreateWithResponse(root, openapi.StatisticsGoalInput{Measure: "search", Period: openapi.StatisticsGoalPeriodWeek, Target: 10}, admin)
			r.NoError(err)
			r.Equal(http.StatusOK, goal.StatusCode(), string(goal.Body))
			r.Equal(openapi.StatisticsGoalStateReached, goal.JSON200.State)
			r.Len(goal.JSON200.Earlier, 5)
			r.InDelta(140, *goal.JSON200.Earlier[4].Value, 0.001)
			raised, err := cl.AdminStatisticsGoalUpdateWithResponse(root, goal.JSON200.Id, openapi.StatisticsGoalInput{Measure: "search", Period: openapi.StatisticsGoalPeriodWeek, Target: 500}, admin)
			r.NoError(err)
			r.NotEqual(openapi.StatisticsGoalStateReached, raised.JSON200.State)

			rule := openapi.StatisticsAlertInput{
				Measure: "search", Condition: openapi.StatisticsAlertConditionAbove, Threshold: 500,
				Window: openapi.StatisticsAlertWindowDay, Enabled: true,
			}
			alert, err := cl.AdminStatisticsAlertCreateWithResponse(root, rule, admin)
			r.NoError(err)
			r.Equal(http.StatusOK, alert.StatusCode(), string(alert.Body))
			r.Nil(alert.JSON200.TriggeredAt)
			r.InDelta(20, *alert.JSON200.Value, 0.001)
			rule.Measure = "luck"
			invalid, err := cl.AdminStatisticsAlertCreateWithResponse(root, rule, admin)
			r.NoError(err)
			r.Equal(http.StatusBadRequest, invalid.StatusCode())

			sub, err := cl.AdminStatisticsSubscriptionUpdateWithResponse(root, openapi.StatisticsSubscriptionInput{
				ReportEmail: true, ReportNotice: true, AlertEmail: true, AlertNotice: true,
			}, admin)
			r.NoError(err)
			r.Equal(http.StatusOK, sub.StatusCode(), string(sub.Body))
			r.Equal(address, *sub.JSON200.Address)
			r.True(sub.JSON200.Mails)

			inbox.Reset()
			watch.Check(root, now)
			searches(now, 600)
			watch.Check(root, now)
			watch.Check(root, now)
			r.Eventually(func() bool { return inbox.Count() >= 2 }, 15*time.Second, 50*time.Millisecond)

			standing, err := cl.AdminStatisticsWatchWithResponse(root, admin)
			r.NoError(err)
			r.Equal(http.StatusOK, standing.StatusCode(), string(standing.Body))
			r.NotNil(standing.JSON200.Alerts[0].TriggeredAt)
			r.Equal(openapi.StatisticsGoalStateReached, standing.JSON200.Goals[0].State)

			week, err := cl.AdminStatisticsWeekWithResponse(root, &openapi.AdminStatisticsWeekParams{}, admin)
			r.NoError(err)
			r.Equal(http.StatusOK, week.StatusCode(), string(week.Body))
			r.True(week.JSON200.Finished)
			figures := map[string]openapi.StatisticsWeekFigure{}
			for _, f := range week.JSON200.Figures {
				figures[f.Measure] = f
			}
			r.InDelta(140, figures["search"].Value, 0.001)
			r.InDelta(140, *figures["search"].Previous, 0.001)

			before := inbox.Count()
			sent, err := cl.AdminStatisticsWeekSendWithResponse(root, admin)
			r.NoError(err)
			r.Equal(http.StatusNoContent, sent.StatusCode(), string(sent.Body))
			mail := tests.WaitForNextEmail(t, inbox, before)
			r.Contains(mail.Subject, "Wochenbericht")
			r.Contains(mail.Html, "140")

			before = inbox.Count()
			y, m, d := now.In(usage_data.Location).Date()
			afterThisWeek := time.Date(y, m, d+8, 12, 0, 0, 0, usage_data.Location)
			watch.Check(root, afterThisWeek)
			watch.Check(root, afterThisWeek)
			tests.WaitForNextEmail(t, inbox, before)

			count := func(event string) int {
				n, err := db.Notification.Query().Where(notification.EventType(event), notification.OwnerAccountID(odin)).Count(root)
				r.NoError(err)
				return n
			}
			r.Eventually(func() bool { return count("statistics_report") > 0 }, 5*time.Second, 50*time.Millisecond)
			r.Equal([]int{1, 1, 1}, []int{count("statistics_alert"), count("statistics_goal"), count("statistics_report")}, "nobody is told twice")
		}))
	}))
}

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
	"github.com/Southclaws/storyden/internal/ent/accessgrant"
	"github.com/Southclaws/storyden/internal/ent/listing"
	"github.com/Southclaws/storyden/internal/ent/post"
	"github.com/Southclaws/storyden/internal/ent/schema"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
)

func TestUsageSections(t *testing.T) {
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
			odin, loki := xid.ID(adminAcc.ID), xid.ID(memberAcc.ID)

			now := time.Now()
			earlier := now.Add(-2 * time.Hour)
			from, to := usage_data.Day(earlier), usage_data.Day(now)
			firstHour, err := time.ParseInLocation(usage_data.DayFormat, from, usage_data.Location)
			r.NoError(err)

			offer := func(title string, status listing.Status, sold *time.Time) *ent.Listing {
				l, err := db.Listing.Create().SetTitle(title).SetSlug(xid.New().String()).SetDescription("").
					SetPriceCents(1000).SetCategory("books").SetStatus(status).SetNillableSoldAt(sold).
					SetViewCount(3).SetAccountID(loki).SetCreatedAt(earlier).Save(root)
				r.NoError(err)
				return l
			}
			offer("Verkauft", listing.StatusSold, &now)
			open := offer("Offen", listing.StatusActive, nil)
			r.NoError(db.ListingOffer.Create().SetListingID(open.ID).SetAccountID(odin).SetAmountCents(700).Exec(root))
			r.NoError(db.ListingFavourite.Create().SetListingID(open.ID).SetAccountID(odin).Exec(root))

			market, err := cl.AdminStatisticsMarketWithResponse(root, &openapi.AdminStatisticsMarketParams{From: &from, To: &to}, admin)
			r.NoError(err)
			r.Equal(http.StatusOK, market.StatusCode(), string(market.Body))
			r.Equal(openapi.StatisticsMarketOutcome{Created: 2, Viewed: 2, Favourited: 1, Offered: 1, Sold: 1}, market.JSON200.Outcome)
			r.EqualValues(1000, market.JSON200.SoldCents)
			r.InDelta(0.7, *market.JSON200.OfferShare, 0.001)
			r.Len(market.JSON200.Popular, 2)

			category, err := db.Category.Create().SetName("Klausuren").SetSlug("klausuren-sections").Save(root)
			r.NoError(err)
			survey, err := db.ExamSurvey.Create().SetTitle("Physikum").SetCategoryID(category.ID).SetCreatedBy(odin).
				SetSubjects([]schema.ExamSubject{{ID: "anatomie", Name: "Anatomie"}}).SetCreatedAt(earlier).Save(root)
			r.NoError(err)
			for range 5 {
				r.NoError(db.ExamProtocol.Create().SetSurveyID(survey.ID).SetSubjectID("anatomie").SetExaminer("Prof. Geheim").
					SetAnswers(map[string]schema.ExamAnswer{"grading": {Values: []string{"Gerecht"}}}).
					SetGrade(2).SetSubmittedAt(now).Exec(root))
			}

			exams, err := cl.AdminStatisticsExamsWithResponse(root, &openapi.AdminStatisticsExamsParams{From: &from, To: &to}, admin)
			r.NoError(err)
			r.Equal(http.StatusOK, exams.StatusCode(), string(exams.Body))
			r.Equal("Physikum", exams.JSON200.Surveys[0].Title)
			r.Equal(5, exams.JSON200.Submitted)
			r.InDelta(2, *exams.JSON200.AverageGrade, 0.001)
			r.Equal("Anatomie", exams.JSON200.Subjects[0].Name)
			r.Equal(5, exams.JSON200.Questions[0].Options[0].Count)
			r.NotContains(string(exams.Body), "Geheim")

			r.NoError(db.Report.Create().SetTargetID(xid.New()).SetTargetKind("post").SetStatus("resolved").
				SetReportedByID(loki).SetHandledByID(odin).SetCreatedAt(earlier).Exec(root))
			r.NoError(db.Report.Create().SetTargetID(xid.New()).SetTargetKind("profile").SetStatus("submitted").Exec(root))
			r.NoError(db.AuditLog.Create().SetType("thread_deleted").SetEnactedByID(odin).Exec(root))
			r.NoError(db.BugReport.Create().SetCategory("bug").SetDescription("x").SetAccountID(loki).Exec(root))
			r.NoError(db.Post.Create().SetTitle("Zu prüfen").SetSlug("pruefen").SetBody("").SetShort("").
				SetUpdatedAt(now).SetLastReplyAt(now).SetVisibility(post.VisibilityReview).
				SetAccountPosts(loki).SetCategoryID(category.ID).Exec(root))
			pass, err := db.AccessPass.Create().SetName("Klinik").Save(root)
			r.NoError(err)
			r.NoError(db.AccessGrant.Create().SetAccountID(loki).SetPassID(pass.ID).SetStatus(accessgrant.StatusActive).
				SetReferenceCode("SECTIONS").SetRequestedAt(earlier).SetDecidedAt(now).Exec(root))

			moderation, err := cl.AdminStatisticsModerationWithResponse(root, &openapi.AdminStatisticsModerationParams{From: &from, To: &to}, admin)
			r.NoError(err)
			r.Equal(http.StatusOK, moderation.StatusCode(), string(moderation.Body))
			waiting := map[string]int{}
			for _, q := range moderation.JSON200.Queue {
				waiting[q.Kind] = q.Count
			}
			r.Equal(map[string]int{"report": 1, "access_request": 0, "post": 1, "library_page": 0, "feedback": 1}, waiting)
			r.Equal([]int{2, 1, 1}, []int{moderation.JSON200.Reports.Total, moderation.JSON200.Reports.Resolved, moderation.JSON200.Reports.Automatic})
			r.InDelta(2, *moderation.JSON200.Passes[0].MedianHours, 0.01)
			team := *moderation.JSON200.Team
			r.Len(team, 1)
			r.Equal([]int{1, 1}, []int{team[0].Actions, team[0].Reports})

			r.NoError(repo.AddServerHour(root, usage_data.ServerHour{Hour: firstHour.UTC(), Samples: 1}))
			r.NoError(repo.AddServerHour(root, usage_data.ServerHour{
				Hour: now.UTC().Truncate(time.Hour), Samples: 4, CPUAvg: 20, CPUMax: 80, Requests: 50, Errors: 1, DBSizeBytes: 1000,
			}))
			r.NoError(repo.SetCounters(root, usage_data.Counters{
				{Day: usage_data.Day(now), Metric: "vital", Dimension: "LCP", Key: "good"}: {Count: 4, Sum: 4000},
				{Day: usage_data.Day(now), Metric: "vital", Dimension: "LCP", Key: "poor"}: {Count: 1, Sum: 6000},
			}))
			events := make([]usage_data.Event, 5)
			for i := range events {
				events[i] = usage_data.Event{At: now, Kind: usage_data.KindVital, Label: "LCP", Route: "/drive", Value: int64(1000 * (i + 1))}
			}
			r.NoError(repo.AddEvents(root, events))
			r.NoError(db.ServerError.Create().SetFingerprint("f").SetMethod("GET").SetRoute("/x").SetStatus(500).SetMessage("secret detail").Exec(root))

			technology, err := cl.AdminStatisticsTechnologyWithResponse(root, &openapi.AdminStatisticsTechnologyParams{From: &from, To: &to}, admin)
			r.NoError(err)
			r.Equal(http.StatusOK, technology.StatusCode(), string(technology.Body))
			r.InDelta(2000, technology.JSON200.Vitals[0].Average, 0.001)
			r.Equal([]openapi.StatisticsRouteSpeed{{Route: "/drive", Loads: 5, Fast: 2}}, technology.JSON200.Routes)
			r.NotEmpty(technology.JSON200.Server.Points)
			r.True(firstHour.Equal(technology.JSON200.Server.Points[0].At), "the first hour of the day counts")
			r.Equal(1, technology.JSON200.Server.ErrorCount)
			r.NotContains(string(technology.Body), "secret detail")

			for _, status := range []func() (int, error){
				func() (int, error) {
					v, err := cl.AdminStatisticsMarketWithResponse(root, &openapi.AdminStatisticsMarketParams{}, member)
					return v.StatusCode(), err
				},
				func() (int, error) {
					v, err := cl.AdminStatisticsExamsWithResponse(root, &openapi.AdminStatisticsExamsParams{}, member)
					return v.StatusCode(), err
				},
				func() (int, error) {
					v, err := cl.AdminStatisticsModerationWithResponse(root, &openapi.AdminStatisticsModerationParams{}, member)
					return v.StatusCode(), err
				},
				func() (int, error) {
					v, err := cl.AdminStatisticsTechnologyWithResponse(root, &openapi.AdminStatisticsTechnologyParams{}, member)
					return v.StatusCode(), err
				},
			} {
				code, err := status()
				r.NoError(err)
				r.Equal(http.StatusForbidden, code)
			}
		}))
	}))
}

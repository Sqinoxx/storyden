package analytics

import (
	"testing"
	"time"

	"github.com/Southclaws/opt"
	"github.com/rs/xid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Southclaws/storyden/app/resources/analytics"
	"github.com/Southclaws/storyden/app/resources/exam_protocol"
)

func sectionPeriod() (time.Time, period) {
	now := time.Date(2026, 6, 30, 12, 0, 0, 0, analytics.Location)
	return now, newPeriod(startOfDay(now).AddDate(0, 0, -29), startOfDay(now), CompareNone)
}

func TestMedian(t *testing.T) {
	assert.Nil(t, median(nil))
	assert.Equal(t, 3.0, *median([]float64{9, 1, 3}))
	assert.Equal(t, 2.0, *median([]float64{3, 1}))
}

func TestMarketReport(t *testing.T) {
	now, p := sectionPeriod()
	at := func(days int) time.Time { return now.AddDate(0, 0, -days) }
	ptr := func(v time.Time) *time.Time { return &v }

	r := marketReport([]analytics.MarketItem{
		{ID: xid.New(), Category: "books", PriceCents: 2000, Status: "sold", CreatedAt: at(10), SoldAt: ptr(at(6)), Views: 9, Favourites: 1, Offers: []int{1600}},
		{ID: xid.New(), Category: "books", PriceCents: 4000, Status: "active", CreatedAt: at(5), ExpiresAt: ptr(at(-20)), Views: 20},
		{ID: xid.New(), Category: "tools", PriceCents: 100, Status: "active", CreatedAt: at(40), ExpiresAt: ptr(at(-20))},
		{ID: xid.New(), Category: "tools", PriceCents: 100, Status: "active", CreatedAt: at(60), ExpiresAt: ptr(at(1))},
		{ID: xid.New(), Category: "tools", Free: true, Status: "active", CreatedAt: at(2), Deleted: true, Offers: []int{5}},
		{ID: xid.New(), Category: "old", PriceCents: 100, Status: "sold", CreatedAt: at(90), SoldAt: ptr(at(80))},
	}, p, now)

	assert.Equal(t, MarketOutcome{Created: 3, Viewed: 2, Favourited: 1, Offered: 2, Sold: 1}, r.Outcome)
	assert.Equal(t, []int{2, 1, 1}, []int{r.Active, r.Expired, r.Sold})
	assert.EqualValues(t, 2000, r.SoldCents)
	assert.InDelta(t, 4, *r.MedianDays, 0.1)
	assert.InDelta(t, 0.8, *r.OfferShare, 0.001, "gifts have no price to compare with")
	assert.InDelta(t, 3000, *r.MedianPriceCents, 0.001)
	assert.Equal(t, 1, r.IdleCount, "new and expired listings are not stuck")
	assert.Len(t, r.Popular, 2, "deleted listings stay unnamed")
	assert.Len(t, r.Categories, 2, "categories without anything going on are left out")
}

func TestExamAnswersStayClosedForFewProtocols(t *testing.T) {
	now, p := sectionPeriod()
	protocol := func(grade int) analytics.SubmittedProtocol {
		return analytics.SubmittedProtocol{
			SubmittedAt: now.AddDate(0, 0, -1), SurveyStartedAt: now.AddDate(0, 0, -3), Subject: "Anatomie",
			Protocol: &exam_protocol.Protocol{Content: exam_protocol.Content{
				Examiner: "Prof. Geheim",
				Grade:    opt.New(grade),
				Answers:  map[string]exam_protocol.Answer{"grading": {Values: []string{"Gerecht"}}},
			}},
		}
	}

	few := examReport([]analytics.SubmittedProtocol{protocol(1), protocol(2)}, p)
	assert.Equal(t, 2, few.Submitted)
	assert.False(t, few.Evaluated)
	assert.Empty(t, few.Grades)
	assert.Empty(t, few.Questions)
	assert.Empty(t, few.Filled)

	many := examReport([]analytics.SubmittedProtocol{protocol(1), protocol(2), protocol(2), protocol(3), protocol(2)}, p)
	require.True(t, many.Evaluated)
	assert.InDelta(t, 2, *many.AverageGrade, 0.001)
	assert.Equal(t, NamedCount{"2", 3}, many.Grades[1])
	require.Len(t, many.Questions, 1)
	assert.Equal(t, NamedCount{"Gerecht", 5}, many.Questions[0].Options[0])
	assert.InDelta(t, 2, *many.MedianDays, 0.001)
}

func TestModerationSummaries(t *testing.T) {
	now, p := sectionPeriod()
	ago := func(h int) time.Time { return now.Add(-time.Duration(h) * time.Hour) }
	ptr := func(v time.Time) *time.Time { return &v }

	reports := []analytics.Case{
		{Kind: "post", Status: "resolved", CreatedAt: ago(10), UpdatedAt: ago(4), Automatic: true},
		{Kind: "post", Status: "submitted", CreatedAt: ago(30)},
		{Kind: "profile", Status: "acknowledged", CreatedAt: ago(24 * 90)},
	}
	s := summariseReports(reports, p)
	assert.Equal(t, []int{2, 1, 1}, []int{s.Total, s.Resolved, s.Automatic})
	assert.InDelta(t, 6, *s.MedianHours, 0.001)

	queue := waitingCases(queueReports, reports, func(c analytics.Case) bool { return c.Status != statusResolved })
	assert.Equal(t, 2, queue.Count)
	assert.Equal(t, ago(24*90), *queue.OldestAt)

	pass := analytics.Pass{ID: xid.New(), Name: "Klinik"}
	rows := summarisePasses([]analytics.Pass{pass}, []analytics.PassGrant{
		{PassID: pass.ID, Status: "active", RequestedAt: ptr(ago(9)), DecidedAt: ptr(ago(6))},
		{PassID: pass.ID, Status: "active", ExpiresAt: ptr(ago(1))},
		{PassID: pass.ID, Status: "rejected", RequestedAt: ptr(ago(6)), DecidedAt: ptr(ago(1))},
		{PassID: pass.ID, Status: "requested", RequestedAt: ptr(ago(2))},
	}, p, now)
	assert.Equal(t, []int{1, 1, 3, 1, 1}, []int{rows[0].Active, rows[0].Waiting, rows[0].Requested, rows[0].Approved, rows[0].Rejected})
	assert.InDelta(t, 4, *rows[0].MedianHours, 0.001)
}

func TestServerLoadFoldsHoursIntoDays(t *testing.T) {
	start := time.Date(2026, 6, 1, 0, 0, 0, 0, analytics.Location)
	hours := make([]analytics.ServerHour, 48)
	for i := range hours {
		hours[i] = analytics.ServerHour{
			Hour: start.Add(time.Duration(i) * time.Hour), Samples: 1, CPUAvg: float64(i), CPUMax: float64(i),
			Requests: 10, DBSizeBytes: int64(100 + i),
		}
	}

	byDay := loadOf(hours, 30)
	assert.Equal(t, StepDay, byDay.Step)
	require.Len(t, byDay.Points, 2)
	assert.True(t, byDay.Points[1].Hour.Equal(start.AddDate(0, 0, 1)))
	assert.EqualValues(t, 240, byDay.Points[0].Requests)
	assert.EqualValues(t, 23, byDay.Points[0].CPUMax)
	assert.EqualValues(t, 480, byDay.Total.Requests)
	assert.EqualValues(t, 47, *byDay.DBGrowthBytes)

	assert.Len(t, loadOf(hours, 2).Points, 48)
	assert.Nil(t, loadOf(nil, 2).Total)
}

func TestVitalsAndSlowRoutes(t *testing.T) {
	v, ok := vitalOf("CLS", map[string]analytics.CounterValue{"good": {Count: 3, Sum: 60}, "poor": {Count: 1, Sum: 340}})
	assert.True(t, ok)
	assert.InDelta(t, 0.1, v.Average, 0.0001)
	_, ok = vitalOf("LCP", nil)
	assert.False(t, ok)

	routes := routeSpeeds(map[string]int{"/": 50, "/drive": 20, "/m": 2}, map[string]int{"/": 48, "/drive": 5})
	assert.Equal(t, []RouteSpeed{{"/drive", 20, 5}, {"/", 50, 48}}, routes)
}

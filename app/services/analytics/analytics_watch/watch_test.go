package analytics_watch

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	usage "github.com/Southclaws/storyden/app/resources/analytics"
	"github.com/Southclaws/storyden/app/services/analytics"
)

func measure(t *testing.T, id string) analytics.Measure {
	m, ok := analytics.FindMeasure(id)
	require.True(t, ok, id)
	return m
}

func at(year int, month time.Month, day, hour int) time.Time {
	return time.Date(year, month, day, hour, 0, 0, 0, usage.Location)
}

func ptr(v float64) *float64 { return &v }

func TestGoalPeriod(t *testing.T) {
	for _, c := range []struct {
		period   string
		now      time.Time
		from, to string
	}{
		{PeriodWeek, at(2026, 3, 29, 23), "2026-03-23", "2026-03-30"},
		{PeriodWeek, at(2026, 3, 30, 0), "2026-03-30", "2026-04-06"},
		{PeriodMonth, at(2026, 12, 31, 12), "2026-12-01", "2027-01-01"},
		{PeriodSemester, at(2026, 3, 31, 12), "2025-10-01", "2026-04-01"},
		{PeriodSemester, at(2026, 4, 1, 12), "2026-04-01", "2026-10-01"},
		{PeriodSemester, at(2026, 11, 1, 12), "2026-10-01", "2027-04-01"},
		{PeriodYear, at(2026, 5, 1, 12), "2026-01-01", "2027-01-01"},
	} {
		from, to, ok := goalPeriod(c.period, c.now)
		assert.True(t, ok)
		assert.Equal(t, []string{c.from, c.to}, []string{usage.Day(from), usage.Day(to)}, "%s %s", c.period, c.now)
	}

	_, _, ok := goalPeriod("decade", at(2026, 1, 1, 0))
	assert.False(t, ok)
}

func TestGoalState(t *testing.T) {
	for _, c := range []struct {
		name, measure   string
		value, forecast *float64
		want            GoalState
	}{
		{"nothing known", "posts", nil, nil, GoalOpen},
		{"too early to tell", "posts", ptr(1), nil, GoalOpen},
		{"done", "posts", ptr(100), ptr(150), GoalReached},
		{"fast enough", "posts", ptr(60), ptr(120), GoalOnTrack},
		{"too slow", "posts", ptr(60), ptr(80), GoalBehind},
		{"an average can still fall", "active", ptr(120), nil, GoalOnTrack},
		{"an average below", "active", ptr(80), nil, GoalBehind},
		{"distinct members only grow", "active_members", ptr(100), nil, GoalReached},
		{"distinct members may still come", "active_members", ptr(80), nil, GoalOpen},
		{"limit kept", "not_found", ptr(10), ptr(50), GoalOnTrack},
		{"limit in danger", "not_found", ptr(60), ptr(150), GoalBehind},
		{"limit exceeded", "not_found", ptr(101), ptr(150), GoalMissed},
		{"a share above its limit can recover", "search_miss", ptr(101), nil, GoalBehind},
	} {
		assert.Equal(t, c.want, goalState(measure(t, c.measure), 100, c.value, c.forecast), c.name)
	}
}

func TestAlertHolds(t *testing.T) {
	for _, c := range []struct {
		name, measure, condition string
		threshold                float64
		value                    float64
		base                     *float64
		want                     bool
	}{
		{"above", "visit", ConditionAbove, 10, 11, nil, true},
		{"not above", "visit", ConditionAbove, 10, 10, nil, false},
		{"below", "visit", ConditionBelow, 10, 9, nil, true},
		{"halved", "visit", ConditionDrop, 0.5, 50, ptr(100), true},
		{"dropped less", "visit", ConditionDrop, 0.5, 51, ptr(100), false},
		{"doubled", "visit", ConditionRise, 1, 200, ptr(100), true},
		{"too few to compare", "visit", ConditionRise, 1, 9, ptr(3), false},
		{"a share may be small", "search_miss", ConditionRise, 1, 0.4, ptr(0.2), true},
		{"nothing to compare", "visit", ConditionDrop, 0.5, 0, nil, false},
	} {
		a := usage.Alert{Condition: c.condition, Threshold: c.threshold}
		assert.Equal(t, c.want, finding{value: &c.value, base: c.base}.holds(measure(t, c.measure), a), c.name)
	}
}

func TestAlertWindow(t *testing.T) {
	now := at(2026, 6, 10, 9)
	for _, c := range []struct {
		name, measure, condition, window string
		from, to                         string
	}{
		{"too many are proven during the day", "report", ConditionAbove, WindowDay, "2026-06-10", "2026-06-10"},
		{"too few only once the day is over", "visit", ConditionBelow, WindowDay, "2026-06-09", "2026-06-09"},
		{"an average needs whole days", "search_miss", ConditionAbove, WindowDay, "2026-06-09", "2026-06-09"},
		{"the server is watched right now", "server_disk", ConditionAbove, WindowDay, "2026-06-10", "2026-06-10"},
		{"seven days", "visit", ConditionDrop, WindowWeek, "2026-06-03", "2026-06-09"},
	} {
		from, to := alertWindow(measure(t, c.measure), usage.Alert{Condition: c.condition, Window: c.window}, now)
		assert.Equal(t, []string{c.from, c.to}, []string{usage.Day(from), usage.Day(to)}, c.name)
	}
}

func TestValidateAlert(t *testing.T) {
	valid := usage.Alert{Measure: "visit", Condition: ConditionDrop, Threshold: 0.3, Window: WindowWeek}
	assert.NoError(t, validateAlert(valid))

	for name, change := range map[string]func(*usage.Alert){
		"unknown measure":           func(a *usage.Alert) { a.Measure = "luck" },
		"unknown window":            func(a *usage.Alert) { a.Window = "hour" },
		"unknown condition":         func(a *usage.Alert) { a.Condition = "odd" },
		"drop by more than all":     func(a *usage.Alert) { a.Threshold = 1.5 },
		"negative":                  func(a *usage.Alert) { a.Condition, a.Threshold = ConditionBelow, -1 },
		"server without comparison": func(a *usage.Alert) { a.Measure = "server_cpu" },
	} {
		a := valid
		change(&a)
		assert.Error(t, validateAlert(a), name)
	}
}

func TestDescribeAlert(t *testing.T) {
	assert.Equal(t,
		"Besuche in sieben Tagen: mindestens 30 % weniger als eine Woche davor. Gemessen: 1.200 statt 2.000.",
		describeAlert(usage.Alert{
			Measure: "visit", Condition: ConditionDrop, Threshold: 0.3, Window: WindowWeek,
			Value: ptr(1200), Base: ptr(2000),
		}))
	assert.Equal(t,
		"Belegter Speicherplatz an einem Tag: mehr als 90 %. Gemessen: 93 %.",
		describeAlert(usage.Alert{Measure: "server_disk", Condition: ConditionAbove, Threshold: 0.9, Window: WindowDay, Value: ptr(0.93)}))
}

func TestWeekFigureMarksRecords(t *testing.T) {
	series := func(values ...float64) analytics.Reading {
		r := analytics.Reading{Measure: measure(t, "visit"), Since: "2026-01-01"}
		for i, v := range values {
			r.Points = append(r.Points, analytics.MeasurePoint{Date: usage.Day(at(2026, 1, 5+7*i, 0)), Value: &v})
		}
		return r
	}

	f, ok := weekFigure(series(1, 2, 3, 4, 5), true)
	assert.True(t, ok)
	assert.True(t, f.Best)
	assert.Equal(t, 4.0, *f.Previous)

	f, _ = weekFigure(series(1, 2, 3, 4, 5), false)
	assert.False(t, f.Best, "the week is not over")
	f, _ = weekFigure(series(4, 5), true)
	assert.False(t, f.Best, "too little history")
	f, _ = weekFigure(series(1, 5, 3, 4, 5), true)
	assert.False(t, f.Best, "only as good as before")
}

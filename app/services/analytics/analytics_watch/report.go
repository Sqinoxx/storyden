package analytics_watch

import (
	"context"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"

	usage "github.com/Southclaws/storyden/app/resources/analytics"
	"github.com/Southclaws/storyden/app/services/analytics"
)

const (
	reportWeeks = 8
	// A record needs some history to stand out from.
	recordWeeks = 4
	reportTop   = 5
	// The night leaves time for the last figures of Sunday to come in.
	reportHour = 7
)

var reportMeasures = []string{
	"active_members", "visit", "page_view", "signup",
	"posts", "reactions", "search", "file_download",
	"listing", "listing_sold", "exam_protocol", "report",
}

type WeekFigure struct {
	Measure  analytics.Measure
	Value    *float64
	Previous *float64
	Points   []analytics.MeasurePoint
	// Best is whether no week before in the series was as good.
	Best bool
}

type WeekReport struct {
	From     string
	To       string
	Finished bool
	Figures  []WeekFigure
	Read     []analytics.ReportBreakdownItem
	Unfound  []analytics.SearchTerm
	Goals    []GoalStatus
	Alerts   []usage.Alert
}

// lastWeek is the Monday of the last week that is over.
func lastWeek(now time.Time) time.Time {
	return monday(startOfDay(now)).AddDate(0, 0, -7)
}

// Week sums up one week, by default the last whole one. Everything allows
// naming content that is not public.
func (s *Service) Week(ctx context.Context, day string, everything bool, now time.Time) (*WeekReport, error) {
	start := lastWeek(now)
	if day != "" {
		at, err := time.ParseInLocation(usage.DayFormat, day, usage.Location)
		if err != nil {
			return nil, fault.Wrap(invalid("invalid week", "Days are written as YYYY-MM-DD."), fctx.With(ctx))
		}
		start = monday(at)
	}
	if start.After(now) {
		return nil, fault.Wrap(invalid("invalid week", "This week has not started yet."), fctx.With(ctx))
	}
	end := start.AddDate(0, 0, 7)

	out := &WeekReport{
		From:     usage.Day(start),
		To:       usage.Day(end.AddDate(0, 0, -1)),
		Finished: !end.After(now),
		Figures:  []WeekFigure{},
		Alerts:   []usage.Alert{},
		Goals:    []GoalStatus{},
	}

	wanted := []analytics.Measure{}
	for _, id := range reportMeasures {
		if m, ok := analytics.FindMeasure(id); ok {
			wanted = append(wanted, m)
		}
	}
	readings, err := s.figures.Read(ctx, wanted, usage.Day(start.AddDate(0, 0, -7*(reportWeeks-1))), out.To, analytics.StepWeek, now)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	for _, r := range readings {
		if f, ok := weekFigure(r, out.Finished); ok {
			out.Figures = append(out.Figures, f)
		}
	}

	query := analytics.ReportQuery{From: out.From, To: out.To, Breakdowns: []string{"page_view:thread"}, Everything: everything}
	report, err := s.figures.Report(ctx, query, now)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	for _, item := range report.Breakdowns[0].Items {
		if item.Label != "" && len(out.Read) < reportTop {
			out.Read = append(out.Read, item)
		}
	}

	searches, err := s.figures.Searches(ctx, query, now)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	out.Unfound = searches.Unanswered[:min(len(searches.Unanswered), reportTop)]

	if out.Goals, err = s.weekGoals(ctx, start, end, now); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	alerts, err := s.repo.Alerts(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	for _, a := range alerts {
		if at := a.LastTriggeredAt; at != nil && !at.Before(start) && at.Before(end) {
			out.Alerts = append(out.Alerts, a)
		}
	}

	return out, nil
}

// weekGoals looks at the goals from the end of the week, so a weekly goal is
// judged by the week the report is about.
func (s *Service) weekGoals(ctx context.Context, start, end, now time.Time) ([]GoalStatus, error) {
	if start.Before(lastWeek(now)) {
		return []GoalStatus{}, nil
	}
	at := now
	if !end.After(now) {
		at = end.Add(-time.Second)
	}
	return s.Goals(ctx, at)
}

func weekFigure(r analytics.Reading, finished bool) (WeekFigure, bool) {
	known := []analytics.MeasurePoint{}
	for _, p := range r.Points {
		if p.Value != nil {
			known = append(known, p)
		}
	}
	if len(known) == 0 || len(r.Points) < 2 {
		return WeekFigure{}, false
	}

	last := len(r.Points) - 1
	f := WeekFigure{Measure: r.Measure, Value: r.Points[last].Value, Points: r.Points}
	if f.Value == nil {
		return WeekFigure{}, false
	}
	if before := r.Points[last-1]; r.Since != "" && before.Date >= r.Since {
		f.Previous = before.Value
	}

	f.Best = finished && !r.Measure.Lower && len(known) > recordWeeks
	for _, p := range known[:len(known)-1] {
		f.Best = f.Best && *f.Value > *p.Value
	}
	return f, true
}

// sendReports delivers last week's report once to everyone who wants it. A
// server that was off on Monday catches up later in the week.
func (s *Service) sendReports(ctx context.Context, now time.Time) error {
	start := lastWeek(now)
	due := start.AddDate(0, 0, 7)
	due = time.Date(due.Year(), due.Month(), due.Day(), reportHour, 0, 0, 0, usage.Location)
	if now.Before(due) || !s.figures.Collects(ctx) {
		return nil
	}

	week := usage.Day(start)
	recipients, err := s.recipients(ctx, func(sub usage.Subscription) bool {
		return (sub.ReportEmail || sub.ReportNotice) && sub.ReportWeek < week
	})
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	reports := map[bool]*WeekReport{}
	for _, r := range recipients {
		if reports[r.everything] == nil {
			if reports[r.everything], err = s.Week(ctx, week, r.everything, now); err != nil {
				return fault.Wrap(err, fctx.With(ctx))
			}
		}
		first, err := s.repo.ClaimReport(ctx, r.sub.AccountID, week)
		if err != nil {
			return fault.Wrap(err, fctx.With(ctx))
		}
		if first {
			s.deliverReport(ctx, r, reports[r.everything])
		}
	}
	return nil
}

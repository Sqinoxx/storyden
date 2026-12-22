package analytics

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/ftag"

	"github.com/Southclaws/storyden/app/resources/analytics"
)

const (
	findLimit    = 5
	minFindRunes = 2
	subjectList  = 20
)

type SubjectReport struct {
	*analytics.Subject
	Semester string
	Report   PeriodReport
}

var subjectMetrics = map[string][]string{
	analytics.SubjectThread:   {"page_view", "page_reader", "page_time", metricReply, "like"},
	analytics.SubjectCategory: {"page_view", "page_reader", "page_time", metricThread, metricReply},
	analytics.SubjectNode:     {"page_view", "page_reader", "page_time"},
	analytics.SubjectFile:     {"file_preview", "file_download"},
	analytics.SubjectMember:   {metricActive, "page_view", "visit", metricThread, metricReply, "like"},
}

// Subject reports on a single piece of content or a single member.
func (s *Service) Subject(ctx context.Context, kind, key string, q ReportQuery, now time.Time) (*SubjectReport, error) {
	if kind == analytics.SubjectMember && !q.Everything {
		return nil, fault.New("member statistics are limited to administrators", fctx.With(ctx), ftag.With(ftag.PermissionDenied))
	}

	subject, err := s.repo.Subject(ctx, kind, key, q.Everything)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	first, err := s.firstDays(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	start := analytics.Day(subject.CreatedAt)
	if q.From == "" && first[originHistory] > start {
		start = first[originHistory]
	}
	p, err := q.period(now, start)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	values, err := s.subjectValues(ctx, subject, p)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := &SubjectReport{Subject: subject, Report: PeriodReport{
		From:       p.days[0],
		To:         p.days[len(p.days)-1],
		Step:       pickStep(q.Step, len(p.days), segment{dimension: "subject"}),
		Segment:    "all",
		Metrics:    []ReportMetric{},
		Breakdowns: []ReportBreakdown{},
		Heatmap:    []ReportHour{},
	}}
	if len(p.previous) > 0 {
		out.Report.PreviousFrom, out.Report.PreviousTo = p.previous[0], p.previous[len(p.previous)-1]
	}

	// Today has only just begun, a whole day before it is no fair comparison.
	unfair := len(p.days) == 1 && p.days[0] == analytics.Day(now)
	for _, m := range subjectMetrics[kind] {
		out.Report.Metrics = append(out.Report.Metrics,
			subjectMetric(m, values[m], p, out.Report.Step, subjectSince(m, kind, first), unfair))
	}

	if err := s.subjectTotals(ctx, subject, analytics.Day(now)); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	if err := s.subjectLists(ctx, subject, out.Report.From, out.Report.To); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if kind == analytics.SubjectMember {
		person := newPeople([]analytics.Person{{ID: subject.ID, Metadata: subject.Metadata}})[subject.ID]
		out.Semester = semesterKey(person.semesterAt(now))
	}

	return out, nil
}

func subjectSince(metric, kind string, first map[origin]string) string {
	if kind == analytics.SubjectMember && catalogue[metric].origin != originHistory {
		return first[originActivity]
	}
	return first[catalogue[metric].origin]
}

func subjectMetric(metric string, values map[string]analytics.CounterValue, p period, step Step, since string, unfair bool) ReportMetric {
	aggregate := aggregateSum
	fold := func(days []string) *Value { return combine(aggregate, days, values, since) }

	row := ReportMetric{
		Metric:    metric,
		Aggregate: string(aggregate),
		Segmented: true,
		Since:     since,
		Current:   fold(p.days),
		Points:    series(p, step, fold, since),
	}
	if isComparable(p.previous, since) && !unfair {
		row.Previous = fold(p.previous)
	}
	return row
}

func (s *Service) subjectValues(ctx context.Context, subject *analytics.Subject, p period) (map[string]map[string]analytics.CounterValue, error) {
	out := map[string]map[string]analytics.CounterValue{}
	add := func(metric, day string, count, sum int64) {
		if out[metric] == nil {
			out[metric] = map[string]analytics.CounterValue{}
		}
		v := out[metric][day]
		out[metric][day] = analytics.CounterValue{Count: v.Count + count, Sum: v.Sum + sum}
	}

	for _, days := range [][]string{p.days, p.previous} {
		if len(days) == 0 {
			continue
		}
		from, to := days[0], days[len(days)-1]

		rows := []analytics.CounterRow{}
		counters := func(metrics []string, keys ...string) error {
			part, err := s.repo.CountersOfKeys(ctx, metrics, subject.Kind, keys, from, to)
			rows = append(rows, part...)
			return err
		}

		var err error
		switch subject.Kind {
		case analytics.SubjectFile:
			err = counters([]string{"file_preview", "file_download"}, subject.Keys...)
		case analytics.SubjectMember:
			var activity []analytics.ActivityRow
			activity, err = s.repo.ActivityOf(ctx, subject.ID, from, to)
			for _, a := range activity {
				add(metricActive, a.Day, 1, int64(a.ActiveSeconds))
				add("page_view", a.Day, int64(a.PageViews), 0)
				add("visit", a.Day, int64(a.Visits), 0)
			}
		default:
			err = counters([]string{"page_view", "page_reader", "page_time"}, subject.Keys...)
			if err == nil && subject.Kind == analytics.SubjectCategory {
				err = counters([]string{metricThread, metricReply}, subject.ID.String())
			}
		}
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		for _, row := range rows {
			add(row.Metric, row.Day, row.Count, row.Sum)
		}

		start, _ := parseDay(from)
		end, _ := parseDay(to)
		moments, err := s.repo.Moments(ctx, subject, start, end.AddDate(0, 0, 1))
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		for metric, times := range moments {
			for _, at := range times {
				add(metric, analytics.Day(at), 1, 0)
			}
		}
	}

	return out, nil
}

// subjectTotals adds how often content was opened since the counting began.
func (s *Service) subjectTotals(ctx context.Context, subject *analytics.Subject, today string) error {
	metrics := []string{"page_view", "page_reader"}
	switch subject.Kind {
	case analytics.SubjectMember:
		return nil
	case analytics.SubjectFile:
		metrics = []string{"file_preview", "file_download"}
	}

	rows, err := s.repo.CountersOfKeys(ctx, metrics, subject.Kind, subject.Keys, "", today)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	for _, m := range metrics {
		subject.Facts[m] = 0
	}
	for _, row := range rows {
		subject.Facts[row.Metric] += row.Count
	}
	return nil
}

// subjectLists fills in how much the linked content was used and puts the most
// used first.
func (s *Service) subjectLists(ctx context.Context, subject *analytics.Subject, from, to string) error {
	if threads := subject.Lists["threads"]; len(threads) > 0 {
		views, err := s.repo.SumByKey(ctx, "page_view", "thread", from, to)
		if err != nil {
			return fault.Wrap(err, fctx.With(ctx))
		}
		used := threads[:0]
		for _, t := range threads {
			if t.Count = views[t.Key].Count; t.Count > 0 {
				used = append(used, t)
			}
		}
		subject.Lists["threads"] = used
	}

	if files := subject.Lists["files"]; len(files) > 0 {
		for _, metric := range []string{"file_preview", "file_download"} {
			opened, err := s.repo.SumByKey(ctx, metric, "asset", from, to)
			if err != nil {
				return fault.Wrap(err, fctx.With(ctx))
			}
			for i := range files {
				files[i].Count += opened[files[i].Key].Count
			}
		}
	}

	for name, list := range subject.Lists {
		sort.SliceStable(list, func(i, j int) bool { return list[i].Count > list[j].Count })
		subject.Lists[name] = list[:min(len(list), subjectList)]
	}
	return nil
}

func (s *Service) FindSubjects(ctx context.Context, q string, everything bool) ([]analytics.Link, error) {
	q = strings.TrimSpace(q)
	if len([]rune(q)) < minFindRunes {
		return []analytics.Link{}, nil
	}
	found, err := s.repo.FindSubjects(ctx, q, findLimit, everything)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return found, nil
}

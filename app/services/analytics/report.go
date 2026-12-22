package analytics

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/fmsg"
	"github.com/Southclaws/fault/ftag"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/analytics"
	"github.com/Southclaws/storyden/app/services/account/semester"
)

type Compare string

const (
	CompareNone     Compare = "none"
	ComparePrevious Compare = "previous"
	CompareYear     Compare = "year"
	CompareSemester Compare = "semester"
)

type Step string

const (
	StepHour  Step = "hour"
	StepDay   Step = "day"
	StepWeek  Step = "week"
	StepMonth Step = "month"
)

const (
	maxDaySteps       = 62
	maxChosenDaySteps = 400
	maxWeekSteps      = 400
	maxReportDays     = 366 * 30
	breakdownLimit    = 50
)

type ReportQuery struct {
	From       string
	To         string
	Compare    Compare
	Step       Step
	Segment    string
	Metrics    []string
	Breakdowns []string
	Heatmap    string

	// Everything allows naming content that is not public.
	Everything bool
}

type Value struct {
	Count float64
	Sum   float64
}

type PeriodReport struct {
	From              string
	To                string
	PreviousFrom      string
	PreviousTo        string
	PreviousUntilHour *int
	Step              Step
	Segment           string
	Metrics           []ReportMetric
	Breakdowns        []ReportBreakdown
	Heatmap           []ReportHour
}

type ReportMetric struct {
	Metric    string
	Aggregate string
	Segmented bool
	Since     string
	Current   *Value
	Previous  *Value
	Points    []ReportPoint
}

type ReportPoint struct {
	Date     string
	Hour     *int
	Current  *Value
	Previous *Value
}

type ReportBreakdown struct {
	Metric    string
	Dimension string
	Total     float64
	Items     []ReportBreakdownItem
}

type ReportBreakdownItem struct {
	Key           string
	Label         string
	Path          string
	Count         float64
	Sum           float64
	PreviousCount *float64
}

type ReportHour struct {
	Weekday int
	Hour    int
	Count   int64
}

func invalid(what, desc string) error {
	return fault.New(what, ftag.With(ftag.InvalidArgument), fmsg.WithDesc(what, desc))
}

type segment struct {
	dimension string
	key       string
}

func parseSegment(raw string) (segment, error) {
	switch raw {
	case "", "all":
		return segment{}, nil
	case audienceGuest, audienceMember, audienceTeam:
		return segment{"audience", raw}, nil
	}

	if key, ok := strings.CutPrefix(raw, "semester:"); ok {
		n, err := strconv.Atoi(key)
		if key == "unknown" || key == "finished" || (err == nil && n >= semester.Min && n < 100) {
			return segment{"semester", key}, nil
		}
	}

	return segment{}, invalid("unknown segment", "This group does not exist.")
}

func (s segment) all() bool { return s.dimension == "" }

func (s segment) includes(p person, day time.Time) bool {
	switch s.dimension {
	case "audience":
		return p.audience() == s.key
	case "semester":
		return semesterKey(p.semesterAt(day)) == s.key
	default:
		return true
	}
}

// period is a run of days and the equally long one it is compared with. The
// days of both line up by their position.
type period struct {
	days     []string
	previous []string
}

func listDays(from time.Time, count int) []string {
	out := make([]string, count)
	for i := range out {
		out[i] = analytics.Day(from.AddDate(0, 0, i))
	}
	return out
}

func newPeriod(from, to time.Time, compare Compare) period {
	count := 0
	for at := from; !at.After(to); at = at.AddDate(0, 0, 1) {
		count++
	}

	p := period{days: listDays(from, count)}
	switch compare {
	case ComparePrevious:
		p.previous = listDays(from.AddDate(0, 0, -count), count)
	case CompareYear:
		p.previous = listDays(from.AddDate(-1, 0, 0), count)
	case CompareSemester:
		p.previous = listDays(from.AddDate(0, -6, 0), count)
	}
	return p
}

func pickStep(wanted Step, days int, seg segment) Step {
	switch {
	case wanted == StepHour && days == 1 && seg.all(),
		wanted == StepDay && days <= maxChosenDaySteps,
		wanted == StepWeek, wanted == StepMonth:
		return wanted
	case days == 1 && seg.all():
		return StepHour
	case days <= maxDaySteps:
		return StepDay
	case days <= maxWeekSteps:
		return StepWeek
	default:
		return StepMonth
	}
}

func bucketOf(day string, step Step) string {
	at, err := parseDay(day)
	if err != nil {
		return day
	}
	switch step {
	case StepWeek:
		return analytics.Day(at.AddDate(0, 0, -(isoWeekday(at) - 1)))
	case StepMonth:
		return day[:len("2006-01")] + "-01"
	default:
		return day
	}
}

func isoWeekday(t time.Time) int {
	return (int(t.Weekday())+6)%7 + 1
}

// combine folds days into one figure. It is nil when nothing was known yet.
func combine(kind aggregate, days []string, values map[string]analytics.CounterValue, since string) *Value {
	out := Value{}
	known := 0

	for _, day := range days {
		if since == "" || day < since {
			continue
		}
		known++

		v, ok := values[day]
		count, sum := float64(v.Count), float64(v.Sum)
		switch kind {
		case aggregateMax:
			out.Count = max(out.Count, count)
			out.Sum = max(out.Sum, sum)
		case aggregateLast:
			if ok {
				out = Value{count, sum}
			}
		default:
			out.Count += count
			out.Sum += sum
		}
	}

	if known == 0 {
		return nil
	}
	if kind == aggregateAverage {
		out.Count /= float64(known)
		out.Sum /= float64(known)
	}
	return &out
}

func distinct(days []string, present map[string][]xid.ID, since string) *Value {
	seen := map[xid.ID]struct{}{}
	known := false
	for _, day := range days {
		if since == "" || day < since {
			continue
		}
		known = true
		for _, id := range present[day] {
			seen[id] = struct{}{}
		}
	}
	if !known {
		return nil
	}
	return &Value{Count: float64(len(seen))}
}

// isComparable is whether the whole earlier period was already being counted. A
// partly known one would make every change look like growth.
func isComparable(previous []string, since string) bool {
	return len(previous) > 0 && since != "" && previous[0] >= since
}

func series(p period, step Step, fold func(days []string) *Value, since string) []ReportPoint {
	points := []ReportPoint{}
	for start := 0; start < len(p.days); {
		bucket := bucketOf(p.days[start], step)
		end := start
		for end < len(p.days) && bucketOf(p.days[end], step) == bucket {
			end++
		}

		point := ReportPoint{Date: p.days[start], Current: fold(p.days[start:end])}
		if isComparable(p.previous, since) {
			point.Previous = fold(p.previous[start:end])
		}
		points = append(points, point)
		start = end
	}
	return points
}

func (s *Service) firstDays(ctx context.Context) (map[origin]string, error) {
	byMetric, err := s.repo.FirstDays(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := map[origin]string{}
	earliest := func(o origin, day string) {
		if day != "" && (out[o] == "" || day < out[o]) {
			out[o] = day
		}
	}
	for metric, day := range byMetric {
		if spec, ok := catalogue[metric]; ok {
			earliest(spec.origin, day)
		}
	}

	day, err := s.repo.FirstActivityDay(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	earliest(originActivity, day)

	return out, nil
}

func (q ReportQuery) period(now time.Time, start string) (period, error) {
	today := startOfDay(now)

	to := today
	if q.To != "" {
		at, err := parseDay(q.To)
		if err != nil {
			return period{}, invalid("invalid last day", "Days are written as YYYY-MM-DD.")
		}
		if at.Before(today) {
			to = at
		}
	}

	compare := q.Compare
	from := to
	if q.From != "" {
		at, err := parseDay(q.From)
		if err != nil {
			return period{}, invalid("invalid first day", "Days are written as YYYY-MM-DD.")
		}
		from = at
	} else {
		compare = CompareNone
		if at, err := parseDay(start); err == nil && at.Before(to) {
			from = at
		}
	}

	if from.After(to) {
		return period{}, invalid("invalid period", "The first day has to be before the last day and not in the future.")
	}
	if to.Sub(from) > maxReportDays*24*time.Hour {
		return period{}, invalid("period too long", "This period is too long.")
	}

	return newPeriod(from, to, compare), nil
}

// Report reads the collected figures for one period.
func (s *Service) Report(ctx context.Context, q ReportQuery, now time.Time) (*PeriodReport, error) {
	seg, err := parseSegment(q.Segment)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	breakdowns := make([][2]string, len(q.Breakdowns))
	for i, raw := range q.Breakdowns {
		metric, dimension, ok := strings.Cut(raw, ":")
		if spec, known := catalogue[metric]; !ok || dimension == "" || !known || spec.aggregate == aggregateDistinct || spec.aggregate == aggregateMax {
			return nil, fault.Wrap(invalid("unknown breakdown", "This breakdown does not exist."), fctx.With(ctx))
		}
		breakdowns[i] = [2]string{metric, dimension}
	}
	for _, m := range q.Metrics {
		if _, ok := catalogue[m]; !ok {
			return nil, fault.Wrap(invalid("unknown metric", "This metric does not exist."), fctx.With(ctx))
		}
	}
	if spec, ok := catalogue[q.Heatmap]; q.Heatmap != "" && (!ok || !spec.hourly) {
		return nil, fault.Wrap(invalid("unknown metric", "This metric has no hours."), fctx.With(ctx))
	}

	first, err := s.firstDays(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	p, err := q.period(now, first[originHistory])
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := &PeriodReport{
		From:       p.days[0],
		To:         p.days[len(p.days)-1],
		Step:       pickStep(q.Step, len(p.days), seg),
		Segment:    q.Segment,
		Breakdowns: []ReportBreakdown{},
		Heatmap:    []ReportHour{},
	}
	if out.Segment == "" {
		out.Segment = "all"
	}
	if len(p.previous) > 0 {
		out.PreviousFrom, out.PreviousTo = p.previous[0], p.previous[len(p.previous)-1]
	}
	if out.Step == StepHour && out.From == analytics.Day(now) && len(p.previous) > 0 {
		hour := now.In(analytics.Location).Hour()
		out.PreviousUntilHour = &hour
	}

	if out.Metrics, err = s.reportMetrics(ctx, q.Metrics, seg, p, out, first, now); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	for _, b := range breakdowns {
		breakdown, err := s.reportBreakdown(ctx, b[0], b[1], p, first, q.Everything)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		out.Breakdowns = append(out.Breakdowns, *breakdown)
	}

	if q.Heatmap != "" {
		if out.Heatmap, err = s.reportHeatmap(ctx, q.Heatmap, p); err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
	}

	return out, nil
}

func (s *Service) reportMetrics(ctx context.Context, metrics []string, seg segment, p period, r *PeriodReport, first map[origin]string, now time.Time) ([]ReportMetric, error) {
	plain, split := []string{}, []string{}
	for _, m := range metrics {
		spec := catalogue[m]
		switch {
		case spec.aggregate == aggregateDistinct:
		case seg.all() || !spec.segmented:
			plain = append(plain, m)
		default:
			split = append(split, m)
		}
	}

	values := map[string]map[string]analytics.CounterValue{}
	hours := map[string]map[string]analytics.CounterValue{}
	collect := func(rows []analytics.CounterRow) {
		for _, row := range rows {
			if values[row.Metric] == nil {
				values[row.Metric] = map[string]analytics.CounterValue{}
			}
			values[row.Metric][row.Day] = analytics.CounterValue{Count: row.Count, Sum: row.Sum}
		}
	}

	for _, days := range [][]string{p.days, p.previous} {
		if len(days) == 0 {
			continue
		}
		from, to := days[0], days[len(days)-1]

		if len(plain) > 0 {
			rows, err := s.repo.CountersOf(ctx, plain, "", "", from, to)
			if err != nil {
				return nil, fault.Wrap(err, fctx.With(ctx))
			}
			collect(rows)

			if r.Step == StepHour {
				rows, err := s.repo.CountersByKey(ctx, plain, "hour", from, to)
				if err != nil {
					return nil, fault.Wrap(err, fctx.With(ctx))
				}
				for _, row := range rows {
					if hours[row.Metric] == nil {
						hours[row.Metric] = map[string]analytics.CounterValue{}
					}
					hours[row.Metric][row.Day+" "+row.Key] = analytics.CounterValue{Count: row.Count, Sum: row.Sum}
				}
			}
		}
		if len(split) > 0 {
			rows, err := s.repo.CountersOf(ctx, split, seg.dimension, seg.key, from, to)
			if err != nil {
				return nil, fault.Wrap(err, fctx.With(ctx))
			}
			collect(rows)
		}
	}

	out := make([]ReportMetric, len(metrics))
	for i, m := range metrics {
		spec := catalogue[m]
		since := first[spec.origin]

		fold := func(days []string) *Value { return combine(spec.aggregate, days, values[m], since) }
		if spec.aggregate == aggregateDistinct {
			present, err := s.presentMembers(ctx, seg, p)
			if err != nil {
				return nil, fault.Wrap(err, fctx.With(ctx))
			}
			fold = func(days []string) *Value { return distinct(days, present, since) }
		}

		row := ReportMetric{
			Metric:    m,
			Aggregate: string(spec.aggregate),
			Segmented: seg.all() || spec.segmented,
			Since:     since,
			Current:   fold(p.days),
			Points:    []ReportPoint{},
		}
		if isComparable(p.previous, since) {
			row.Previous = fold(p.previous)
		}

		switch {
		case r.Step != StepHour:
			row.Points = series(p, r.Step, fold, since)
		case spec.hourly:
			row.Points = hourSeries(p, hours[m], since, now)
			if r.PreviousUntilHour != nil && row.Previous != nil {
				row.Previous = untilHour(spec.aggregate, row.Points, *r.PreviousUntilHour)
			}
		case r.PreviousUntilHour != nil:
			row.Previous = nil
		}

		out[i] = row
	}

	return out, nil
}

// hourSeries splits a single day. Hours that are still to come have no value.
func hourSeries(p period, hours map[string]analytics.CounterValue, since string, now time.Time) []ReportPoint {
	day := p.days[0]
	points := make([]ReportPoint, 24)
	for h := range points {
		at := func(day string) *Value {
			v := hours[day+" "+strconv.Itoa(h)]
			return &Value{Count: float64(v.Count), Sum: float64(v.Sum)}
		}

		points[h] = ReportPoint{Date: day, Hour: &h}
		future := day == analytics.Day(now) && h > now.In(analytics.Location).Hour()
		if since != "" && day >= since && !future {
			points[h].Current = at(day)
		}
		if isComparable(p.previous, since) {
			points[h].Previous = at(p.previous[0])
		}
	}
	return points
}

func untilHour(kind aggregate, points []ReportPoint, hour int) *Value {
	out := Value{}
	for _, p := range points[:hour+1] {
		if p.Previous == nil {
			continue
		}
		if kind == aggregateMax {
			out.Count = max(out.Count, p.Previous.Count)
			out.Sum = max(out.Sum, p.Previous.Sum)
			continue
		}
		out.Count += p.Previous.Count
		out.Sum += p.Previous.Sum
	}
	return &out
}

func (s *Service) presentMembers(ctx context.Context, seg segment, p period) (map[string][]xid.ID, error) {
	rows, err := s.repo.People(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	ppl := newPeople(rows)

	out := map[string][]xid.ID{}
	for _, days := range [][]string{p.days, p.previous} {
		if len(days) == 0 {
			continue
		}
		present, err := s.repo.PresentBetween(ctx, days[0], days[len(days)-1])
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}

		at := map[string]time.Time{}
		for _, day := range days {
			at[day], _ = parseDay(day)
		}
		for _, row := range present {
			if v, known := ppl[row.AccountID]; known && !v.bot && seg.includes(v, at[row.Day]) {
				out[row.Day] = append(out[row.Day], row.AccountID)
			}
		}
	}
	return out, nil
}

func (s *Service) reportBreakdown(ctx context.Context, metric, dimension string, p period, first map[origin]string, everything bool) (*ReportBreakdown, error) {
	spec := catalogue[metric]
	since := first[spec.origin]

	load := func(days []string) (map[string]analytics.CounterValue, float64, error) {
		from, to := days[0], days[len(days)-1]
		known := 0
		for _, day := range days {
			if since != "" && day >= since {
				known++
			}
		}

		if spec.aggregate == aggregateLast {
			last, err := s.repo.LastDay(ctx, metric, from, to)
			if err != nil || last == "" {
				return nil, 1, err
			}
			from, to = last, last
		}

		values, err := s.repo.SumByKey(ctx, metric, dimension, from, to)
		if spec.aggregate == aggregateAverage {
			return values, float64(max(known, 1)), err
		}
		return values, 1, err
	}

	current, divisor, err := load(p.days)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := &ReportBreakdown{Metric: metric, Dimension: dimension, Items: []ReportBreakdownItem{}}
	for key, v := range current {
		out.Total += float64(v.Count) / divisor
		out.Items = append(out.Items, ReportBreakdownItem{
			Key:   key,
			Count: float64(v.Count) / divisor,
			Sum:   float64(v.Sum) / divisor,
		})
	}
	sort.Slice(out.Items, func(i, j int) bool {
		if out.Items[i].Count != out.Items[j].Count {
			return out.Items[i].Count > out.Items[j].Count
		}
		return out.Items[i].Key < out.Items[j].Key
	})
	out.Items = out.Items[:min(len(out.Items), breakdownLimit)]

	if isComparable(p.previous, since) {
		previous, divisor, err := load(p.previous)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		for i := range out.Items {
			count := float64(previous[out.Items[i].Key].Count) / divisor
			out.Items[i].PreviousCount = &count
		}
	}

	keys := make([]string, len(out.Items))
	for i, item := range out.Items {
		keys[i] = item.Key
	}
	labels, err := s.repo.Labels(ctx, dimension, keys, everything)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	for i := range out.Items {
		label := labels[out.Items[i].Key]
		out.Items[i].Label, out.Items[i].Path = label.Name, label.Path
	}

	return out, nil
}

func (s *Service) reportHeatmap(ctx context.Context, metric string, p period) ([]ReportHour, error) {
	rows, err := s.repo.CountersByKey(ctx, []string{metric}, "hour", p.days[0], p.days[len(p.days)-1])
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	cells := [7][24]int64{}
	for _, row := range rows {
		at, err := parseDay(row.Day)
		hour, convErr := strconv.Atoi(row.Key)
		if err != nil || convErr != nil || hour < 0 || hour > 23 {
			continue
		}
		cell := &cells[isoWeekday(at)-1][hour]
		if catalogue[metric].aggregate == aggregateMax {
			*cell = max(*cell, row.Count)
			continue
		}
		*cell += row.Count
	}

	out := make([]ReportHour, 0, 7*24)
	for d := range cells {
		for h, count := range cells[d] {
			out = append(out, ReportHour{Weekday: d + 1, Hour: h, Count: count})
		}
	}
	return out, nil
}

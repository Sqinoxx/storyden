package analytics

import (
	"context"
	"strings"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/analytics"
)

const (
	// recentDays is how far back the frequent rebuild looks. Older days only
	// change when content is removed, which the nightly rebuild picks up.
	recentDays = 2

	weekWindow  = 7
	monthWindow = 30
)

const (
	metricSignup      = "signup"
	metricLogin       = "login"
	metricThread      = "thread"
	metricReply       = "reply"
	metricContributor = "contributor"
	metricActive      = "active"
	metricActiveWeek  = "active_7d"
	metricActiveMonth = "active_30d"
	metricTotal       = "total"
	metricMembers     = "members"
)

func startOfDay(t time.Time) time.Time {
	y, m, d := t.In(analytics.Location).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, analytics.Location)
}

func parseDay(day string) (time.Time, error) {
	return time.ParseInLocation(analytics.DayFormat, day, analytics.Location)
}

// rebuild derives daily counters from what the forum stores anyway, so the
// history reaches back to the first day and later removals are reflected.
func (s *Service) rebuild(ctx context.Context, now time.Time, full bool) error {
	rows, err := s.repo.People(ctx)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	ppl := newPeople(rows)

	var since time.Time
	sinceDay := ""
	if !full {
		since = startOfDay(now).AddDate(0, 0, -recentDays)
		sinceDay = analytics.Day(since)
	}

	contributors := map[string]map[xid.ID]bool{}
	for _, src := range s.repo.Sources() {
		occurrences, err := src.Load(ctx, since)
		if err != nil {
			return fault.Wrap(err, fctx.With(ctx))
		}

		if src.Metric == metricThread || src.Metric == metricReply {
			collectContributors(contributors, occurrences, ppl)
		}

		counters := tally(src.Metric, occurrences, ppl)
		if err := s.repo.Reconcile(ctx, []string{src.Metric}, sinceDay, counters, src.Keep); err != nil {
			return fault.Wrap(err, fctx.With(ctx))
		}
	}

	err = s.repo.Reconcile(ctx, []string{metricContributor}, sinceDay, tallyContributors(contributors, ppl), false)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	if err := s.rebuildActivity(ctx, now, since, ppl); err != nil {
		return err
	}

	return s.snapshotTotals(ctx, now, ppl)
}

func tally(metric string, occurrences []analytics.Occurrence, ppl people) analytics.Counters {
	out := analytics.Counters{}

	for _, o := range occurrences {
		if o.At.IsZero() {
			continue
		}

		p, known := ppl[o.AccountID]
		if known && p.bot && (metric == metricSignup || metric == metricLogin) {
			continue
		}

		add := func(dimension, key string) {
			out.Add(analytics.CounterKey{
				Day: analytics.Day(o.At), Metric: metric, Dimension: dimension, Key: key,
			}, 1, o.Size)
		}

		add("", "")
		add("hour", hourKey(o.At))
		if o.Label != "" {
			add("label", clip(o.Label, maxKeyRunes))
		}
		if o.Category != "" {
			add("category", o.Category)
		}
		if known {
			add("audience", p.audience())
			if !p.bot {
				add("semester", semesterKey(p.semesterAt(o.At)))
			}
		}
	}

	return out
}

func collectContributors(days map[string]map[xid.ID]bool, occurrences []analytics.Occurrence, ppl people) {
	for _, o := range occurrences {
		if p, known := ppl[o.AccountID]; !known || p.bot {
			continue
		}
		day := analytics.Day(o.At)
		if days[day] == nil {
			days[day] = map[xid.ID]bool{}
		}
		days[day][o.AccountID] = true
	}
}

func tallyContributors(days map[string]map[xid.ID]bool, ppl people) analytics.Counters {
	out := analytics.Counters{}
	for day, ids := range days {
		at, err := parseDay(day)
		if err != nil {
			continue
		}
		for id := range ids {
			countPerson(out, day, metricContributor, ppl[id], at, 0)
		}
	}
	return out
}

func countPerson(out analytics.Counters, day, metric string, p person, at time.Time, sum int64) {
	out.Add(analytics.CounterKey{Day: day, Metric: metric}, 1, sum)
	out.Add(analytics.CounterKey{Day: day, Metric: metric, Dimension: "audience", Key: p.audience()}, 1, sum)
	out.Add(analytics.CounterKey{Day: day, Metric: metric, Dimension: "semester", Key: semesterKey(p.semesterAt(at))}, 1, sum)
}

func (s *Service) rebuildActivity(ctx context.Context, now, since time.Time, ppl people) error {
	from, sinceDay := "", ""
	if !since.IsZero() {
		from = analytics.Day(since.AddDate(0, 0, -(monthWindow - 1)))
		sinceDay = analytics.Day(since)
	}

	rows, err := s.repo.ActivitySince(ctx, from)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	counters := tallyActivity(rows, ppl, now)
	metrics := []string{metricActive, metricActiveWeek, metricActiveMonth}
	if err := s.repo.Reconcile(ctx, metrics, sinceDay, counters, true); err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	return nil
}

// tallyActivity counts how many different members were here per day and within
// the week and month ending on it. The sum is the time they spent in seconds.
func tallyActivity(rows []analytics.ActivityRow, ppl people, now time.Time) analytics.Counters {
	out := analytics.Counters{}
	byDay := map[string][]analytics.ActivityRow{}
	first := ""

	for _, row := range rows {
		if p, known := ppl[row.AccountID]; !known || p.bot {
			continue
		}
		byDay[row.Day] = append(byDay[row.Day], row)
		if first == "" || row.Day < first {
			first = row.Day
		}
	}

	at, err := parseDay(first)
	if err != nil {
		return out
	}

	last := map[xid.ID]int{}
	today := analytics.Day(now)
	for i := 0; analytics.Day(at) <= today; i++ {
		day := analytics.Day(at)

		for _, row := range byDay[day] {
			last[row.AccountID] = i
			countPerson(out, day, metricActive, ppl[row.AccountID], at, int64(row.ActiveSeconds))
			countClients(out, day, row.Clients)
		}

		for id, seen := range last {
			if i-seen < weekWindow {
				countPerson(out, day, metricActiveWeek, ppl[id], at, 0)
			}
			if i-seen < monthWindow {
				countPerson(out, day, metricActiveMonth, ppl[id], at, 0)
			}
		}

		at = at.AddDate(0, 0, 1)
	}

	return out
}

// countClients counts a member once per device, browser, system and mode, no
// matter how many combinations of them they used that day.
func countClients(out analytics.Counters, day string, clients []string) {
	dimensions := []string{"device", "browser", "os", "mode"}
	seen := map[[2]string]bool{}

	for _, client := range clients {
		parts := strings.Split(client, "|")
		if len(parts) != len(dimensions) {
			continue
		}
		for i, d := range dimensions {
			k := [2]string{d, parts[i]}
			if seen[k] {
				continue
			}
			seen[k] = true
			out.Add(analytics.CounterKey{Day: day, Metric: metricActive, Dimension: d, Key: parts[i]}, 1, 0)
		}
	}
}

// snapshotTotals notes once a day how much of everything there is, which can't
// be worked out afterwards for things that get removed.
func (s *Service) snapshotTotals(ctx context.Context, now time.Time, ppl people) error {
	totals, err := s.repo.Totals(ctx, now)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	today := analytics.Day(now)
	out := analytics.Counters{}
	for name, v := range totals {
		out[analytics.CounterKey{Day: today, Metric: metricTotal, Dimension: "name", Key: name}] = v
	}
	for _, p := range ppl {
		if !p.bot && !p.deleted {
			countPerson(out, today, metricMembers, p, now, 0)
		}
	}

	err = s.repo.Reconcile(ctx, []string{metricTotal, metricMembers}, today, out, false)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	return nil
}

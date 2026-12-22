package analytics

import (
	"context"
	"math"
	"slices"
	"sort"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/analytics"
)

const (
	cohortMonths = 12

	// regularPosts is how many posts make somebody a regular.
	regularPosts = 5
	// missedPosts is how many posts somebody wrote who will be missed.
	missedPosts = 3
	missedAfter = 30
)

type MemberPath struct {
	Joined      int
	Returned    *int
	Wrote       int
	Regular     int
	MedianHours *float64
}

type CohortMonth struct {
	Month   string
	Present *int
	Wrote   int
	// Partial is a month that is not over or was not counted from its start.
	Partial bool
}

type Cohort struct {
	Month  string
	Size   int
	Months []CohortMonth
}

type LastSigns struct {
	Week    int
	Month   int
	Quarter int
	Longer  int
	Unknown int
}

type MissedMember struct {
	Key    string
	Name   string
	Posts  int
	LastAt time.Time
}

type SemesterActivity struct {
	Semester string
	Members  int
	Active   *int
	Writers  *int
}

type MemberReport struct {
	From      string
	To        string
	Since     string
	Path      MemberPath
	Cohorts   []Cohort
	LastSigns LastSigns
	Semesters []SemesterActivity

	// Missed names people and is only for administrators.
	Missed []MissedMember
}

type memberFacts struct {
	people  people
	present []analytics.Presence
	posts   map[xid.ID][]time.Time
	logins  map[xid.ID]time.Time
	since   string
}

func postsBy(threads []analytics.Thread) map[xid.ID][]time.Time {
	out := map[xid.ID][]time.Time{}
	for _, t := range threads {
		out[t.AuthorID] = append(out[t.AuthorID], t.CreatedAt)
		for _, a := range t.Answers {
			out[a.AuthorID] = append(out[a.AuthorID], a.At)
		}
	}
	for _, at := range out {
		slices.SortFunc(at, time.Time.Compare)
	}
	return out
}

// Members tells how people settle in, whether they stay and who went missing.
func (s *Service) Members(ctx context.Context, q ReportQuery, now time.Time) (*MemberReport, error) {
	first, err := s.firstDays(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	p, err := q.period(now, first[originHistory])
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	rows, err := s.repo.People(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	threads, err := s.repo.Threads(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	logins, err := s.repo.LastLogins(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	facts := memberFacts{
		people: newPeople(rows), posts: postsBy(threads), logins: logins, since: first[originActivity],
	}
	if facts.since != "" {
		facts.present, err = s.repo.PresentBetween(ctx, facts.since, analytics.Day(now))
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
	}

	out := memberReport(facts, p, now, q.Everything)

	if q.Everything {
		ids := make([]xid.ID, len(out.Missed))
		for i, m := range out.Missed {
			ids[i], _ = xid.FromString(m.Key)
		}
		names, err := s.repo.MemberNames(ctx, ids)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		for i := range out.Missed {
			out.Missed[i].Name = names[ids[i]]
		}
	}
	return out, nil
}

func memberReport(f memberFacts, p period, now time.Time, everything bool) *MemberReport {
	for id, v := range f.people {
		if v.bot || v.deleted {
			delete(f.people, id)
		}
	}

	days := map[xid.ID][]string{}
	for _, row := range f.present {
		if _, known := f.people[row.AccountID]; known {
			days[row.AccountID] = append(days[row.AccountID], row.Day)
		}
	}

	out := &MemberReport{From: p.days[0], To: p.days[len(p.days)-1], Since: f.since}
	out.Path = memberPath(f, days, p)
	out.Cohorts = memberCohorts(f, days, out.To, everything)
	out.LastSigns, out.Missed = lastSigns(f, days, now)
	out.Semesters = semesterActivity(f, days, p, now, everything)
	if !everything {
		out.Missed = nil
	}
	return out
}

func memberPath(f memberFacts, days map[xid.ID][]string, p period) MemberPath {
	out := MemberPath{}
	returned := 0
	var hours []float64

	for id, v := range f.people {
		if !p.contains(v.createdAt) {
			continue
		}
		out.Joined++
		joined := analytics.Day(v.createdAt)
		if slices.ContainsFunc(days[id], func(day string) bool { return day > joined }) {
			returned++
		}
		posts := f.posts[id]
		if len(posts) > 0 {
			out.Wrote++
			hours = append(hours, max(0, posts[0].Sub(v.createdAt).Hours()))
		}
		if len(posts) >= regularPosts {
			out.Regular++
		}
	}

	if f.since != "" && f.since <= p.days[0] {
		out.Returned = &returned
	}
	out.MedianHours = median(hours)
	return out
}

func monthOf(day string) string { return day[:len("2006-01")] }

func monthAfter(month string, offset int) string {
	at, _ := time.Parse("2006-01", month)
	return at.AddDate(0, offset, 0).Format("2006-01")
}

// memberCohorts follows everybody who joined in the same month. What a handful
// of people did stays hidden from those who may not look at single members.
func memberCohorts(f memberFacts, days map[xid.ID][]string, to string, everything bool) []Cohort {
	type active struct{ present, wrote map[string]int }
	last := monthOf(to)
	sizes := map[string]int{}
	counts := map[string]active{}

	for id, v := range f.people {
		joined := monthOf(analytics.Day(v.createdAt))
		sizes[joined]++
		c, ok := counts[joined]
		if !ok {
			c = active{map[string]int{}, map[string]int{}}
			counts[joined] = c
		}

		present, wrote := map[string]bool{}, map[string]bool{}
		for _, day := range days[id] {
			if day <= to {
				present[monthOf(day)] = true
			}
		}
		for _, at := range f.posts[id] {
			if day := analytics.Day(at); day <= to {
				wrote[monthOf(day)] = true
			}
		}
		for m := range present {
			c.present[m]++
		}
		for m := range wrote {
			c.wrote[m]++
		}
	}

	end, _ := parseDay(to)
	unfinished := monthOf(analytics.Day(end.AddDate(0, 0, 1))) == last

	out := []Cohort{}
	for back := cohortMonths - 1; back >= 0; back-- {
		month := monthAfter(last, -back)
		if sizes[month] == 0 {
			continue
		}
		c := Cohort{Month: month, Size: sizes[month], Months: []CohortMonth{}}
		if everything || c.Size >= minCohort {
			for offset := 1; offset <= back; offset++ {
				m := monthAfter(month, offset)
				cell := CohortMonth{Month: m, Wrote: counts[month].wrote[m], Partial: m == last && unfinished}
				if f.since != "" && m >= monthOf(f.since) {
					n := counts[month].present[m]
					cell.Present = &n
					cell.Partial = cell.Partial || (m == monthOf(f.since) && f.since != m+"-01")
				}
				c.Months = append(c.Months, cell)
			}
		}
		out = append(out, c)
	}
	return out
}

func lastSigns(f memberFacts, days map[xid.ID][]string, now time.Time) (LastSigns, []MissedMember) {
	out := LastSigns{}
	missed := []MissedMember{}
	today := startOfDay(now)

	for id, v := range f.people {
		last := f.logins[id]
		if posts := f.posts[id]; len(posts) > 0 && posts[len(posts)-1].After(last) {
			last = posts[len(posts)-1]
		}
		if len(days[id]) > 0 {
			if at, err := parseDay(slices.Max(days[id])); err == nil && at.After(last) {
				last = at
			}
		}
		if last.IsZero() {
			out.Unknown++
			continue
		}

		ago := int(math.Round(today.Sub(startOfDay(last)).Hours() / 24))
		switch {
		case ago < 7:
			out.Week++
		case ago < missedAfter:
			out.Month++
		case ago < 90:
			out.Quarter++
		default:
			out.Longer++
		}

		if ago >= missedAfter && !v.team && len(f.posts[id]) >= missedPosts {
			missed = append(missed, MissedMember{Key: id.String(), Posts: len(f.posts[id]), LastAt: last})
		}
	}

	sort.Slice(missed, func(i, j int) bool {
		if missed[i].Posts != missed[j].Posts {
			return missed[i].Posts > missed[j].Posts
		}
		return missed[i].Key < missed[j].Key
	})
	return out, missed[:min(len(missed), listLimit)]
}

func semesterActivity(f memberFacts, days map[xid.ID][]string, p period, now time.Time, everything bool) []SemesterActivity {
	type figures struct{ members, active, writers int }
	rows := map[string]*figures{}
	from, to := p.days[0], p.days[len(p.days)-1]

	for id, v := range f.people {
		key := semesterKey(v.semesterAt(now))
		if rows[key] == nil {
			rows[key] = &figures{}
		}
		row := rows[key]
		row.members++
		if slices.ContainsFunc(days[id], func(day string) bool { return day >= from && day <= to }) {
			row.active++
		}
		if slices.ContainsFunc(f.posts[id], p.contains) {
			row.writers++
		}
	}

	out := []SemesterActivity{}
	for key, row := range rows {
		v := SemesterActivity{Semester: key, Members: row.members}
		if everything || row.members >= minCohort {
			v.Writers = &row.writers
			if f.since != "" && f.since <= to {
				v.Active = &row.active
			}
		}
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Semester < out[j].Semester })
	return out
}

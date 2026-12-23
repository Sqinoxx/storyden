package analytics

import (
	"context"
	"strconv"
	"sync"
	"time"

	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/analytics"
	"github.com/Southclaws/storyden/app/services/account/semester"
)

const (
	directoryTTL   = 10 * time.Minute
	directoryRetry = time.Minute

	// minCohort is how many members a study semester needs before anonymous
	// events mention it. In a smaller one they could be traced to a person.
	minCohort = 5
)

const (
	audienceGuest  = "guest"
	audienceMember = "member"
	audienceTeam   = "team"
)

type person struct {
	bot       bool
	team      bool
	deleted   bool
	academic  semester.Academic
	hasTerm   bool
	createdAt time.Time
}

func (p person) audience() string {
	if p.team {
		return audienceTeam
	}
	return audienceMember
}

// semesterAt is the study semester a member was in at a given time, or false if
// that is unknown.
func (p person) semesterAt(at time.Time) (int, bool) {
	if !p.hasTerm {
		return 0, false
	}

	elapsed := p.academic.Term.Elapsed(semester.TermFor(at.In(analytics.Location)))
	if p.academic.Semester == semester.Finished {
		return semester.Finished, elapsed >= 0
	}
	if p.academic.Semester+elapsed < semester.Min {
		return 0, false
	}
	if elapsed < 0 {
		return p.academic.Semester + elapsed, true
	}
	return semester.Current(p.academic.Semester, p.academic.Term, at), true
}

type people map[xid.ID]person

func newPeople(rows []analytics.Person) people {
	out := make(people, len(rows))
	for _, r := range rows {
		academic, ok := semester.FromMetadata(r.Metadata)
		out[r.ID] = person{
			bot:       r.Bot,
			team:      r.Team,
			deleted:   r.Deleted,
			academic:  academic,
			hasTerm:   ok,
			createdAt: r.CreatedAt,
		}
	}
	return out
}

func (p people) cohorts(at time.Time) map[int]int {
	sizes := map[int]int{}
	for _, v := range p {
		if v.bot || v.deleted {
			continue
		}
		if s, ok := v.semesterAt(at); ok {
			sizes[s]++
		}
	}
	return sizes
}

func semesterKey(s int, known bool) string {
	switch {
	case !known:
		return "unknown"
	case s == semester.Finished:
		return "finished"
	default:
		return strconv.Itoa(s)
	}
}

type directory struct {
	load func(ctx context.Context) ([]analytics.Person, error)
	now  func() time.Time

	mu       sync.Mutex
	people   people
	cohorts  map[int]int
	loadedAt time.Time
	triedAt  time.Time
}

func (d *directory) lookup(ctx context.Context, id xid.ID) (person, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()

	now := d.now()
	p, known := d.people[id]
	stale := now.Sub(d.loadedAt) >= directoryTTL || !known
	if stale && now.Sub(d.triedAt) >= directoryRetry {
		d.triedAt = now
		if rows, err := d.load(ctx); err == nil {
			d.people = newPeople(rows)
			d.cohorts = d.people.cohorts(now)
			d.loadedAt = now
		}
		p, known = d.people[id]
	}

	return p, known
}

// anonymousSemester is the semester an anonymous event may carry.
func (d *directory) anonymousSemester(p person) *int {
	now := d.now()
	s, ok := p.semesterAt(now)
	if !ok {
		return nil
	}

	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cohorts[s] < minCohort {
		return nil
	}
	return &s
}

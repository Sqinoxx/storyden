package analytics_watch

import (
	"context"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/rs/xid"

	usage "github.com/Southclaws/storyden/app/resources/analytics"
	"github.com/Southclaws/storyden/app/services/account/semester"
	"github.com/Southclaws/storyden/app/services/analytics"
)

const (
	PeriodWeek     = "week"
	PeriodMonth    = "month"
	PeriodSemester = "semester"
	PeriodYear     = "year"

	maxGoals      = 20
	earlierPoints = 5

	// A forecast needs a part of the period to go by.
	forecastFrom = 0.1
)

type GoalState string

const (
	// GoalReached is final: the figure cannot fall below its target again.
	GoalReached GoalState = "reached"
	GoalOnTrack GoalState = "on_track"
	GoalBehind  GoalState = "behind"
	// GoalMissed is final too: a limit was exceeded.
	GoalMissed GoalState = "missed"
	// GoalOpen is when nothing can be said about the outcome yet.
	GoalOpen GoalState = "open"
)

type GoalStatus struct {
	usage.Goal
	Lower    bool
	From     string
	To       string
	Elapsed  float64
	Value    *float64
	Forecast *float64
	State    GoalState
	Earlier  []analytics.MeasurePoint
}

// goalPeriod is the period containing now. The end is the first day after it.
func goalPeriod(period string, now time.Time) (start, end time.Time, ok bool) {
	today := startOfDay(now)
	first := func(year int, month time.Month) time.Time {
		return time.Date(year, month, 1, 0, 0, 0, 0, usage.Location)
	}

	switch period {
	case PeriodWeek:
		start = monday(today)
		return start, start.AddDate(0, 0, 7), true
	case PeriodMonth:
		start = first(today.Year(), today.Month())
		return start, start.AddDate(0, 1, 0), true
	case PeriodSemester:
		term := semester.TermFor(today)
		start = first(term.Year, time.April)
		if term.Winter {
			start = first(term.Year, time.October)
		}
		return start, start.AddDate(0, 6, 0), true
	case PeriodYear:
		start = first(today.Year(), time.January)
		return start, start.AddDate(1, 0, 0), true
	default:
		return time.Time{}, time.Time{}, false
	}
}

func monday(day time.Time) time.Time {
	return day.AddDate(0, 0, -((int(day.Weekday()) + 6) % 7))
}

func validateGoal(g usage.Goal) error {
	if m, ok := analytics.FindMeasure(g.Measure); !ok || m.IsServer() {
		return invalid("unknown measure", "This figure does not exist.")
	}
	if _, _, ok := goalPeriod(g.Period, time.Now()); !ok {
		return invalid("unknown period", "This period does not exist.")
	}
	if g.Target <= 0 {
		return invalid("invalid target", "The target has to be more than 0.")
	}
	return nil
}

func (s *Service) Goals(ctx context.Context, now time.Time) ([]GoalStatus, error) {
	goals, err := s.repo.Goals(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	out := make([]GoalStatus, 0, len(goals))
	for _, g := range goals {
		st, err := s.goalStatus(ctx, g, now)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		out = append(out, *st)
	}
	return out, nil
}

func (s *Service) AddGoal(ctx context.Context, g usage.Goal, now time.Time) (*GoalStatus, error) {
	if err := validateGoal(g); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	existing, err := s.repo.Goals(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	if len(existing) >= maxGoals {
		return nil, fault.Wrap(invalid("too many goals", "There can be 20 goals at most."), fctx.With(ctx))
	}
	added, err := s.repo.AddGoal(ctx, g)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return s.settleGoal(ctx, *added, now)
}

func (s *Service) UpdateGoal(ctx context.Context, g usage.Goal, now time.Time) (*GoalStatus, error) {
	if err := validateGoal(g); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	updated, err := s.repo.UpdateGoal(ctx, g)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return s.settleGoal(ctx, *updated, now)
}

func (s *Service) DeleteGoal(ctx context.Context, id xid.ID) error {
	return s.repo.DeleteGoal(ctx, id)
}

// settleGoal keeps a goal that is already reached from being announced as news.
func (s *Service) settleGoal(ctx context.Context, g usage.Goal, now time.Time) (*GoalStatus, error) {
	st, err := s.goalStatus(ctx, g, now)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	if st.State == GoalReached {
		if _, err := s.repo.ClaimGoal(ctx, g.ID, st.From); err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
	}
	return st, nil
}

func (s *Service) goalStatus(ctx context.Context, g usage.Goal, now time.Time) (*GoalStatus, error) {
	m, known := analytics.FindMeasure(g.Measure)
	start, end, ok := goalPeriod(g.Period, now)
	if !known || !ok {
		return nil, fault.New("goal does not fit any measure", fctx.With(ctx))
	}

	st := &GoalStatus{
		Goal:    g,
		Lower:   m.Lower,
		From:    usage.Day(start),
		To:      usage.Day(end.AddDate(0, 0, -1)),
		Elapsed: float64(now.Sub(start)) / float64(end.Sub(start)),
		Earlier: []analytics.MeasurePoint{},
	}

	var err error
	if st.Value, st.Earlier, err = s.goalValues(ctx, m, g.Period, start, now); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	if st.Value != nil && m.Accumulates() && st.Elapsed >= forecastFrom {
		v := *st.Value / st.Elapsed
		st.Forecast = &v
	}
	st.State = goalState(m, g.Target, st.Value, st.Forecast)
	return st, nil
}

// goalValues reads the running period and the ones before it that are known.
func (s *Service) goalValues(ctx context.Context, m analytics.Measure, period string, start, now time.Time) (*float64, []analytics.MeasurePoint, error) {
	earlier := []analytics.MeasurePoint{}
	add := func(p analytics.MeasurePoint, since string) {
		if p.Value != nil && since != "" && p.Date >= since {
			earlier = append(earlier, p)
		}
	}

	switch period {
	case PeriodWeek, PeriodMonth:
		from, step := start.AddDate(0, 0, -7*earlierPoints), analytics.StepWeek
		if period == PeriodMonth {
			from, step = start.AddDate(0, -earlierPoints, 0), analytics.StepMonth
		}
		r, err := s.read(ctx, m, from, now, step, now)
		if err != nil || len(r.Points) == 0 {
			return nil, earlier, err
		}
		last := len(r.Points) - 1
		for _, p := range r.Points[:last] {
			add(p, r.Since)
		}
		return r.Points[last].Value, earlier, nil
	}

	current, err := s.read(ctx, m, start, now, analytics.StepMonth, now)
	if err != nil {
		return nil, nil, err
	}
	previous, _, _ := goalPeriod(period, start.AddDate(0, 0, -1))
	if current.Since != "" && usage.Day(previous) >= current.Since {
		r, err := s.read(ctx, m, previous, start.AddDate(0, 0, -1), analytics.StepMonth, now)
		if err != nil {
			return nil, nil, err
		}
		add(analytics.MeasurePoint{Date: usage.Day(previous), Value: r.Value}, r.Since)
	}
	return current.Value, earlier, nil
}

func goalState(m analytics.Measure, target float64, value, forecast *float64) GoalState {
	if value == nil {
		return GoalOpen
	}

	if m.Lower {
		switch {
		case *value > target && m.Settles():
			return GoalMissed
		case *value > target, forecast != nil && *forecast > target:
			return GoalBehind
		default:
			return GoalOnTrack
		}
	}

	switch {
	case *value >= target && m.Settles():
		return GoalReached
	case *value >= target:
		return GoalOnTrack
	case m.Accumulates() && forecast == nil, !m.Accumulates() && m.Settles():
		return GoalOpen
	case forecast != nil && *forecast >= target:
		return GoalOnTrack
	default:
		return GoalBehind
	}
}

func (s *Service) checkGoals(ctx context.Context, now time.Time) error {
	if !s.figures.Collects(ctx) {
		return nil
	}
	goals, err := s.Goals(ctx, now)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	reached := []GoalStatus{}
	for _, g := range goals {
		if g.State != GoalReached || g.ReachedPeriod == g.From {
			continue
		}
		first, err := s.repo.ClaimGoal(ctx, g.ID, g.From)
		if err != nil {
			return fault.Wrap(err, fctx.With(ctx))
		}
		if first {
			reached = append(reached, g)
		}
	}
	if len(reached) == 0 {
		return nil
	}
	return s.announceGoals(ctx, reached)
}

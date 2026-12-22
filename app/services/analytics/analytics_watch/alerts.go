package analytics_watch

import (
	"context"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/rs/xid"

	usage "github.com/Southclaws/storyden/app/resources/analytics"
	"github.com/Southclaws/storyden/app/services/analytics"
)

const (
	ConditionAbove = "above"
	ConditionBelow = "below"
	ConditionRise  = "rise"
	ConditionDrop  = "drop"

	WindowDay  = "day"
	WindowWeek = "week"

	maxAlerts = 30

	// comparableCount is how large a count has to be before a change in
	// percent means anything.
	comparableCount = 10
)

func validateAlert(a usage.Alert) error {
	m, ok := analytics.FindMeasure(a.Measure)
	if !ok {
		return invalid("unknown measure", "This figure does not exist.")
	}
	switch a.Condition {
	case ConditionAbove, ConditionBelow:
	case ConditionRise, ConditionDrop:
		if m.IsServer() {
			return invalid("no comparison", "This figure can only be compared with a fixed value.")
		}
		if a.Threshold <= 0 || (a.Condition == ConditionDrop && a.Threshold > 1) {
			return invalid("invalid threshold", "The change has to be more than 0 percent, and a drop at most 100 percent.")
		}
	default:
		return invalid("unknown condition", "This condition does not exist.")
	}
	if a.Window != WindowDay && a.Window != WindowWeek {
		return invalid("unknown window", "This period does not exist.")
	}
	if a.Threshold < 0 {
		return invalid("invalid threshold", "The value cannot be negative.")
	}
	return nil
}

func (s *Service) Alerts(ctx context.Context) ([]usage.Alert, error) {
	return s.repo.Alerts(ctx)
}

// AddAlert checks the new rule right away, without telling anyone.
func (s *Service) AddAlert(ctx context.Context, a usage.Alert, now time.Time) (*usage.Alert, error) {
	if err := validateAlert(a); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	existing, err := s.repo.Alerts(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	if len(existing) >= maxAlerts {
		return nil, fault.Wrap(invalid("too many alerts", "There can be 30 alerts at most."), fctx.With(ctx))
	}

	added, err := s.repo.AddAlert(ctx, a)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return s.recheck(ctx, *added, now)
}

func (s *Service) UpdateAlert(ctx context.Context, a usage.Alert, now time.Time) (*usage.Alert, error) {
	if err := validateAlert(a); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	updated, err := s.repo.UpdateAlert(ctx, a)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return s.recheck(ctx, *updated, now)
}

func (s *Service) DeleteAlert(ctx context.Context, id xid.ID) error {
	return s.repo.DeleteAlert(ctx, id)
}

func (s *Service) recheck(ctx context.Context, a usage.Alert, now time.Time) (*usage.Alert, error) {
	if _, err := s.checkAlert(ctx, a, now); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return s.repo.Alert(ctx, a.ID)
}

func (s *Service) checkAlerts(ctx context.Context, now time.Time) error {
	alerts, err := s.repo.Alerts(ctx)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	started := []usage.Alert{}
	for _, a := range alerts {
		begins, err := s.checkAlert(ctx, a, now)
		if err != nil {
			return fault.Wrap(err, fctx.With(ctx))
		}
		if !begins {
			continue
		}
		current, err := s.repo.Alert(ctx, a.ID)
		if err != nil {
			return fault.Wrap(err, fctx.With(ctx))
		}
		started = append(started, *current)
	}

	if len(started) == 0 {
		return nil
	}
	return s.announceAlerts(ctx, started)
}

func (s *Service) checkAlert(ctx context.Context, a usage.Alert, now time.Time) (bool, error) {
	m, ok := analytics.FindMeasure(a.Measure)
	if !ok || !a.Enabled || (!m.IsServer() && !s.figures.Collects(ctx)) {
		return false, nil
	}

	f, err := s.observe(ctx, m, a, now)
	if err != nil {
		return false, fault.Wrap(err, fctx.With(ctx))
	}
	if f.value == nil {
		return false, nil
	}
	return s.repo.RecordAlert(ctx, a.ID, f.value, f.base, f.holds(m, a), now)
}

type finding struct {
	value *float64
	base  *float64
}

func (s *Service) observe(ctx context.Context, m analytics.Measure, a usage.Alert, now time.Time) (finding, error) {
	from, to := alertWindow(m, a, now)

	known := func(from, to time.Time) (*float64, error) {
		r, err := s.read(ctx, m, from, to, analytics.StepDay, now)
		if err != nil {
			return nil, err
		}
		// The first day of a collection is not a whole one.
		if !m.IsServer() && (r.Since == "" || usage.Day(from) <= r.Since) {
			return nil, nil
		}
		return r.Value, nil
	}

	value, err := known(from, to)
	if err != nil || (a.Condition != ConditionRise && a.Condition != ConditionDrop) {
		return finding{value: value}, err
	}
	// The same weekdays, since every week has its own rhythm.
	base, err := known(from.AddDate(0, 0, -7), to.AddDate(0, 0, -7))
	return finding{value: value, base: base}, err
}

// alertWindow includes today only where a day that is not over yet can prove
// the condition. Everything else waits for whole days.
func alertWindow(m analytics.Measure, a usage.Alert, now time.Time) (from, to time.Time) {
	to = startOfDay(now)
	rising := a.Condition == ConditionAbove || a.Condition == ConditionRise
	if !m.IsServer() && !(rising && m.Settles()) {
		to = to.AddDate(0, 0, -1)
	}
	if a.Window == WindowWeek {
		return to.AddDate(0, 0, -6), to
	}
	return to, to
}

func (f finding) holds(m analytics.Measure, a usage.Alert) bool {
	switch a.Condition {
	case ConditionAbove:
		return *f.value > a.Threshold
	case ConditionBelow:
		return *f.value < a.Threshold
	}

	if f.base == nil || *f.base <= 0 || (m.Unit == analytics.UnitCount && *f.base < comparableCount) {
		return false
	}
	change := (*f.value - *f.base) / *f.base
	if a.Condition == ConditionDrop {
		return change <= -a.Threshold
	}
	return change >= a.Threshold
}

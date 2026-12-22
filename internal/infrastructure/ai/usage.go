package ai

import (
	"context"
	"errors"
	"time"
)

type Outcome int

const (
	OutcomeOK Outcome = iota
	OutcomeFailed
	OutcomeBusy
	OutcomeCancelled
)

// Usage describes one finished language model job. It has no prompt or answer.
type Usage struct {
	Feature  string
	Outcome  Outcome
	Duration time.Duration
}

// WithFeature names the feature a prompt is for in the usage statistics.
func WithFeature(name string) Option {
	return func(o *Options) { o.Feature = name }
}

// ObserveUsage reports every finished job of p to fn.
func ObserveUsage(p Prompter, fn func(Usage)) {
	if q, ok := p.(*Queue); ok {
		q.observer.Store(&fn)
	}
}

func (q *Queue) report(feature string, start time.Time, err error) {
	fn := q.observer.Load()
	if fn == nil {
		return
	}
	(*fn)(Usage{Feature: feature, Outcome: outcomeOf(err), Duration: q.now().Sub(start)})
}

func outcomeOf(err error) Outcome {
	switch {
	case err == nil:
		return OutcomeOK
	case errors.Is(err, ErrBusy):
		return OutcomeBusy
	case errors.Is(err, ErrPreempted), errors.Is(err, context.Canceled):
		return OutcomeCancelled
	default:
		return OutcomeFailed
	}
}

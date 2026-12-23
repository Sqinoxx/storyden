package analytics

import (
	"context"
	"sort"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"

	"github.com/Southclaws/storyden/app/resources/analytics"
)

const (
	// maxHourDays is how long a period may be to show every single hour.
	maxHourDays = 3

	vitalLoad = "LCP"
	// fastLoad is what Google calls a good load time, in milliseconds.
	fastLoad = 2500
	// minLoads keeps areas out that were hardly ever measured.
	minLoads = 5
)

var vitalNames = []string{vitalLoad, "INP", "CLS", "FCP", "TTFB"}

type Vital struct {
	Name    string
	Good    int
	Medium  int
	Poor    int
	Average float64
}

type RouteSpeed struct {
	Route string
	Loads int
	Fast  int
}

type ServerLoad struct {
	Step   Step
	Points []analytics.ServerHour
	Total  *analytics.ServerHour
	// DBGrowthBytes is how much the database grew within the period.
	DBGrowthBytes *int64

	Errors     []analytics.OpenError
	ErrorCount int
}

type TechnologyReport struct {
	From   string
	To     string
	Since  string
	Vitals []Vital
	Routes []RouteSpeed
	// Server is only filled for somebody who may see everything.
	Server *ServerLoad
}

func (s *Service) Technology(ctx context.Context, q ReportQuery, now time.Time) (*TechnologyReport, error) {
	first, err := s.firstDays(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	p, err := q.period(now, first[originHistory])
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	out := &TechnologyReport{From: p.days[0], To: p.days[len(p.days)-1], Since: first[originUsage], Vitals: []Vital{}}

	for _, name := range vitalNames {
		ratings, err := s.repo.SumByKey(ctx, analytics.KindVital, name, out.From, out.To)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		if v, ok := vitalOf(name, ratings); ok {
			out.Vitals = append(out.Vitals, v)
		}
	}

	all, err := s.repo.LoadsByRoute(ctx, vitalLoad, out.From, out.To, 0)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	fast, err := s.repo.LoadsByRoute(ctx, vitalLoad, out.From, out.To, fastLoad)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	out.Routes = routeSpeeds(all, fast)

	if q.Everything {
		if out.Server, err = s.serverLoad(ctx, p); err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
	}
	return out, nil
}

func vitalOf(name string, ratings map[string]analytics.CounterValue) (Vital, bool) {
	good, medium, poor := ratings["good"], ratings["needs-improvement"], ratings["poor"]
	total := good.Count + medium.Count + poor.Count
	if total == 0 {
		return Vital{}, false
	}

	average := float64(good.Sum+medium.Sum+poor.Sum) / float64(total)
	if name == "CLS" {
		average /= clsScale
	}
	return Vital{
		Name: name, Good: int(good.Count), Medium: int(medium.Count), Poor: int(poor.Count), Average: average,
	}, true
}

// routeSpeeds puts the area with the most slow loads first.
func routeSpeeds(all, fast map[string]int) []RouteSpeed {
	out := []RouteSpeed{}
	for route, n := range all {
		if n >= minLoads {
			out = append(out, RouteSpeed{Route: route, Loads: n, Fast: fast[route]})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i].Loads-out[i].Fast, out[j].Loads-out[j].Fast
		if a != b {
			return a > b
		}
		return out[i].Route < out[j].Route
	})
	return out
}

func (s *Service) serverLoad(ctx context.Context, p period) (*ServerLoad, error) {
	from, until := p.bounds()
	hours, err := s.repo.ServerHoursBetween(ctx, from, until)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	out := loadOf(hours, len(p.days))
	if out.Errors, out.ErrorCount, err = s.repo.OpenErrors(ctx, listLimit); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return out, nil
}

func loadOf(hours []analytics.ServerHour, days int) *ServerLoad {
	out := &ServerLoad{Step: StepHour, Points: []analytics.ServerHour{}}
	if days > maxHourDays {
		out.Step = pickStep("", days, segment{})
	}

	bucket := ""
	firstDB := int64(0)
	for _, h := range hours {
		if firstDB == 0 {
			firstDB = h.DBSizeBytes
		}
		if out.Total == nil {
			total := h
			out.Total = &total
		} else {
			total := out.Total.Merge(h)
			out.Total = &total
		}

		at := h.Hour.UTC().Format(time.RFC3339)
		if out.Step != StepHour {
			at = bucketOf(analytics.Day(h.Hour), out.Step)
		}
		if n := len(out.Points); n > 0 && at == bucket {
			start := out.Points[n-1].Hour
			out.Points[n-1] = out.Points[n-1].Merge(h)
			out.Points[n-1].Hour = start
		} else {
			out.Points = append(out.Points, h)
			bucket = at
		}
	}

	if out.Total != nil && firstDB > 0 {
		growth := out.Total.DBSizeBytes - firstDB
		out.DBGrowthBytes = &growth
	}
	return out
}

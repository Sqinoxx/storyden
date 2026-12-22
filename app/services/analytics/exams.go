package analytics

import (
	"context"
	"slices"
	"sort"
	"strconv"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"

	"github.com/Southclaws/storyden/app/resources/analytics"
	"github.com/Southclaws/storyden/app/resources/exam_protocol"
)

// minProtocols keeps answers closed while they could be traced to a person.
const minProtocols = 5

type NamedCount struct {
	Name  string
	Count int
}

type ExamQuestion struct {
	ID       string
	Label    string
	Answered int
	Options  []NamedCount
}

type ExamReport struct {
	From       string
	To         string
	Submitted  int
	MedianDays *float64
	Subjects   []NamedCount
	// Evaluated is false while there are too few protocols to stay anonymous.
	Evaluated    bool
	AverageGrade *float64
	Grades       []NamedCount
	Questions    []ExamQuestion
	Filled       []NamedCount
}

func (s *Service) Exams(ctx context.Context, q ReportQuery, now time.Time) (*ExamReport, error) {
	p, err := s.contentPeriod(ctx, q, now)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	from, _ := p.bounds()
	protocols, err := s.repo.SubmittedProtocols(ctx, from)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return examReport(protocols, p), nil
}

func byCount(counts map[string]int) []NamedCount {
	out := make([]NamedCount, 0, len(counts))
	for name, n := range counts {
		out = append(out, NamedCount{Name: name, Count: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func examReport(all []analytics.SubmittedProtocol, p period) *ExamReport {
	out := &ExamReport{
		From: p.days[0], To: p.days[len(p.days)-1],
		Grades: []NamedCount{}, Questions: []ExamQuestion{}, Filled: []NamedCount{},
	}

	protocols := []analytics.SubmittedProtocol{}
	subjects := map[string]int{}
	days := []float64{}
	for _, v := range all {
		if !p.contains(v.SubmittedAt) {
			continue
		}
		protocols = append(protocols, v)
		subjects[v.Subject]++
		if !v.SurveyStartedAt.IsZero() {
			days = append(days, max(0, v.SubmittedAt.Sub(v.SurveyStartedAt).Hours()/24))
		}
	}

	out.Submitted = len(protocols)
	out.MedianDays = median(days)
	out.Subjects = byCount(subjects)
	out.Evaluated = len(protocols) >= minProtocols
	if out.Evaluated {
		out.evaluate(protocols)
	}
	return out
}

func (r *ExamReport) evaluate(protocols []analytics.SubmittedProtocol) {
	for _, f := range exam_protocol.Fields {
		filled := 0
		chosen := map[string]int{}
		for _, v := range protocols {
			if !exam_protocol.IsFilled(v.Content, f) {
				continue
			}
			filled++
			for _, option := range v.Content.Answers[f.ID].Values {
				chosen[option]++
			}
		}
		r.Filled = append(r.Filled, NamedCount{Name: f.Label, Count: filled})

		if f.Kind == exam_protocol.FieldKindMulti && filled >= minProtocols {
			q := ExamQuestion{ID: f.ID, Label: f.Label, Answered: filled}
			for _, option := range f.Options {
				q.Options = append(q.Options, NamedCount{Name: option, Count: chosen[option]})
			}
			r.Questions = append(r.Questions, q)
		}
	}

	grades := map[int]int{}
	sum, graded := 0, 0
	for _, v := range protocols {
		if g, ok := v.Content.Grade.Get(); ok {
			grades[g]++
			sum += g
			graded++
		}
	}
	if graded < minProtocols {
		return
	}
	average := float64(sum) / float64(graded)
	r.AverageGrade = &average

	steps := []int{1, 2, 3, 4, 5}
	for g := range grades {
		if !slices.Contains(steps, g) {
			steps = append(steps, g)
		}
	}
	slices.Sort(steps)
	for _, g := range steps {
		r.Grades = append(r.Grades, NamedCount{Name: strconv.Itoa(g), Count: grades[g]})
	}
}

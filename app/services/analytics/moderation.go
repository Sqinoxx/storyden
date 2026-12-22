package analytics

import (
	"context"
	"sort"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/analytics"
)

const (
	queueReports  = "report"
	queueAccess   = "access_request"
	queuePosts    = "post"
	queuePages    = "library_page"
	queueFeedback = "feedback"

	statusResolved  = "resolved"
	statusOpen      = "open"
	statusRequested = "requested"
)

type QueueItem struct {
	Kind     string
	Count    int
	OldestAt *time.Time
}

type ReportSummary struct {
	Total       int
	Resolved    int
	Automatic   int
	MedianHours *float64
	Kinds       []NamedCount
}

type PassSummary struct {
	Name        string
	Active      int
	Waiting     int
	Requested   int
	Approved    int
	Rejected    int
	MedianHours *float64
}

type FeedbackSummary struct {
	Category string
	Total    int
	Statuses map[string]int
}

type Helper struct {
	Key     string
	Name    string
	Actions int
	Reports int
}

type ModerationReport struct {
	From     string
	To       string
	Queue    []QueueItem
	Reports  ReportSummary
	Warnings int
	Passes   []PassSummary
	Feedback []FeedbackSummary
	// Team is only filled for somebody who may see everything.
	Team []Helper
}

func (s *Service) Moderation(ctx context.Context, q ReportQuery, now time.Time) (*ModerationReport, error) {
	p, err := s.contentPeriod(ctx, q, now)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	from, until := p.bounds()

	reports, err := s.repo.Reports(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	feedback, err := s.repo.Feedback(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	passes, grants, err := s.repo.Passes(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	posts, err := s.repo.PostsInReview(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	pages, err := s.repo.PagesInReview(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := &ModerationReport{
		From:     p.days[0],
		To:       p.days[len(p.days)-1],
		Reports:  summariseReports(reports, p),
		Passes:   summarisePasses(passes, grants, p, now),
		Feedback: summariseFeedback(feedback, p),
		Queue: []QueueItem{
			waitingCases(queueReports, reports, func(c analytics.Case) bool { return c.Status != statusResolved }),
			waitingGrants(grants),
			{Kind: queuePosts, Count: posts.Count, OldestAt: posts.OldestAt},
			{Kind: queuePages, Count: pages.Count, OldestAt: pages.OldestAt},
			waitingCases(queueFeedback, feedback, func(c analytics.Case) bool { return c.Status == statusOpen }),
		},
	}

	if out.Warnings, err = s.repo.WarningsBetween(ctx, from, until); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	if q.Everything {
		if out.Team, err = s.team(ctx, reports, p); err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
	}
	return out, nil
}

func (i *QueueItem) add(at time.Time) {
	i.Count++
	if i.OldestAt == nil || at.Before(*i.OldestAt) {
		i.OldestAt = &at
	}
}

func waitingCases(kind string, cases []analytics.Case, waits func(analytics.Case) bool) QueueItem {
	out := QueueItem{Kind: kind}
	for _, c := range cases {
		if waits(c) {
			out.add(c.CreatedAt)
		}
	}
	return out
}

func requestedAt(g analytics.PassGrant) time.Time {
	if g.RequestedAt != nil {
		return *g.RequestedAt
	}
	return g.CreatedAt
}

func waitingGrants(grants []analytics.PassGrant) QueueItem {
	out := QueueItem{Kind: queueAccess}
	for _, g := range grants {
		if g.Status == statusRequested {
			out.add(requestedAt(g))
		}
	}
	return out
}

func summariseReports(reports []analytics.Case, p period) ReportSummary {
	out := ReportSummary{}
	kinds := map[string]int{}
	hours := []float64{}
	for _, c := range reports {
		if !p.contains(c.CreatedAt) {
			continue
		}
		out.Total++
		kinds[c.Kind]++
		if c.Automatic {
			out.Automatic++
		}
		if c.Status == statusResolved {
			out.Resolved++
			hours = append(hours, max(0, c.UpdatedAt.Sub(c.CreatedAt).Hours()))
		}
	}
	out.MedianHours = median(hours)
	out.Kinds = byCount(kinds)
	return out
}

func summarisePasses(passes []analytics.Pass, grants []analytics.PassGrant, p period, now time.Time) []PassSummary {
	rows := map[xid.ID]*PassSummary{}
	hours := map[xid.ID][]float64{}
	for _, pass := range passes {
		rows[pass.ID] = &PassSummary{Name: pass.Name}
	}

	for _, g := range grants {
		row := rows[g.PassID]
		if row == nil {
			continue
		}
		switch g.Status {
		case statusActive:
			if g.ExpiresAt == nil || g.ExpiresAt.After(now) {
				row.Active++
			}
		case statusRequested:
			row.Waiting++
		}

		if g.RequestedAt != nil && p.contains(*g.RequestedAt) {
			row.Requested++
		}
		if g.DecidedAt == nil || g.RequestedAt == nil || g.DecidedAt.Before(*g.RequestedAt) || !p.contains(*g.DecidedAt) {
			continue
		}
		switch g.Status {
		case statusActive:
			row.Approved++
		case "rejected":
			row.Rejected++
		default:
			continue
		}
		hours[g.PassID] = append(hours[g.PassID], g.DecidedAt.Sub(*g.RequestedAt).Hours())
	}

	out := make([]PassSummary, len(passes))
	for i, pass := range passes {
		out[i] = *rows[pass.ID]
		out[i].MedianHours = median(hours[pass.ID])
	}
	return out
}

func summariseFeedback(feedback []analytics.Case, p period) []FeedbackSummary {
	rows := map[string]*FeedbackSummary{}
	for _, c := range feedback {
		if !p.contains(c.CreatedAt) {
			continue
		}
		if rows[c.Kind] == nil {
			rows[c.Kind] = &FeedbackSummary{Category: c.Kind, Statuses: map[string]int{}}
		}
		rows[c.Kind].Total++
		rows[c.Kind].Statuses[c.Status]++
	}

	out := make([]FeedbackSummary, 0, len(rows))
	for _, row := range rows {
		out = append(out, *row)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Total != out[j].Total {
			return out[i].Total > out[j].Total
		}
		return out[i].Category < out[j].Category
	})
	return out
}

func (s *Service) team(ctx context.Context, reports []analytics.Case, p period) ([]Helper, error) {
	from, until := p.bounds()
	actions, err := s.repo.ActionsBy(ctx, from, until)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	rows := map[xid.ID]*Helper{}
	row := func(id xid.ID) *Helper {
		if rows[id] == nil {
			rows[id] = &Helper{Key: id.String()}
		}
		return rows[id]
	}
	for id, n := range actions {
		row(id).Actions = n
	}
	for _, c := range reports {
		if c.HandledBy != nil && c.Status == statusResolved && p.contains(c.UpdatedAt) {
			row(*c.HandledBy).Reports++
		}
	}

	ids := make([]xid.ID, 0, len(rows))
	for id := range rows {
		ids = append(ids, id)
	}
	names, err := s.repo.MemberNames(ctx, ids)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make([]Helper, 0, len(rows))
	for id, h := range rows {
		h.Name = names[id]
		out = append(out, *h)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i].Actions+out[i].Reports, out[j].Actions+out[j].Reports
		if a != b {
			return a > b
		}
		return out[i].Key < out[j].Key
	})
	return out[:min(len(out), listLimit)], nil
}

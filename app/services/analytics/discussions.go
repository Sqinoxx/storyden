package analytics

import (
	"context"
	"math"
	"sort"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/analytics"
)

const (
	// quickAnswer is how soon an answer still helps with most questions.
	quickAnswer = 24 * time.Hour

	// shareAuthors is how many authors it takes to speak of the busiest tenth.
	shareAuthors = 10
)

type AnswerFigures struct {
	Threads     int
	Answered    int
	Quick       int
	MedianHours *float64
}

type AuthorFigures struct {
	Posts    int
	Authors  int
	First    int
	TopShare *float64
}

type DiscussionThread struct {
	Key         string
	Title       string
	Path        string
	CreatedAt   time.Time
	Views       int64
	Replies     int
	AnswerHours *float64
}

type Topic struct {
	Key           string
	Label         string
	Path          string
	Threads       int
	Replies       int
	Authors       int
	PreviousPosts *int
}

type DiscussionReport struct {
	From            string
	To              string
	ViewsSince      string
	Answers         AnswerFigures
	PreviousAnswers *AnswerFigures
	Authors         AuthorFigures
	Unanswered      []DiscussionThread
	UnansweredCount int
	Popular         []DiscussionThread
	Categories      []Topic
	Tags            []Topic
}

// Discussions tells whether questions get answered and which topics are on the
// rise.
func (s *Service) Discussions(ctx context.Context, q ReportQuery, now time.Time) (*DiscussionReport, error) {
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
	views, err := s.repo.SumByKey(ctx, analytics.KindPageView, "thread", p.days[0], p.days[len(p.days)-1])
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := discussionReport(threads, newPeople(rows), views, p, isComparable(p.previous, first[originHistory]))
	out.ViewsSince = first[originUsage]

	if out.Unanswered, err = s.nameThreads(ctx, out.Unanswered, q.Everything); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	if out.Popular, err = s.nameThreads(ctx, out.Popular, q.Everything); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	keys := make([]string, len(out.Categories))
	for i, c := range out.Categories {
		keys[i] = c.Key
	}
	labels, err := s.repo.Labels(ctx, "category", keys, q.Everything)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	for i, c := range out.Categories {
		out.Categories[i].Label, out.Categories[i].Path = labels[c.Key].Name, labels[c.Key].Path
	}
	return out, nil
}

// nameThreads fills a list up to its limit with those threads that may be named.
func (s *Service) nameThreads(ctx context.Context, rows []DiscussionThread, everything bool) ([]DiscussionThread, error) {
	out := []DiscussionThread{}
	for start := 0; start < len(rows) && len(out) < listLimit; start += labelBatch {
		batch := rows[start:min(start+labelBatch, len(rows))]
		keys := make([]string, len(batch))
		for i, row := range batch {
			keys[i] = row.Key
		}
		labels, err := s.repo.Labels(ctx, "thread", keys, everything)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		for _, row := range batch {
			if label, ok := labels[row.Key]; ok && len(out) < listLimit {
				row.Title, row.Path = label.Name, label.Path
				out = append(out, row)
			}
		}
	}
	return out, nil
}

func (p period) before() period { return period{days: p.previous} }

func discussionReport(threads []analytics.Thread, ppl people, views map[string]analytics.CounterValue, p period, compared bool) *DiscussionReport {
	// Nobody waits for an answer from a bot or from themselves.
	firstAnswer := func(t analytics.Thread) *float64 {
		for _, a := range t.Answers {
			if a.AuthorID != t.AuthorID && !ppl[a.AuthorID].bot {
				hours := max(0, a.At.Sub(t.CreatedAt).Hours())
				return &hours
			}
		}
		return nil
	}
	answers := func(p period) AnswerFigures {
		out := AnswerFigures{}
		var hours []float64
		for _, t := range threads {
			if !p.contains(t.CreatedAt) {
				continue
			}
			out.Threads++
			if h := firstAnswer(t); h != nil {
				out.Answered++
				hours = append(hours, *h)
				if *h <= quickAnswer.Hours() {
					out.Quick++
				}
			}
		}
		out.MedianHours = median(hours)
		return out
	}

	out := &DiscussionReport{
		From: p.days[0], To: p.days[len(p.days)-1],
		Answers: answers(p), Authors: authorFigures(threads, ppl, p),
	}
	if compared {
		previous := answers(p.before())
		out.PreviousAnswers = &previous
	}

	for _, t := range threads {
		row := DiscussionThread{
			Key: t.ID.String(), CreatedAt: t.CreatedAt, Views: views[t.ID.String()].Count,
			Replies: len(t.Answers), AnswerHours: firstAnswer(t),
		}
		if row.Views > 0 {
			out.Popular = append(out.Popular, row)
		}
		if row.AnswerHours == nil && p.contains(t.CreatedAt) {
			out.Unanswered = append(out.Unanswered, row)
		}
	}
	out.UnansweredCount = len(out.Unanswered)
	for _, list := range [][]DiscussionThread{out.Popular, out.Unanswered} {
		sort.Slice(list, func(i, j int) bool {
			if list[i].Views != list[j].Views {
				return list[i].Views > list[j].Views
			}
			return list[i].CreatedAt.After(list[j].CreatedAt)
		})
	}

	out.Categories = topics(threads, p, compared, func(t analytics.Thread) []string {
		if t.CategoryID == "" {
			return nil
		}
		return []string{t.CategoryID}
	})
	out.Tags = topics(threads, p, compared, func(t analytics.Thread) []string { return t.Tags })
	for i, t := range out.Tags {
		out.Tags[i].Label = t.Key
	}
	return out
}

func authorFigures(threads []analytics.Thread, ppl people, p period) AuthorFigures {
	out := AuthorFigures{}
	counts := []int{}
	for id, posts := range postsBy(threads) {
		if v, known := ppl[id]; !known || v.bot {
			continue
		}
		n := 0
		for _, at := range posts {
			if p.contains(at) {
				n++
			}
		}
		if n == 0 {
			continue
		}
		counts = append(counts, n)
		out.Posts += n
		if p.contains(posts[0]) {
			out.First++
		}
	}

	out.Authors = len(counts)
	if out.Authors >= shareAuthors {
		sort.Sort(sort.Reverse(sort.IntSlice(counts)))
		top := 0
		for _, n := range counts[:int(math.Ceil(float64(len(counts))/10))] {
			top += n
		}
		share := float64(top) / float64(out.Posts)
		out.TopShare = &share
	}
	return out
}

func topics(threads []analytics.Thread, p period, compared bool, keysOf func(analytics.Thread) []string) []Topic {
	type figures struct {
		Topic
		authors map[xid.ID]bool
		before  int
	}
	rows := map[string]*figures{}
	previous := p.before()

	for _, t := range threads {
		for _, key := range keysOf(t) {
			row := rows[key]
			if row == nil {
				row = &figures{Topic: Topic{Key: key}, authors: map[xid.ID]bool{}}
				rows[key] = row
			}
			count := func(at time.Time, author xid.ID, into *int) {
				if p.contains(at) {
					*into++
					row.authors[author] = true
				} else if compared && previous.contains(at) {
					row.before++
				}
			}
			count(t.CreatedAt, t.AuthorID, &row.Threads)
			for _, a := range t.Answers {
				count(a.At, a.AuthorID, &row.Replies)
			}
		}
	}

	out := []Topic{}
	for _, row := range rows {
		if row.Threads+row.Replies+row.before == 0 {
			continue
		}
		row.Authors = len(row.authors)
		if compared {
			row.PreviousPosts = &row.before
		}
		out = append(out, row.Topic)
	}
	sort.Slice(out, func(i, j int) bool {
		if a, b := out[i].Threads+out[i].Replies, out[j].Threads+out[j].Replies; a != b {
			return a > b
		}
		return out[i].Key < out[j].Key
	})
	return out[:min(len(out), listLimit)]
}

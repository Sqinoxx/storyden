package analytics

import (
	"testing"
	"time"

	"github.com/rs/xid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Southclaws/storyden/app/resources/analytics"
)

func TestSemesterComparisonLinesUp(t *testing.T) {
	from, _ := parseDay("2026-10-01")
	to, _ := parseDay("2026-10-10")
	p := newPeriod(from, to, CompareSemester)
	assert.Equal(t, "2026-04-01", p.previous[0])
	assert.Equal(t, "2026-04-10", p.previous[len(p.previous)-1])
}

func TestMemberReport(t *testing.T) {
	now, p := sectionPeriod()
	day := func(s string) time.Time {
		at, err := time.ParseInLocation("2006-01-02 15:04", s, analytics.Location)
		require.NoError(t, err)
		return at
	}

	regular, reader, gone, bot, deleted := xid.New(), xid.New(), xid.New(), xid.New(), xid.New()
	facts := func() memberFacts {
		return memberFacts{
			since: "2026-05-15",
			people: people{
				regular: {createdAt: day("2026-06-05 10:00")},
				reader:  {createdAt: day("2026-06-06 10:00")},
				gone:    {createdAt: day("2026-03-02 10:00")},
				bot:     {createdAt: day("2026-06-05 10:00"), bot: true},
				deleted: {createdAt: day("2026-06-05 10:00"), deleted: true},
			},
			present: []analytics.Presence{
				{AccountID: regular, Day: "2026-06-05"}, {AccountID: regular, Day: "2026-06-29"},
				{AccountID: reader, Day: "2026-06-06"},
				{AccountID: gone, Day: "2026-05-20"},
				{AccountID: bot, Day: "2026-06-20"},
			},
			posts: map[xid.ID][]time.Time{
				regular: {day("2026-06-05 14:00"), day("2026-06-06 10:00"), day("2026-06-07 10:00"), day("2026-06-08 10:00"), day("2026-06-09 10:00")},
				gone:    {day("2026-04-01 10:00"), day("2026-04-02 10:00"), day("2026-04-03 10:00")},
			},
			logins: map[xid.ID]time.Time{reader: day("2026-06-20 10:00")},
		}
	}

	r := memberReport(facts(), p, now, true)
	assert.Equal(t, 2, r.Path.Joined, "bots and deleted accounts never joined")
	assert.Equal(t, 1, *r.Path.Returned, "only a later day counts as coming back")
	assert.Equal(t, []int{1, 1}, []int{r.Path.Wrote, r.Path.Regular})
	assert.InDelta(t, 4, *r.Path.MedianHours, 0.001)

	require.Len(t, r.Cohorts, 2)
	march := r.Cohorts[0]
	assert.Equal(t, "2026-03", march.Month)
	require.Len(t, march.Months, 3)
	assert.Nil(t, march.Months[0].Present, "nobody was counted in April")
	assert.Equal(t, 1, march.Months[0].Wrote)
	assert.Equal(t, 1, *march.Months[1].Present)
	assert.True(t, march.Months[1].Partial, "counting started in the middle of May")
	assert.Equal(t, 0, *march.Months[2].Present)
	assert.False(t, march.Months[2].Partial, "the period ends with the last day of June")
	assert.Empty(t, r.Cohorts[1].Months, "nothing can be said about the month of joining")

	assert.Equal(t, LastSigns{Week: 1, Month: 1, Quarter: 1}, r.LastSigns)
	require.Len(t, r.Missed, 1)
	assert.Equal(t, gone.String(), r.Missed[0].Key)
	require.Len(t, r.Semesters, 1)
	assert.Equal(t, []int{3, 2, 1}, []int{r.Semesters[0].Members, *r.Semesters[0].Active, *r.Semesters[0].Writers})

	r = memberReport(facts(), p, now, false)
	assert.Nil(t, r.Missed)
	assert.Empty(t, r.Cohorts[0].Months, "one person is no group")
	assert.Nil(t, r.Semesters[0].Active)
}

func TestDiscussionReport(t *testing.T) {
	now, _ := sectionPeriod()
	p := newPeriod(startOfDay(now).AddDate(0, 0, -6), startOfDay(now), ComparePrevious)
	at := func(days, hours int) time.Time { return now.AddDate(0, 0, -days).Add(time.Duration(hours) * time.Hour) }
	asker, helper, bot := xid.New(), xid.New(), xid.New()
	ppl := people{asker: {}, helper: {}, bot: {bot: true}}

	quick := analytics.Thread{ID: xid.New(), AuthorID: asker, CategoryID: "a", CreatedAt: at(3, 0), Tags: []string{"physikum"}, Answers: []analytics.Answer{
		{AuthorID: asker, At: at(3, 1)}, {AuthorID: bot, At: at(3, 2)}, {AuthorID: helper, At: at(3, 4)},
	}}
	alone := analytics.Thread{ID: xid.New(), AuthorID: asker, CategoryID: "a", CreatedAt: at(2, 0), Answers: []analytics.Answer{{AuthorID: asker, At: at(2, 1)}}}
	old := analytics.Thread{ID: xid.New(), AuthorID: helper, CategoryID: "b", CreatedAt: at(9, 0), Answers: []analytics.Answer{{AuthorID: asker, At: at(7, 0)}}}
	views := map[string]analytics.CounterValue{old.ID.String(): {Count: 40}, alone.ID.String(): {Count: 5}}

	r := discussionReport([]analytics.Thread{quick, alone, old}, ppl, views, p, true)
	assert.Equal(t, []int{2, 1, 1}, []int{r.Answers.Threads, r.Answers.Answered, r.Answers.Quick})
	assert.InDelta(t, 4, *r.Answers.MedianHours, 0.001, "own replies and bots are no answer")
	assert.Equal(t, []int{1, 1, 0}, []int{r.PreviousAnswers.Threads, r.PreviousAnswers.Answered, r.PreviousAnswers.Quick})

	assert.Equal(t, 1, r.UnansweredCount)
	assert.Equal(t, alone.ID.String(), r.Unanswered[0].Key)
	assert.Equal(t, old.ID.String(), r.Popular[0].Key, "older threads may still be read")
	assert.Len(t, r.Popular, 2)

	require.Len(t, r.Categories, 2)
	assert.Equal(t, "a", r.Categories[0].Key)
	assert.Equal(t, []int{2, 4, 0}, []int{r.Categories[0].Threads, r.Categories[0].Replies, *r.Categories[0].PreviousPosts})
	assert.Equal(t, 2, *r.Categories[1].PreviousPosts)
	assert.Equal(t, "physikum", r.Tags[0].Label)

	assert.Equal(t, []int{5, 2, 0}, []int{r.Authors.Posts, r.Authors.Authors, r.Authors.First})
	assert.Nil(t, r.Authors.TopShare, "two authors have no busiest tenth")
}

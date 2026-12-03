package exam_protocol

import (
	"testing"
	"time"

	"github.com/Southclaws/opt"
	"github.com/rs/xid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Southclaws/storyden/app/resources/account"
)

func acc() account.AccountID { return account.AccountID(xid.New()) }

func set(ids ...account.AccountID) AccountSet {
	s := AccountSet{}
	for _, id := range ids {
		s[id] = struct{}{}
	}
	return s
}

func TestResolveParticipantsOpen(t *testing.T) {
	live, author, included, excluded, liveExcluded := acc(), acc(), acc(), acc(), acc()

	got := ResolveParticipants(ParticipationInput{
		Live:    set(live, liveExcluded),
		Authors: set(author, live),
		Members: map[account.AccountID]Member{
			included:     {AccountID: included, Inclusion: InclusionIncluded},
			excluded:     {AccountID: excluded, Inclusion: InclusionExcluded},
			liveExcluded: {AccountID: liveExcluded, Inclusion: InclusionExcluded},
		},
	})

	assert.Equal(t, map[account.AccountID]Source{
		live:     SourceAccess,
		author:   SourceAuthor,
		included: SourceIncluded,
	}, got)
}

func TestResolveParticipantsClosed(t *testing.T) {
	frozen, live, included, frozenExcluded := acc(), acc(), acc(), acc()

	got := ResolveParticipants(ParticipationInput{
		Closed: true,
		Live:   set(live),
		Members: map[account.AccountID]Member{
			frozen:         {AccountID: frozen, Frozen: true},
			included:       {AccountID: included, Inclusion: InclusionIncluded},
			frozenExcluded: {AccountID: frozenExcluded, Frozen: true, Inclusion: InclusionExcluded},
		},
	})

	assert.Equal(t, map[account.AccountID]Source{
		frozen:   SourceFrozen,
		included: SourceIncluded,
	}, got)
}

func TestComputeCompletion(t *testing.T) {
	subjects := []Subject{{ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "d"}}
	protocols := []*Protocol{
		{SubjectID: "a", SubmittedAt: opt.New(time.Now())},
		{SubjectID: "b"},
		{SubjectID: "c", SubmittedAt: opt.New(time.Now())},
	}

	c := ComputeCompletion(subjects, protocols, Member{ExemptSubjects: []string{"c", "d"}})

	assert.Equal(t, 3, c.Done)
	assert.Equal(t, 4, c.Total)
	assert.False(t, c.Complete())
	assert.Equal(t, SubjectStatusSubmitted, c.Statuses["a"])
	assert.Equal(t, SubjectStatusDraft, c.Statuses["b"])
	assert.Equal(t, SubjectStatusSubmitted, c.Statuses["c"])
	assert.Equal(t, SubjectStatusExempt, c.Statuses["d"])

	c = ComputeCompletion(subjects, protocols, Member{ExemptSubjects: []string{"b", "d"}})
	assert.True(t, c.Complete())
}

func TestNormalize(t *testing.T) {
	decomposed := "Prüfer"

	c := Normalize(Content{
		Examiner: "  Dr.   " + decomposed + " \n",
		Answers: map[string]Answer{
			"atmosphere":      {Values: []string{"Ruhig", "Angenehm", "Ruhig"}, Other: "  nett "},
			"grading":         {},
			"examiner_quirks": {Text: " a\r\nb "},
			"general_advice":  {Text: "   "},
		},
	})

	assert.Equal(t, "Dr. Prüfer", c.Examiner)
	assert.Equal(t, []string{"Angenehm", "Ruhig"}, c.Answers["atmosphere"].Values)
	assert.Equal(t, "nett", c.Answers["atmosphere"].Other)
	assert.Equal(t, "a\nb", c.Answers["examiner_quirks"].Text)
	assert.NotContains(t, c.Answers, "grading")
	assert.NotContains(t, c.Answers, "general_advice")
}

func TestCheck(t *testing.T) {
	require.NoError(t, Check(Content{Answers: map[string]Answer{"grading": {Values: []string{"Gerecht"}}}}))
	assert.Error(t, Check(Content{Answers: map[string]Answer{"grading": {Values: []string{"Super"}}}}))
	assert.Error(t, Check(Content{Answers: map[string]Answer{"unknown": {Text: "x"}}}))
	assert.Error(t, Check(Content{Answers: map[string]Answer{FieldExaminer: {Text: "x"}}}))
	assert.Error(t, Check(Content{Grade: opt.New(6)}))
	assert.Error(t, Check(Content{Grade: opt.New(0)}))
}

func TestMissingAndFormat(t *testing.T) {
	all := func(string) bool { return true }

	c := Content{
		Examiner: "Koch",
		Grade:    opt.New(2),
		Answers: map[string]Answer{
			"atmosphere": {Values: []string{"Angenehm"}, Other: "Er versucht mit Witzen aufzulockern"},
			"questions":  {Text: "1) Milz"},
		},
	}

	missing := Missing(c, all)
	ids := []string{}
	for _, f := range missing {
		ids = append(ids, f.ID)
	}
	assert.ElementsMatch(t, []string{"question_sharing", "examiner_style", "question_difficulty", "grading", "examiner_quirks", "general_advice", "study_tips"}, ids)

	assert.Empty(t, Missing(c, func(id string) bool {
		f, _ := FieldByID(id)
		return f.ID == FieldExaminer || f.ID == FieldGrade || f.ID == "questions" || f.ID == "atmosphere"
	}))

	atmosphere, _ := FieldByID("atmosphere")
	grade, _ := FieldByID(FieldGrade)
	assert.Equal(t, "Angenehm, Er versucht mit Witzen aufzulockern", FormatValue(c, atmosphere))
	assert.Equal(t, "2", FormatValue(c, grade))
}

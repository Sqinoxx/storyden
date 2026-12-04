package exam_protocol

import (
	"slices"
	"time"

	"github.com/Southclaws/opt"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/internal/ent"
	"github.com/Southclaws/storyden/internal/ent/schema"
)

//go:generate go run -mod=mod github.com/Southclaws/enumerator

type subjectStatusEnum string

const (
	subjectStatusOpen      subjectStatusEnum = "open"
	subjectStatusDraft     subjectStatusEnum = "draft"
	subjectStatusSubmitted subjectStatusEnum = "submitted"
	subjectStatusExempt    subjectStatusEnum = "exempt"
)

type inclusionEnum string

const (
	inclusionAuto     inclusionEnum = "auto"
	inclusionIncluded inclusionEnum = "included"
	inclusionExcluded inclusionEnum = "excluded"
)

type sourceEnum string

const (
	sourceAccess   sourceEnum = "access"
	sourceIncluded sourceEnum = "included"
	sourceAuthor   sourceEnum = "author"
	sourceFrozen   sourceEnum = "frozen"
)

type SurveyID xid.ID

func (i SurveyID) String() string { return xid.ID(i).String() }

type Subject struct {
	ID   string
	Name string
}

type Survey struct {
	ID             SurveyID
	Title          string
	Footer         string
	Subjects       []Subject
	CategoryID     xid.ID
	ThreadID       opt.Optional[xid.ID]
	CreatedBy      account.AccountID
	ClosedAt       opt.Optional[time.Time]
	ClosedBy       opt.Optional[account.AccountID]
	LastRemindedAt opt.Optional[time.Time]
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (s *Survey) IsClosed() bool { return s.ClosedAt.Ok() }

func (s *Survey) HasSubject(id string) bool {
	return slices.ContainsFunc(s.Subjects, func(sub Subject) bool { return sub.ID == id })
}

func (s *Survey) SubjectIDs() []string {
	ids := make([]string, len(s.Subjects))
	for i, sub := range s.Subjects {
		ids[i] = sub.ID
	}
	return ids
}

type Answer struct {
	Values []string
	Other  string
	Text   string
}

type Content struct {
	Examiner string
	Answers  map[string]Answer
	Grade    opt.Optional[int]
}

type Protocol struct {
	ID          xid.ID
	SurveyID    SurveyID
	AccountID   opt.Optional[account.AccountID]
	SubjectID   string
	Content     Content
	SubmittedAt opt.Optional[time.Time]
	Revision    int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (p *Protocol) Status() SubjectStatus {
	if p.SubmittedAt.Ok() {
		return SubjectStatusSubmitted
	}
	return SubjectStatusDraft
}

type Member struct {
	AccountID         account.AccountID
	Inclusion         Inclusion
	Frozen            bool
	ExemptSubjects    []string
	DepositRefundedAt opt.Optional[time.Time]
	DepositRefundedBy opt.Optional[account.AccountID]
	FirstName         opt.Optional[string]
}

func (m Member) IsExempt(subjectID string) bool {
	return slices.Contains(m.ExemptSubjects, subjectID)
}

func MapSurvey(in *ent.ExamSurvey) *Survey {
	subjects := make([]Subject, len(in.Subjects))
	for i, s := range in.Subjects {
		subjects[i] = Subject{ID: s.ID, Name: s.Name}
	}

	return &Survey{
		ID:             SurveyID(in.ID),
		Title:          in.Title,
		Footer:         in.Footer,
		Subjects:       subjects,
		CategoryID:     in.CategoryID,
		ThreadID:       opt.NewPtr(in.ThreadID),
		CreatedBy:      account.AccountID(in.CreatedBy),
		ClosedAt:       opt.NewPtr(in.ClosedAt),
		ClosedBy:       opt.Map(opt.NewPtr(in.ClosedBy), func(id xid.ID) account.AccountID { return account.AccountID(id) }),
		LastRemindedAt: opt.NewPtr(in.LastRemindedAt),
		CreatedAt:      in.CreatedAt,
		UpdatedAt:      in.UpdatedAt,
	}
}

func SubjectsToSchema(in []Subject) []schema.ExamSubject {
	out := make([]schema.ExamSubject, len(in))
	for i, s := range in {
		out[i] = schema.ExamSubject{ID: s.ID, Name: s.Name}
	}
	return out
}

func AnswersToSchema(in map[string]Answer) map[string]schema.ExamAnswer {
	out := make(map[string]schema.ExamAnswer, len(in))
	for k, a := range in {
		out[k] = schema.ExamAnswer{Values: a.Values, Other: a.Other, Text: a.Text}
	}
	return out
}

func MapProtocol(in *ent.ExamProtocol) *Protocol {
	answers := make(map[string]Answer, len(in.Answers))
	for k, a := range in.Answers {
		answers[k] = Answer{Values: a.Values, Other: a.Other, Text: a.Text}
	}

	return &Protocol{
		ID:        in.ID,
		SurveyID:  SurveyID(in.SurveyID),
		AccountID: opt.Map(opt.NewPtr(in.AccountID), func(id xid.ID) account.AccountID { return account.AccountID(id) }),
		SubjectID: in.SubjectID,
		Content: Content{
			Examiner: in.Examiner,
			Answers:  answers,
			Grade:    opt.NewPtr(in.Grade),
		},
		SubmittedAt: opt.NewPtr(in.SubmittedAt),
		Revision:    in.Revision,
		CreatedAt:   in.CreatedAt,
		UpdatedAt:   in.UpdatedAt,
	}
}

func MapMember(in *ent.ExamSurveyMember) (Member, error) {
	inclusion, err := NewInclusion(in.Inclusion.String())
	if err != nil {
		return Member{}, err
	}

	return Member{
		AccountID:         account.AccountID(in.AccountID),
		Inclusion:         inclusion,
		Frozen:            in.Frozen,
		ExemptSubjects:    in.ExemptSubjects,
		DepositRefundedAt: opt.NewPtr(in.DepositRefundedAt),
		DepositRefundedBy: opt.Map(opt.NewPtr(in.DepositRefundedBy), func(id xid.ID) account.AccountID { return account.AccountID(id) }),
		FirstName:         opt.NewPtr(in.FirstName),
	}, nil
}

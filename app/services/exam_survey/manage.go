package exam_survey

import (
	"context"
	"slices"
	"sort"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/fmsg"
	"github.com/Southclaws/fault/ftag"
	"github.com/Southclaws/opt"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/account/notification"
	"github.com/Southclaws/storyden/app/resources/exam_protocol"
	"github.com/Southclaws/storyden/app/resources/exam_protocol/exam_protocol_repo"
	"github.com/Southclaws/storyden/app/resources/profile"
)

type Participant struct {
	Profile           profile.Ref
	Subjects          []exam_protocol.Subject
	Source            exam_protocol.Source
	Completion        exam_protocol.Completion
	ExemptSubjects    []string
	DepositRefundedAt opt.Optional[time.Time]
	DepositRefundedBy opt.Optional[profile.Ref]
	FirstName         opt.Optional[string]
	Protocols         []*ProtocolView
}

type ParticipantList struct {
	Participants []*Participant
	Excluded     []profile.Ref
}

func (m *Manager) managed(ctx context.Context, id exam_protocol.SurveyID) (*exam_protocol.Survey, account.AccountID, error) {
	managerID, err := requireManage(ctx)
	if err != nil {
		return nil, account.AccountID{}, err
	}

	s, err := m.repo.GetSurvey(ctx, id)
	if err != nil {
		return nil, account.AccountID{}, fault.Wrap(err, fctx.With(ctx))
	}

	return s, managerID, nil
}

func groupByAccount(ps []*exam_protocol.Protocol) map[account.AccountID][]*exam_protocol.Protocol {
	out := map[account.AccountID][]*exam_protocol.Protocol{}
	for _, p := range ps {
		if a, ok := p.AccountID.Get(); ok {
			out[a] = append(out[a], p)
		}
	}
	return out
}

func (m *Manager) Participants(ctx context.Context, id exam_protocol.SurveyID) (*ParticipantList, error) {
	s, _, err := m.managed(ctx, id)
	if err != nil {
		return nil, err
	}

	state, err := m.participants(ctx, s)
	if err != nil {
		return nil, err
	}

	protocols, err := m.repo.ListProtocols(ctx, s.ID)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	byAccount := groupByAccount(protocols)

	ids := []account.AccountID{}
	for aid := range state.sources {
		ids = append(ids, aid)
	}
	for aid, mem := range state.members {
		if mem.Inclusion == exam_protocol.InclusionExcluded {
			ids = append(ids, aid)
		}
		if by, ok := mem.DepositRefundedBy.Get(); ok {
			ids = append(ids, by)
		}
	}

	profiles, err := m.repo.Profiles(ctx, ids)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := &ParticipantList{Participants: []*Participant{}, Excluded: []profile.Ref{}}
	for aid, source := range state.sources {
		pr, ok := profiles[aid]
		if !ok {
			continue
		}
		p := buildParticipant(s, pr, source, state.members[aid], byAccount[aid], profiles)
		p.FirstName = state.firstName(aid)
		out.Participants = append(out.Participants, p)
	}
	for aid, mem := range state.members {
		if mem.Inclusion != exam_protocol.InclusionExcluded {
			continue
		}
		if pr, ok := profiles[aid]; ok {
			out.Excluded = append(out.Excluded, pr)
		}
	}

	col := collate.New(language.German, collate.IgnoreCase)
	name := func(p profile.Ref) string {
		if p.Name != "" {
			return p.Name
		}
		return p.Handle
	}
	sort.SliceStable(out.Participants, func(i, j int) bool {
		return col.CompareString(name(out.Participants[i].Profile), name(out.Participants[j].Profile)) < 0
	})
	sort.SliceStable(out.Excluded, func(i, j int) bool {
		return col.CompareString(name(out.Excluded[i]), name(out.Excluded[j])) < 0
	})

	return out, nil
}

func buildParticipant(
	s *exam_protocol.Survey,
	pr profile.Ref,
	source exam_protocol.Source,
	member exam_protocol.Member,
	protocols []*exam_protocol.Protocol,
	profiles map[account.AccountID]profile.Ref,
) *Participant {
	p := &Participant{
		Profile:           pr,
		Subjects:          s.Subjects,
		Source:            source,
		Completion:        exam_protocol.ComputeCompletion(s.Subjects, protocols, member),
		ExemptSubjects:    append([]string{}, member.ExemptSubjects...),
		DepositRefundedAt: member.DepositRefundedAt,
	}
	if by, ok := member.DepositRefundedBy.Get(); ok {
		if ref, ok := profiles[by]; ok {
			p.DepositRefundedBy = opt.New(ref)
		}
	}
	return p
}

func (m *Manager) Participant(ctx context.Context, id exam_protocol.SurveyID, handle string) (*Participant, error) {
	s, _, err := m.managed(ctx, id)
	if err != nil {
		return nil, err
	}

	accountID, err := m.lookup(ctx, handle)
	if err != nil {
		return nil, err
	}

	return m.participant(ctx, s, accountID, true)
}

func (m *Manager) participant(ctx context.Context, s *exam_protocol.Survey, accountID account.AccountID, requireMembership bool) (*Participant, error) {
	member, err := m.repo.GetMember(ctx, s.ID, accountID)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	protocols, err := m.repo.ListOwnProtocols(ctx, s.ID, accountID)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	isParticipant, err := m.isParticipant(ctx, s, accountID)
	if err != nil {
		return nil, err
	}

	if requireMembership && !isParticipant && len(protocols) == 0 {
		return nil, fault.Wrap(ErrUnknownMember, fctx.With(ctx),
			fmsg.WithDesc("not a participant", "Dieses Mitglied nimmt nicht an der Umfrage teil."))
	}

	ids := []account.AccountID{accountID}
	if by, ok := member.DepositRefundedBy.Get(); ok {
		ids = append(ids, by)
	}
	profiles, err := m.repo.Profiles(ctx, ids)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	pr, ok := profiles[accountID]
	if !ok {
		return nil, fault.Wrap(ErrUnknownMember, fctx.With(ctx))
	}

	source := exam_protocol.SourceAccess
	switch {
	case member.Inclusion == exam_protocol.InclusionIncluded:
		source = exam_protocol.SourceIncluded
	case s.IsClosed() && member.Frozen:
		source = exam_protocol.SourceFrozen
	}

	p := buildParticipant(s, pr, source, member, protocols, profiles)

	names, err := m.accessNames(ctx, s)
	if err != nil {
		return nil, err
	}
	p.FirstName = firstNameOf(accountID, member, names)

	required, err := m.requiredFn(ctx)
	if err != nil {
		return nil, err
	}

	order := map[string]int{}
	for i, sub := range s.Subjects {
		order[sub.ID] = i
	}
	sort.SliceStable(protocols, func(i, j int) bool { return order[protocols[i].SubjectID] < order[protocols[j].SubjectID] })

	p.Protocols = []*ProtocolView{}
	for _, pr := range protocols {
		p.Protocols = append(p.Protocols, newProtocolView(pr, required))
	}

	return p, nil
}

func (m *Manager) Include(ctx context.Context, id exam_protocol.SurveyID, handle string) (*Participant, error) {
	s, _, err := m.managed(ctx, id)
	if err != nil {
		return nil, err
	}

	accountID, err := m.lookup(ctx, handle)
	if err != nil {
		return nil, err
	}

	if _, err := m.repo.UpsertMember(ctx, s.ID, accountID, exam_protocol_repo.WithInclusion(exam_protocol.InclusionIncluded)); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return m.participant(ctx, s, accountID, false)
}

func (m *Manager) Exclude(ctx context.Context, id exam_protocol.SurveyID, handle string) error {
	s, _, err := m.managed(ctx, id)
	if err != nil {
		return err
	}

	accountID, err := m.lookup(ctx, handle)
	if err != nil {
		return err
	}

	if _, err := m.repo.UpsertMember(ctx, s.ID, accountID, exam_protocol_repo.WithInclusion(exam_protocol.InclusionExcluded)); err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	return nil
}

type MemberParams struct {
	ExemptSubjects  opt.Optional[[]string]
	DepositRefunded opt.Optional[bool]
}

func (m *Manager) UpdateMember(ctx context.Context, id exam_protocol.SurveyID, handle string, p MemberParams) (*Participant, error) {
	s, managerID, err := m.managed(ctx, id)
	if err != nil {
		return nil, err
	}

	accountID, err := m.lookup(ctx, handle)
	if err != nil {
		return nil, err
	}

	current, err := m.repo.GetMember(ctx, s.ID, accountID)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	opts := []exam_protocol_repo.MemberOption{}

	if exempt, ok := p.ExemptSubjects.Get(); ok {
		clean := []string{}
		for _, sid := range exempt {
			if !s.HasSubject(sid) {
				return nil, fault.Wrap(fault.New("unknown subject"), fctx.With(ctx), ftag.With(ftag.InvalidArgument),
					fmsg.WithDesc("unknown subject", "Dieses Fach gehört nicht zur Umfrage."))
			}
			if !slices.Contains(clean, sid) {
				clean = append(clean, sid)
			}
		}
		opts = append(opts, exam_protocol_repo.WithExemptSubjects(clean))
	}

	if refunded, ok := p.DepositRefunded.Get(); ok {
		switch {
		case refunded && !current.DepositRefundedAt.Ok():
			opts = append(opts, exam_protocol_repo.WithDepositRefunded(opt.New(time.Now()), opt.New(managerID)))
		case !refunded:
			opts = append(opts, exam_protocol_repo.WithDepositRefunded(opt.NewEmpty[time.Time](), opt.NewEmpty[account.AccountID]()))
		}
	}

	if len(opts) > 0 {
		if _, err := m.repo.UpsertMember(ctx, s.ID, accountID, opts...); err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
	}

	return m.participant(ctx, s, accountID, false)
}

func (m *Manager) Remind(ctx context.Context, id exam_protocol.SurveyID) (int, error) {
	s, managerID, err := m.managed(ctx, id)
	if err != nil {
		return 0, err
	}

	if s.IsClosed() {
		return 0, fault.Wrap(ErrClosed, fctx.With(ctx),
			fmsg.WithDesc("closed", "Die Umfrage ist geschlossen."))
	}

	now := time.Now()
	if last, ok := s.LastRemindedAt.Get(); ok && now.Sub(last) < ReminderInterval {
		return 0, fault.Wrap(fault.New("reminded recently"), fctx.With(ctx), ftag.With(ftag.AlreadyExists),
			fmsg.WithDesc("too soon", "Es wurde gerade erst erinnert. Bitte warte ein paar Minuten."))
	}

	state, err := m.participants(ctx, s)
	if err != nil {
		return 0, err
	}

	protocols, err := m.repo.ListProtocols(ctx, s.ID)
	if err != nil {
		return 0, fault.Wrap(err, fctx.With(ctx))
	}
	byAccount := groupByAccount(protocols)

	if _, err := m.repo.UpdateSurvey(ctx, s.ID, exam_protocol_repo.WithLastReminded(now)); err != nil {
		return 0, fault.Wrap(err, fctx.With(ctx))
	}

	sent := 0
	for aid := range state.sources {
		if exam_protocol.ComputeCompletion(s.Subjects, byAccount[aid], state.members[aid]).Complete() {
			continue
		}
		if err := m.notifier.Send(ctx, aid, opt.New(managerID), notification.EventExamProtocolReminder, nil); err != nil {
			return sent, fault.Wrap(err, fctx.With(ctx))
		}
		sent++
	}

	return sent, nil
}

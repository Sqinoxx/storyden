package exam_survey

import (
	"context"
	"strings"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/fmsg"
	"github.com/Southclaws/fault/ftag"

	"github.com/Southclaws/storyden/app/resources/exam_protocol"
	"github.com/Southclaws/storyden/app/resources/exam_protocol/exam_protocol_repo"
)

type ProtocolView struct {
	*exam_protocol.Protocol
	Missing []string
}

func newProtocolView(p *exam_protocol.Protocol, required func(string) bool) *ProtocolView {
	missing := []string{}
	for _, f := range exam_protocol.Missing(p.Content, required) {
		missing = append(missing, f.ID)
	}
	return &ProtocolView{Protocol: p, Missing: missing}
}

func (m *Manager) ListOwn(ctx context.Context, id exam_protocol.SurveyID) ([]*ProtocolView, error) {
	s, v, err := m.authorise(ctx, id)
	if err != nil {
		return nil, err
	}

	required, err := m.requiredFn(ctx)
	if err != nil {
		return nil, err
	}

	ps, err := m.repo.ListOwnProtocols(ctx, s.ID, v.accountID)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make([]*ProtocolView, 0, len(ps))
	for _, p := range ps {
		if s.HasSubject(p.SubjectID) {
			out = append(out, newProtocolView(p, required))
		}
	}
	return out, nil
}

func (m *Manager) Save(ctx context.Context, id exam_protocol.SurveyID, subjectID string, content exam_protocol.Content, baseRevision int, submit bool) (*ProtocolView, error) {
	s, v, err := m.authorise(ctx, id)
	if err != nil {
		return nil, err
	}

	if !v.participant {
		return nil, fault.Wrap(ErrForbidden, fctx.With(ctx),
			fmsg.WithDesc("not a participant", "Du nimmst an dieser Umfrage nicht teil."))
	}

	if s.IsClosed() {
		return nil, fault.Wrap(ErrClosed, fctx.With(ctx),
			fmsg.WithDesc("closed", "Diese Umfrage ist geschlossen. Protokolle können nicht mehr geändert werden."))
	}

	if !s.HasSubject(subjectID) {
		return nil, fault.Wrap(fault.New("unknown subject"), fctx.With(ctx), ftag.With(ftag.InvalidArgument),
			fmsg.WithDesc("unknown subject", "Dieses Fach gehört nicht zur Umfrage."))
	}

	content = exam_protocol.Normalize(content)
	if err := exam_protocol.Check(content); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	required, err := m.requiredFn(ctx)
	if err != nil {
		return nil, err
	}

	missing := exam_protocol.Missing(content, required)

	change := exam_protocol_repo.SubmitKeep
	if submit {
		if len(missing) > 0 {
			labels := make([]string, len(missing))
			for i, f := range missing {
				labels[i] = strings.TrimSuffix(f.Label, ":")
			}
			msg := "Bitte fülle noch folgende Felder aus: " + strings.Join(labels, ", ")
			return nil, fault.Wrap(fault.New("missing required fields"), fctx.With(ctx), ftag.With(ftag.InvalidArgument),
				fmsg.WithDesc("missing fields", msg))
		}
		change = exam_protocol_repo.SubmitSet
	} else if len(missing) > 0 {
		change = exam_protocol_repo.SubmitClear
	}

	p, err := m.repo.SaveProtocol(ctx, s.ID, v.accountID, subjectID, content, baseRevision, change, time.Now())
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return newProtocolView(p, required), nil
}

func (m *Manager) ExaminerSuggestions(ctx context.Context, id exam_protocol.SurveyID, subjectID string, query string) ([]string, error) {
	s, _, err := m.authorise(ctx, id)
	if err != nil {
		return nil, err
	}

	if !s.HasSubject(subjectID) {
		return []string{}, nil
	}

	names, err := m.repo.ExaminerSuggestions(ctx, subjectID, query, 10)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return names, nil
}

package exam_survey

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/fmsg"
	"github.com/Southclaws/fault/ftag"
	"github.com/Southclaws/opt"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/datagraph"
	"github.com/Southclaws/storyden/app/resources/exam_protocol"
	"github.com/Southclaws/storyden/app/resources/exam_protocol/exam_protocol_repo"
	"github.com/Southclaws/storyden/app/resources/post"
	"github.com/Southclaws/storyden/app/resources/post/thread_writer"
	"github.com/Southclaws/storyden/app/resources/rbac"
	"github.com/Southclaws/storyden/app/resources/visibility"
	"github.com/Southclaws/storyden/app/services/authentication/session"
	"github.com/Southclaws/storyden/lib/plugin/rpc"
)

type Progress struct {
	Complete     int
	Participants int
}

type Viewer struct {
	Participant bool
	CanManage   bool
	Completion  exam_protocol.Completion
	FirstName   opt.Optional[string]
}

type SurveyView struct {
	*exam_protocol.Survey
	CategoryName string
	ThreadSlug   opt.Optional[string]
	Progress     Progress
	Viewer       Viewer
}

func (m *Manager) view(ctx context.Context, s *exam_protocol.Survey, v *viewer) (*SurveyView, error) {
	state, err := m.participants(ctx, s)
	if err != nil {
		return nil, err
	}

	protocols, err := m.repo.ListProtocols(ctx, s.ID)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	byAccount := map[string][]*exam_protocol.Protocol{}
	for _, p := range protocols {
		if a, ok := p.AccountID.Get(); ok {
			byAccount[a.String()] = append(byAccount[a.String()], p)
		}
	}

	progress := Progress{Participants: len(state.sources)}
	for id := range state.sources {
		c := exam_protocol.ComputeCompletion(s.Subjects, byAccount[id.String()], state.members[id])
		if c.Complete() {
			progress.Complete++
		}
	}

	categoryName, err := m.repo.CategoryName(ctx, s.CategoryID)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	slug := opt.NewEmpty[string]()
	if tid, ok := s.ThreadID.Get(); ok {
		sl, err := m.repo.ThreadSlug(ctx, tid)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		if sl != "" {
			slug = opt.New(sl)
		}
	}

	return &SurveyView{
		Survey:       s,
		CategoryName: categoryName,
		ThreadSlug:   slug,
		Progress:     progress,
		Viewer: Viewer{
			Participant: v.participant,
			CanManage:   v.canManage,
			Completion:  exam_protocol.ComputeCompletion(s.Subjects, byAccount[v.accountID.String()], state.members[v.accountID]),
			FirstName:   state.firstName(v.accountID),
		},
	}, nil
}

func (m *Manager) Get(ctx context.Context, id exam_protocol.SurveyID) (*SurveyView, error) {
	s, v, err := m.authorise(ctx, id)
	if err != nil {
		return nil, err
	}
	return m.view(ctx, s, v)
}

const FirstNameMaxLength = 50

func (m *Manager) SetFirstName(ctx context.Context, id exam_protocol.SurveyID, name string) (*SurveyView, error) {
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
			fmsg.WithDesc("closed", "Diese Umfrage ist geschlossen."))
	}

	name = strings.Join(strings.Fields(name), " ")
	if name == "" || utf8.RuneCountInString(name) > FirstNameMaxLength {
		return nil, fault.Wrap(fault.New("invalid first name"), fctx.With(ctx), ftag.With(ftag.InvalidArgument),
			fmsg.WithDesc("invalid first name", "Bitte gib deinen Vornamen ein."))
	}

	if _, err := m.repo.UpsertMember(ctx, s.ID, v.accountID, exam_protocol_repo.WithFirstName(name)); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return m.view(ctx, s, v)
}

func (m *Manager) List(ctx context.Context) ([]*SurveyView, error) {
	if !canManage(ctx) {
		enabled, err := m.enabled(ctx)
		if err != nil {
			return nil, err
		}
		if !enabled {
			return []*SurveyView{}, nil
		}
	}

	ss, err := m.repo.ListSurveys(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := []*SurveyView{}
	for _, s := range ss {
		_, v, err := m.authorise(ctx, s.ID)
		if err != nil {
			if ftag.Get(err) == ftag.NotFound {
				continue
			}
			return nil, err
		}

		sv, err := m.view(ctx, s, v)
		if err != nil {
			return nil, err
		}
		out = append(out, sv)
	}

	return out, nil
}

type StartParams struct {
	Title      string
	Footer     string
	CategoryID xid.ID
	Subjects   []exam_protocol.Subject
}

func introContent() (datagraph.Content, error) {
	return datagraph.NewRichText(`<p>Hier schreibt jede und jeder zu jedem Prüfungsfach ein Gedankenprotokoll. Deine Eingaben werden automatisch gespeichert; sobald du alle Fächer abgegeben hast, bekommst du dein Pfand zurück.</p><p>Die Protokolle werden anonym zu einer Fragensammlung zusammengefasst.</p>`)
}

func (m *Manager) Start(ctx context.Context, p StartParams) (*SurveyView, error) {
	managerID, err := requireManage(ctx)
	if err != nil {
		return nil, err
	}

	title := strings.TrimSpace(p.Title)
	if title == "" {
		return nil, fault.Wrap(fault.New("empty title"), fctx.With(ctx), ftag.With(ftag.InvalidArgument),
			fmsg.WithDesc("empty title", "Bitte gib einen Titel ein."))
	}

	subjects, err := validateSubjects(ctx, p.Subjects)
	if err != nil {
		return nil, err
	}

	if err := m.requireVisible(ctx, p.CategoryID); err != nil {
		return nil, err
	}

	passes, err := m.lockPasses(ctx, p.CategoryID)
	if err != nil {
		return nil, err
	}
	if len(passes) == 0 {
		return nil, fault.Wrap(ErrNotLocked, fctx.With(ctx),
			fmsg.WithDesc("not restricted", "Gedankenprotokolle können nur in zugangsbeschränkten Kategorien gestartet werden."))
	}

	s, err := m.repo.CreateSurvey(ctx, title, p.CategoryID, managerID,
		exam_protocol_repo.WithFooter(strings.TrimSpace(p.Footer)),
		exam_protocol_repo.WithSubjects(subjects),
	)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	content, err := introContent()
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	thr, err := m.threads.Create(ctx, title, managerID,
		thread_writer.WithCategory(p.CategoryID),
		thread_writer.WithContent(content),
		thread_writer.WithVisibility(visibility.VisibilityPublished),
		thread_writer.WithPinned(1),
		thread_writer.WithMeta(map[string]any{MetaKey: s.ID.String()}),
	)
	if err != nil {
		_ = m.repo.DeleteSurvey(ctx, s.ID)
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	s, err = m.repo.UpdateSurvey(ctx, s.ID, exam_protocol_repo.WithThread(xid.ID(thr.ID)))
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if err := m.cache.Invalidate(ctx, xid.ID(thr.ID)); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	m.bus.Publish(ctx, &rpc.EventThreadPublished{ID: thr.ID})

	return m.view(ctx, s, &viewer{accountID: managerID, canManage: true})
}

func (m *Manager) Delete(ctx context.Context, id exam_protocol.SurveyID) error {
	if _, err := session.GetAccountID(ctx); err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	s, err := m.repo.GetSurvey(ctx, id)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	if tid, ok := s.ThreadID.Get(); ok {
		if err := m.threads.Delete(ctx, post.ID(tid), opt.NewEmpty[account.AccountID]()); err != nil {
			return fault.Wrap(err, fctx.With(ctx))
		}
		if err := m.cache.Invalidate(ctx, tid); err != nil {
			return fault.Wrap(err, fctx.With(ctx))
		}
		m.bus.Publish(ctx, &rpc.EventThreadDeleted{ID: post.ID(tid)})
	}

	if err := m.repo.DeleteSurvey(ctx, s.ID); err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	return nil
}

type UpdateParams struct {
	Title    opt.Optional[string]
	Footer   opt.Optional[string]
	Subjects opt.Optional[[]exam_protocol.Subject]
	Closed   opt.Optional[bool]
}

func (m *Manager) Update(ctx context.Context, id exam_protocol.SurveyID, p UpdateParams) (*SurveyView, error) {
	managerID, err := requireManage(ctx)
	if err != nil {
		return nil, err
	}

	s, err := m.repo.GetSurvey(ctx, id)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	opts := []exam_protocol_repo.SurveyOption{}

	if t, ok := p.Title.Get(); ok {
		t = strings.TrimSpace(t)
		if t == "" {
			return nil, fault.Wrap(fault.New("empty title"), fctx.With(ctx), ftag.With(ftag.InvalidArgument),
				fmsg.WithDesc("empty title", "Bitte gib einen Titel ein."))
		}
		opts = append(opts, exam_protocol_repo.WithTitle(t))

		if tid, ok := s.ThreadID.Get(); ok && t != s.Title {
			if _, err := m.threads.Update(ctx, post.ID(tid), thread_writer.WithTitle(t)); err == nil {
				_ = m.cache.Invalidate(ctx, tid)
			}
		}
	}

	if f, ok := p.Footer.Get(); ok {
		opts = append(opts, exam_protocol_repo.WithFooter(strings.TrimSpace(f)))
	}

	if subjects, ok := p.Subjects.Get(); ok {
		subjects, err = validateSubjects(ctx, subjects)
		if err != nil {
			return nil, err
		}

		kept := map[string]struct{}{}
		for _, sub := range subjects {
			kept[sub.ID] = struct{}{}
		}
		for _, old := range s.Subjects {
			if _, ok := kept[old.ID]; ok {
				continue
			}
			used, err := m.repo.HasProtocols(ctx, s.ID, old.ID)
			if err != nil {
				return nil, fault.Wrap(err, fctx.With(ctx))
			}
			if used {
				return nil, fault.Wrap(fault.New("subject in use"), fctx.With(ctx), ftag.With(ftag.InvalidArgument),
					fmsg.WithDesc("subject in use", "Das Fach \""+old.Name+"\" hat bereits Protokolle und kann nicht entfernt werden."))
			}
		}

		opts = append(opts, exam_protocol_repo.WithSubjects(subjects))
	}

	if len(opts) > 0 {
		s, err = m.repo.UpdateSurvey(ctx, id, opts...)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
	}

	if closed, ok := p.Closed.Get(); ok && closed != s.IsClosed() {
		if closed {
			state, err := m.participants(ctx, s)
			if err != nil {
				return nil, err
			}
			ids := make([]account.AccountID, 0, len(state.sources))
			for aid := range state.sources {
				ids = append(ids, aid)
			}
			s, err = m.repo.Close(ctx, id, managerID, ids, time.Now())
			if err != nil {
				return nil, fault.Wrap(err, fctx.With(ctx))
			}
		} else {
			s, err = m.repo.Reopen(ctx, id)
			if err != nil {
				return nil, fault.Wrap(err, fctx.With(ctx))
			}
		}
	}

	participant, err := m.isParticipant(ctx, s, managerID)
	if err != nil {
		return nil, err
	}

	return m.view(ctx, s, &viewer{accountID: managerID, canManage: true, participant: participant})
}

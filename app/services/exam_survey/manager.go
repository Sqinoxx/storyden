package exam_survey

import (
	"context"
	"strings"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/fmsg"
	"github.com/Southclaws/fault/ftag"
	"github.com/Southclaws/opt"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/access"
	"github.com/Southclaws/storyden/app/resources/access/access_repo"
	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/account/account_querier"
	"github.com/Southclaws/storyden/app/resources/exam_protocol"
	"github.com/Southclaws/storyden/app/resources/exam_protocol/exam_protocol_repo"
	"github.com/Southclaws/storyden/app/resources/post/category"
	"github.com/Southclaws/storyden/app/resources/post/thread_cache"
	"github.com/Southclaws/storyden/app/resources/post/thread_writer"
	"github.com/Southclaws/storyden/app/resources/rbac"
	"github.com/Southclaws/storyden/app/resources/settings"
	"github.com/Southclaws/storyden/app/services/authentication/session"
	"github.com/Southclaws/storyden/app/services/notification/notify"
	"github.com/Southclaws/storyden/internal/infrastructure/pubsub"
)

const (
	ReminderInterval = 10 * time.Minute
	MetaKey          = "exam_survey_id"
)

var (
	ErrNotFound      = fault.New("survey not found", ftag.With(ftag.NotFound))
	ErrForbidden     = fault.New("not permitted", ftag.With(ftag.PermissionDenied))
	ErrClosed        = fault.New("survey closed", ftag.With(ftag.AlreadyExists))
	ErrNotLocked     = fault.New("category not restricted", ftag.With(ftag.InvalidArgument))
	ErrUnknownMember = fault.New("account not found", ftag.With(ftag.NotFound))
)

type Manager struct {
	repo     *exam_protocol_repo.Repository
	access   *access_repo.Repository
	accounts *account_querier.Querier
	settings *settings.SettingsRepository
	threads  *thread_writer.Writer
	cache    *thread_cache.Cache
	bus      *pubsub.Bus
	notifier *notify.Notifier
}

func New(
	repo *exam_protocol_repo.Repository,
	access *access_repo.Repository,
	accounts *account_querier.Querier,
	settings *settings.SettingsRepository,
	threads *thread_writer.Writer,
	cache *thread_cache.Cache,
	bus *pubsub.Bus,
	notifier *notify.Notifier,
) *Manager {
	return &Manager{
		repo:     repo,
		access:   access,
		accounts: accounts,
		settings: settings,
		threads:  threads,
		cache:    cache,
		bus:      bus,
		notifier: notifier,
	}
}

func canManage(ctx context.Context) bool {
	return session.Authorise(ctx, nil, rbac.PermissionManageExamProtocols) == nil
}

func requireManage(ctx context.Context) (account.AccountID, error) {
	accountID, err := session.GetAccountID(ctx)
	if err != nil {
		return account.AccountID{}, fault.Wrap(err, fctx.With(ctx))
	}
	if !canManage(ctx) {
		return account.AccountID{}, fault.Wrap(ErrForbidden, fctx.With(ctx),
			fmsg.WithDesc("forbidden", "Du darfst Gedankenprotokolle nicht verwalten."))
	}
	return accountID, nil
}

func (m *Manager) lockPasses(ctx context.Context, categoryID xid.ID) ([]access.PassID, error) {
	locks, err := m.access.CategoryLocks(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	refs := locks[category.CategoryID(categoryID)]
	ids := make([]access.PassID, len(refs))
	for i, r := range refs {
		ids[i] = r.ID
	}
	return ids, nil
}

type participantState struct {
	sources     map[account.AccountID]exam_protocol.Source
	members     map[account.AccountID]exam_protocol.Member
	accessNames map[account.AccountID]string
}

func (st *participantState) firstName(id account.AccountID) opt.Optional[string] {
	return firstNameOf(id, st.members[id], st.accessNames)
}

func firstNameOf(id account.AccountID, member exam_protocol.Member, accessNames map[account.AccountID]string) opt.Optional[string] {
	if n, ok := member.FirstName.Get(); ok {
		return opt.New(n)
	}
	if n, ok := accessNames[id]; ok {
		return opt.New(n)
	}
	return opt.NewEmpty[string]()
}

func (m *Manager) accessNames(ctx context.Context, s *exam_protocol.Survey) (map[account.AccountID]string, error) {
	passes, err := m.lockPasses(ctx, s.CategoryID)
	if err != nil {
		return nil, err
	}
	names, err := m.access.FirstNames(ctx, passes)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return names, nil
}

func (m *Manager) participants(ctx context.Context, s *exam_protocol.Survey) (*participantState, error) {
	members, err := m.repo.ListMembers(ctx, s.ID)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	in := exam_protocol.ParticipationInput{
		Closed:  s.IsClosed(),
		Members: members,
	}

	if !s.IsClosed() {
		passes, err := m.lockPasses(ctx, s.CategoryID)
		if err != nil {
			return nil, err
		}

		in.Live, err = m.access.EffectiveHolders(ctx, passes, accessCutoff(time.Now()))
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
	}

	names, err := m.accessNames(ctx, s)
	if err != nil {
		return nil, err
	}

	return &participantState{
		sources:     exam_protocol.ResolveParticipants(in),
		members:     members,
		accessNames: names,
	}, nil
}

func (m *Manager) isParticipant(ctx context.Context, s *exam_protocol.Survey, accountID account.AccountID) (bool, error) {
	member, err := m.repo.GetMember(ctx, s.ID, accountID)
	if err != nil {
		return false, fault.Wrap(err, fctx.With(ctx))
	}

	switch member.Inclusion {
	case exam_protocol.InclusionExcluded:
		return false, nil
	case exam_protocol.InclusionIncluded:
		return true, nil
	}

	if s.IsClosed() {
		return member.Frozen, nil
	}

	passes, err := m.lockPasses(ctx, s.CategoryID)
	if err != nil {
		return false, err
	}

	held, err := m.access.HeldPassIDs(ctx, accountID, accessCutoff(time.Now()))
	if err != nil {
		return false, fault.Wrap(err, fctx.With(ctx))
	}

	for _, p := range passes {
		if _, ok := held[p]; ok {
			return true, nil
		}
	}

	return false, nil
}

const accessGraceMonths = 6

func accessCutoff(now time.Time) time.Time {
	return now.AddDate(0, -accessGraceMonths, 0)
}

func (m *Manager) requireVisible(ctx context.Context, categoryID xid.ID) error {
	if session.Authorise(ctx, nil, rbac.PermissionAdministrator) == nil {
		return nil
	}

	hidden, err := m.access.HiddenCategories(ctx)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	if _, ok := hidden[category.CategoryID(categoryID)]; ok {
		return fault.Wrap(ErrNotFound, fctx.With(ctx))
	}

	return nil
}

type viewer struct {
	accountID   account.AccountID
	canManage   bool
	participant bool
}

func (m *Manager) authorise(ctx context.Context, id exam_protocol.SurveyID) (*exam_protocol.Survey, *viewer, error) {
	accountID, err := session.GetAccountID(ctx)
	if err != nil {
		return nil, nil, fault.Wrap(err, fctx.With(ctx))
	}

	s, err := m.repo.GetSurvey(ctx, id)
	if err != nil {
		return nil, nil, fault.Wrap(err, fctx.With(ctx))
	}

	if err := m.requireVisible(ctx, s.CategoryID); err != nil {
		return nil, nil, err
	}

	manage := canManage(ctx)
	if !manage {
		enabled, err := m.enabled(ctx)
		if err != nil {
			return nil, nil, err
		}
		if !enabled {
			return nil, nil, fault.Wrap(ErrNotFound, fctx.With(ctx))
		}
	}

	participant, err := m.isParticipant(ctx, s, accountID)
	if err != nil {
		return nil, nil, err
	}

	v := &viewer{accountID: accountID, canManage: manage, participant: participant}
	if !v.canManage && !v.participant {
		return nil, nil, fault.Wrap(ErrNotFound, fctx.With(ctx))
	}

	return s, v, nil
}

func (m *Manager) enabled(ctx context.Context) (bool, error) {
	set, err := m.settings.Get(ctx)
	if err != nil {
		return false, fault.Wrap(err, fctx.With(ctx))
	}
	return set.ExamEnabled(), nil
}

func (m *Manager) requiredFn(ctx context.Context) (func(string) bool, error) {
	set, err := m.settings.Get(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return set.ExamFieldRequired, nil
}

func (m *Manager) lookup(ctx context.Context, handle string) (account.AccountID, error) {
	acc, exists, err := m.accounts.LookupByHandle(ctx, handle)
	if err != nil {
		return account.AccountID{}, fault.Wrap(err, fctx.With(ctx))
	}
	if !exists {
		return account.AccountID{}, fault.Wrap(ErrUnknownMember, fctx.With(ctx),
			fmsg.WithDesc("not found", "Dieses Mitglied wurde nicht gefunden."))
	}
	return acc.ID, nil
}

func validateSubjects(ctx context.Context, in []exam_protocol.Subject) ([]exam_protocol.Subject, error) {
	if len(in) == 0 {
		return nil, fault.Wrap(fault.New("no subjects"), fctx.With(ctx), ftag.With(ftag.InvalidArgument),
			fmsg.WithDesc("no subjects", "Wähle mindestens ein Fach aus."))
	}

	seen := map[string]struct{}{}
	out := make([]exam_protocol.Subject, 0, len(in))
	for _, s := range in {
		id := strings.TrimSpace(s.ID)
		name := strings.TrimSpace(s.Name)
		if id == "" || name == "" {
			return nil, fault.Wrap(fault.New("empty subject"), fctx.With(ctx), ftag.With(ftag.InvalidArgument),
				fmsg.WithDesc("empty subject", "Jedes Fach braucht einen Namen."))
		}
		if _, dup := seen[id]; dup {
			return nil, fault.Wrap(fault.New("duplicate subject"), fctx.With(ctx), ftag.With(ftag.InvalidArgument),
				fmsg.WithDesc("duplicate subject", "Ein Fach ist doppelt vorhanden."))
		}
		seen[id] = struct{}{}
		out = append(out, exam_protocol.Subject{ID: id, Name: name})
	}
	return out, nil
}

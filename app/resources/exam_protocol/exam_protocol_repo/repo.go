package exam_protocol_repo

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/fmsg"
	"github.com/Southclaws/fault/ftag"
	"github.com/Southclaws/opt"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/exam_protocol"
	"github.com/Southclaws/storyden/app/resources/profile"
	"github.com/Southclaws/storyden/internal/ent"
	ent_account "github.com/Southclaws/storyden/internal/ent/account"
	ent_category "github.com/Southclaws/storyden/internal/ent/category"
	"github.com/Southclaws/storyden/internal/ent/examprotocol"
	"github.com/Southclaws/storyden/internal/ent/examsurvey"
	"github.com/Southclaws/storyden/internal/ent/examsurveymember"
	ent_post "github.com/Southclaws/storyden/internal/ent/post"
)

type Repository struct {
	db *ent.Client
}

func New(db *ent.Client) *Repository {
	return &Repository{db: db}
}

type SurveyOption func(*ent.ExamSurveyMutation)

func WithTitle(v string) SurveyOption {
	return func(m *ent.ExamSurveyMutation) { m.SetTitle(v) }
}

func WithFooter(v string) SurveyOption {
	return func(m *ent.ExamSurveyMutation) { m.SetFooter(v) }
}

func WithSubjects(v []exam_protocol.Subject) SurveyOption {
	return func(m *ent.ExamSurveyMutation) { m.SetSubjects(exam_protocol.SubjectsToSchema(v)) }
}

func WithThread(id xid.ID) SurveyOption {
	return func(m *ent.ExamSurveyMutation) { m.SetThreadID(id) }
}

func WithLastReminded(t time.Time) SurveyOption {
	return func(m *ent.ExamSurveyMutation) { m.SetLastRemindedAt(t) }
}

func (r *Repository) CreateSurvey(ctx context.Context, title string, categoryID xid.ID, createdBy account.AccountID, opts ...SurveyOption) (*exam_protocol.Survey, error) {
	c := r.db.ExamSurvey.Create().
		SetTitle(title).
		SetCategoryID(categoryID).
		SetCreatedBy(xid.ID(createdBy))

	for _, o := range opts {
		o(c.Mutation())
	}

	s, err := c.Save(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return exam_protocol.MapSurvey(s), nil
}

func (r *Repository) UpdateSurvey(ctx context.Context, id exam_protocol.SurveyID, opts ...SurveyOption) (*exam_protocol.Survey, error) {
	u := r.db.ExamSurvey.UpdateOneID(xid.ID(id))
	for _, o := range opts {
		o(u.Mutation())
	}

	s, err := u.Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.NotFound))
		}
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return exam_protocol.MapSurvey(s), nil
}

func (r *Repository) DeleteSurvey(ctx context.Context, id exam_protocol.SurveyID) error {
	err := r.db.ExamSurvey.DeleteOneID(xid.ID(id)).Exec(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return fault.Wrap(err, fctx.With(ctx))
	}
	return nil
}

func (r *Repository) GetSurvey(ctx context.Context, id exam_protocol.SurveyID) (*exam_protocol.Survey, error) {
	s, err := r.db.ExamSurvey.Get(ctx, xid.ID(id))
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.NotFound))
		}
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return exam_protocol.MapSurvey(s), nil
}

func (r *Repository) ListSurveys(ctx context.Context) ([]*exam_protocol.Survey, error) {
	ss, err := r.db.ExamSurvey.Query().
		Order(ent.Desc(examsurvey.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make([]*exam_protocol.Survey, len(ss))
	for i, s := range ss {
		out[i] = exam_protocol.MapSurvey(s)
	}
	return out, nil
}

func (r *Repository) Close(ctx context.Context, id exam_protocol.SurveyID, by account.AccountID, frozen []account.AccountID, now time.Time) (*exam_protocol.Survey, error) {
	tx, err := r.db.Tx(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExamSurveyMember.Update().
		Where(examsurveymember.SurveyID(xid.ID(id))).
		SetFrozen(false).
		ClearFirstName().
		Save(ctx); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	for _, accountID := range frozen {
		err := tx.ExamSurveyMember.Create().
			SetSurveyID(xid.ID(id)).
			SetAccountID(xid.ID(accountID)).
			SetFrozen(true).
			OnConflictColumns(examsurveymember.FieldSurveyID, examsurveymember.FieldAccountID).
			Update(func(u *ent.ExamSurveyMemberUpsert) {
				u.SetFrozen(true)
				u.UpdateUpdatedAt()
			}).
			Exec(ctx)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
	}

	s, err := tx.ExamSurvey.UpdateOneID(xid.ID(id)).
		SetClosedAt(now).
		SetClosedBy(xid.ID(by)).
		Save(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if err := tx.Commit(); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return exam_protocol.MapSurvey(s), nil
}

func (r *Repository) Reopen(ctx context.Context, id exam_protocol.SurveyID) (*exam_protocol.Survey, error) {
	s, err := r.db.ExamSurvey.UpdateOneID(xid.ID(id)).
		ClearClosedAt().
		ClearClosedBy().
		Save(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return exam_protocol.MapSurvey(s), nil
}

func (r *Repository) ListMembers(ctx context.Context, id exam_protocol.SurveyID) (map[account.AccountID]exam_protocol.Member, error) {
	ms, err := r.db.ExamSurveyMember.Query().
		Where(examsurveymember.SurveyID(xid.ID(id))).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make(map[account.AccountID]exam_protocol.Member, len(ms))
	for _, m := range ms {
		mapped, err := exam_protocol.MapMember(m)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		out[mapped.AccountID] = mapped
	}
	return out, nil
}

func (r *Repository) GetMember(ctx context.Context, id exam_protocol.SurveyID, accountID account.AccountID) (exam_protocol.Member, error) {
	m, err := r.db.ExamSurveyMember.Query().
		Where(
			examsurveymember.SurveyID(xid.ID(id)),
			examsurveymember.AccountID(xid.ID(accountID)),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return exam_protocol.Member{AccountID: accountID, Inclusion: exam_protocol.InclusionAuto}, nil
		}
		return exam_protocol.Member{}, fault.Wrap(err, fctx.With(ctx))
	}

	return exam_protocol.MapMember(m)
}

type MemberOption func(*ent.ExamSurveyMemberMutation)

func WithInclusion(v exam_protocol.Inclusion) MemberOption {
	return func(m *ent.ExamSurveyMemberMutation) { m.SetInclusion(examsurveymember.Inclusion(v.String())) }
}

func WithExemptSubjects(v []string) MemberOption {
	return func(m *ent.ExamSurveyMemberMutation) { m.SetExemptSubjects(v) }
}

func WithDepositRefunded(at opt.Optional[time.Time], by opt.Optional[account.AccountID]) MemberOption {
	return func(m *ent.ExamSurveyMemberMutation) {
		if t, ok := at.Get(); ok {
			m.SetDepositRefundedAt(t)
		} else {
			m.ClearDepositRefundedAt()
		}
		if b, ok := by.Get(); ok {
			m.SetDepositRefundedBy(xid.ID(b))
		} else {
			m.ClearDepositRefundedBy()
		}
	}
}

func WithFirstName(v string) MemberOption {
	return func(m *ent.ExamSurveyMemberMutation) { m.SetFirstName(v) }
}

func (r *Repository) UpsertMember(ctx context.Context, id exam_protocol.SurveyID, accountID account.AccountID, opts ...MemberOption) (exam_protocol.Member, error) {
	update := func() (bool, error) {
		existing, err := r.db.ExamSurveyMember.Query().
			Where(
				examsurveymember.SurveyID(xid.ID(id)),
				examsurveymember.AccountID(xid.ID(accountID)),
			).
			Only(ctx)
		if err != nil {
			if ent.IsNotFound(err) {
				return false, nil
			}
			return false, err
		}

		u := r.db.ExamSurveyMember.UpdateOne(existing)
		for _, o := range opts {
			o(u.Mutation())
		}
		return true, u.Exec(ctx)
	}

	found, err := update()
	if err != nil {
		return exam_protocol.Member{}, fault.Wrap(err, fctx.With(ctx))
	}

	if !found {
		c := r.db.ExamSurveyMember.Create().
			SetSurveyID(xid.ID(id)).
			SetAccountID(xid.ID(accountID))
		for _, o := range opts {
			o(c.Mutation())
		}
		if err := c.Exec(ctx); err != nil {
			if !ent.IsConstraintError(err) {
				return exam_protocol.Member{}, fault.Wrap(err, fctx.With(ctx))
			}
			if _, err := update(); err != nil {
				return exam_protocol.Member{}, fault.Wrap(err, fctx.With(ctx))
			}
		}
	}

	return r.GetMember(ctx, id, accountID)
}

func (r *Repository) ListProtocols(ctx context.Context, id exam_protocol.SurveyID) ([]*exam_protocol.Protocol, error) {
	ps, err := r.db.ExamProtocol.Query().
		Where(examprotocol.SurveyID(xid.ID(id))).
		Order(ent.Asc(examprotocol.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return mapProtocols(ps), nil
}

func (r *Repository) ListOwnProtocols(ctx context.Context, id exam_protocol.SurveyID, accountID account.AccountID) ([]*exam_protocol.Protocol, error) {
	ps, err := r.db.ExamProtocol.Query().
		Where(
			examprotocol.SurveyID(xid.ID(id)),
			examprotocol.AccountID(xid.ID(accountID)),
		).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return mapProtocols(ps), nil
}

func (r *Repository) GetOwnProtocol(ctx context.Context, id exam_protocol.SurveyID, accountID account.AccountID, subjectID string) (opt.Optional[exam_protocol.Protocol], error) {
	p, err := r.db.ExamProtocol.Query().
		Where(
			examprotocol.SurveyID(xid.ID(id)),
			examprotocol.AccountID(xid.ID(accountID)),
			examprotocol.SubjectID(subjectID),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return opt.NewEmpty[exam_protocol.Protocol](), nil
		}
		return opt.NewEmpty[exam_protocol.Protocol](), fault.Wrap(err, fctx.With(ctx))
	}
	return opt.New(*exam_protocol.MapProtocol(p)), nil
}

func (r *Repository) AuthorIDs(ctx context.Context, id exam_protocol.SurveyID) (exam_protocol.AccountSet, error) {
	ps, err := r.db.ExamProtocol.Query().
		Where(
			examprotocol.SurveyID(xid.ID(id)),
			examprotocol.AccountIDNotNil(),
		).
		Select(examprotocol.FieldAccountID).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := exam_protocol.AccountSet{}
	for _, p := range ps {
		if p.AccountID != nil {
			out[account.AccountID(*p.AccountID)] = struct{}{}
		}
	}
	return out, nil
}

func (r *Repository) HasProtocols(ctx context.Context, id exam_protocol.SurveyID, subjectID string) (bool, error) {
	ok, err := r.db.ExamProtocol.Query().
		Where(
			examprotocol.SurveyID(xid.ID(id)),
			examprotocol.SubjectID(subjectID),
		).
		Exist(ctx)
	if err != nil {
		return false, fault.Wrap(err, fctx.With(ctx))
	}
	return ok, nil
}

var errStale = fault.New("protocol was changed elsewhere")

func staleError(ctx context.Context) error {
	return fault.Wrap(errStale,
		fctx.With(ctx),
		ftag.With(ftag.AlreadyExists),
		fmsg.WithDesc("stale revision", "Das Protokoll wurde inzwischen an anderer Stelle geändert. Bitte lade die Seite neu."),
	)
}

type SubmitChange int

const (
	SubmitKeep SubmitChange = iota
	SubmitSet
	SubmitClear
)

func (r *Repository) SaveProtocol(
	ctx context.Context,
	id exam_protocol.SurveyID,
	accountID account.AccountID,
	subjectID string,
	content exam_protocol.Content,
	baseRevision int,
	submit SubmitChange,
	now time.Time,
) (*exam_protocol.Protocol, error) {
	tx, err := r.db.Tx(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	defer func() { _ = tx.Rollback() }()

	existing, err := tx.ExamProtocol.Query().
		Where(
			examprotocol.SurveyID(xid.ID(id)),
			examprotocol.AccountID(xid.ID(accountID)),
			examprotocol.SubjectID(subjectID),
		).
		Only(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	var saved *ent.ExamProtocol

	if existing == nil {
		if baseRevision != 0 {
			return nil, staleError(ctx)
		}

		c := tx.ExamProtocol.Create().
			SetSurveyID(xid.ID(id)).
			SetAccountID(xid.ID(accountID)).
			SetSubjectID(subjectID).
			SetExaminer(content.Examiner).
			SetAnswers(exam_protocol.AnswersToSchema(content.Answers)).
			SetNillableGrade(content.Grade.Ptr()).
			SetRevision(1)
		if submit == SubmitSet {
			c.SetSubmittedAt(now)
		}

		saved, err = c.Save(ctx)
		if err != nil {
			if ent.IsConstraintError(err) {
				return nil, staleError(ctx)
			}
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
	} else {
		if existing.Revision != baseRevision {
			return nil, staleError(ctx)
		}

		u := tx.ExamProtocol.UpdateOneID(existing.ID).
			Where(examprotocol.Revision(baseRevision)).
			SetExaminer(content.Examiner).
			SetAnswers(exam_protocol.AnswersToSchema(content.Answers)).
			SetRevision(existing.Revision + 1)

		if g, ok := content.Grade.Get(); ok {
			u.SetGrade(g)
		} else {
			u.ClearGrade()
		}

		switch submit {
		case SubmitSet:
			if existing.SubmittedAt == nil {
				u.SetSubmittedAt(now)
			}
		case SubmitClear:
			u.ClearSubmittedAt()
		}

		saved, err = u.Save(ctx)
		if err != nil {
			if ent.IsNotFound(err) {
				return nil, staleError(ctx)
			}
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return exam_protocol.MapProtocol(saved), nil
}

func (r *Repository) ExaminerSuggestions(ctx context.Context, subjectID string, query string, limit int) ([]string, error) {
	q := r.db.ExamProtocol.Query().
		Where(
			examprotocol.SubjectID(subjectID),
			examprotocol.ExaminerNEQ(""),
		)

	if query = strings.TrimSpace(query); query != "" {
		q.Where(examprotocol.ExaminerContainsFold(query))
	}

	var rows []struct {
		Examiner string `json:"examiner"`
		Count    int    `json:"count"`
	}

	err := q.
		GroupBy(examprotocol.FieldExaminer).
		Aggregate(ent.Count()).
		Scan(ctx, &rows)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	type entry struct {
		name  string
		count int
	}
	byKey := map[string]*entry{}
	order := []string{}
	for _, row := range rows {
		key := strings.ToLower(row.Examiner)
		e, ok := byKey[key]
		if !ok {
			e = &entry{name: row.Examiner}
			byKey[key] = e
			order = append(order, key)
		}
		if row.Count > e.count {
			e.name = row.Examiner
		}
		e.count += row.Count
	}

	entries := make([]*entry, 0, len(order))
	for _, k := range order {
		entries = append(entries, byKey[k])
	}

	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].count != entries[j].count {
			return entries[i].count > entries[j].count
		}
		return strings.ToLower(entries[i].name) < strings.ToLower(entries[j].name)
	})

	out := []string{}
	for i, e := range entries {
		if i >= limit {
			break
		}
		out = append(out, e.name)
	}
	return out, nil
}

func mapProtocols(ps []*ent.ExamProtocol) []*exam_protocol.Protocol {
	out := make([]*exam_protocol.Protocol, len(ps))
	for i, p := range ps {
		out[i] = exam_protocol.MapProtocol(p)
	}
	return out
}

func (r *Repository) Profiles(ctx context.Context, ids []account.AccountID) (map[account.AccountID]profile.Ref, error) {
	out := map[account.AccountID]profile.Ref{}
	if len(ids) == 0 {
		return out, nil
	}

	raw := make([]xid.ID, len(ids))
	for i, id := range ids {
		raw[i] = xid.ID(id)
	}

	accs, err := r.db.Account.Query().
		Where(
			ent_account.IDIn(raw...),
			ent_account.DeletedAtIsNil(),
		).
		WithAccountRoles(func(arq *ent.AccountRolesQuery) { arq.WithRole() }).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	for _, a := range accs {
		ref, err := profile.MapRef(a)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		out[ref.ID] = *ref
	}

	return out, nil
}

func (r *Repository) CategoryName(ctx context.Context, id xid.ID) (string, error) {
	c, err := r.db.Category.Query().
		Where(ent_category.ID(id)).
		Select(ent_category.FieldName).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return "", nil
		}
		return "", fault.Wrap(err, fctx.With(ctx))
	}
	return c.Name, nil
}

func (r *Repository) ThreadSlug(ctx context.Context, id xid.ID) (string, error) {
	p, err := r.db.Post.Query().
		Where(ent_post.ID(id), ent_post.DeletedAtIsNil()).
		Select(ent_post.FieldSlug).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return "", nil
		}
		return "", fault.Wrap(err, fctx.With(ctx))
	}
	return p.Slug, nil
}

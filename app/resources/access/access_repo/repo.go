package access_repo

import (
	"context"
	"crypto/rand"
	"maps"
	"math/big"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/Southclaws/dt"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/fmsg"
	"github.com/Southclaws/fault/ftag"
	"github.com/Southclaws/opt"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/access"
	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/post/category"
	"github.com/Southclaws/storyden/app/resources/profile"
	"github.com/Southclaws/storyden/internal/ent"
	"github.com/Southclaws/storyden/internal/ent/accessgrant"
	"github.com/Southclaws/storyden/internal/ent/accesspass"
	ent_account "github.com/Southclaws/storyden/internal/ent/account"
	ent_asset "github.com/Southclaws/storyden/internal/ent/asset"
	ent_category "github.com/Southclaws/storyden/internal/ent/category"
	ent_drivefolder "github.com/Southclaws/storyden/internal/ent/drivefolder"
	ent_link "github.com/Southclaws/storyden/internal/ent/link"
	ent_node "github.com/Southclaws/storyden/internal/ent/node"
	ent_post "github.com/Southclaws/storyden/internal/ent/post"
)

var ErrNotFound = fault.New("access pass not found", ftag.With(ftag.NotFound))

type Repository struct {
	db     *ent.Client
	locks  *generationCache[map[category.CategoryID][]access.PassRef]
	hidden *generationCache[map[category.CategoryID]struct{}]
}

func New(db *ent.Client) *Repository {
	r := &Repository{
		db:     db,
		locks:  &generationCache[map[category.CategoryID][]access.PassRef]{clone: cloneCategoryLocks},
		hidden: &generationCache[map[category.CategoryID]struct{}]{clone: maps.Clone[map[category.CategoryID]struct{}]},
	}

	invalidate := func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			v, err := next.Mutate(ctx, m)
			r.locks.invalidate()
			r.hidden.invalidate()
			return v, err
		})
	}
	db.AccessPass.Use(invalidate)
	db.Category.Use(invalidate)

	return r
}

const categoryLocksTTL = 30 * time.Second

// generationCache holds values resolved from the category tree between
// requests. Every access pass or category mutation through the ent client drops
// it; the TTL bounds staleness from writes that bypass the client or land in a
// transaction that commits after a concurrent reload.
type generationCache[T any] struct {
	mu         sync.Mutex
	clone      func(T) T
	generation uint64
	value      T
	loaded     bool
	loadedAt   time.Time
}

func (c *generationCache[T]) get() (T, uint64, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.loaded || time.Since(c.loadedAt) > categoryLocksTTL {
		var zero T
		return zero, c.generation, false
	}
	return c.clone(c.value), c.generation, true
}

func (c *generationCache[T]) set(generation uint64, v T) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if generation != c.generation {
		return
	}
	c.value = c.clone(v)
	c.loaded = true
	c.loadedAt = time.Now()
}

func (c *generationCache[T]) invalidate() {
	c.mu.Lock()
	defer c.mu.Unlock()
	var zero T
	c.generation++
	c.value = zero
	c.loaded = false
}

func cloneCategoryLocks(m map[category.CategoryID][]access.PassRef) map[category.CategoryID][]access.PassRef {
	out := make(map[category.CategoryID][]access.PassRef, len(m))
	for k, v := range m {
		out[k] = append([]access.PassRef(nil), v...)
	}
	return out
}

type PassOption func(*ent.AccessPassMutation)

func WithName(v string) PassOption {
	return func(m *ent.AccessPassMutation) { m.SetName(v) }
}

func WithDescription(v string) PassOption {
	return func(m *ent.AccessPassMutation) { m.SetDescription(v) }
}

func WithPriceLabel(v string) PassOption {
	return func(m *ent.AccessPassMutation) { m.SetPriceLabel(v) }
}

func WithPaymentInfo(v string) PassOption {
	return func(m *ent.AccessPassMutation) { m.SetPaymentInfo(v) }
}

func WithColour(v string) PassOption {
	return func(m *ent.AccessPassMutation) { m.SetColour(v) }
}

func WithSort(v int) PassOption {
	return func(m *ent.AccessPassMutation) { m.SetSort(v) }
}

func WithRequestable(v bool) PassOption {
	return func(m *ent.AccessPassMutation) { m.SetRequestable(v) }
}

func WithCategories(ids []category.CategoryID) PassOption {
	return func(m *ent.AccessPassMutation) {
		m.ClearCategories()
		m.AddCategoryIDs(dt.Map(ids, func(id category.CategoryID) xid.ID { return xid.ID(id) })...)
	}
}

func WithDriveFolders(ids []xid.ID) PassOption {
	return func(m *ent.AccessPassMutation) {
		m.ClearDriveFolders()
		m.AddDriveFolderIDs(ids...)
	}
}

func withPassEdges(q *ent.AccessPassQuery) *ent.AccessPassQuery {
	return q.
		WithCategories(func(cq *ent.CategoryQuery) { cq.Select(ent_category.FieldID) }).
		WithDriveFolders(func(dq *ent.DriveFolderQuery) {
			dq.Where(ent_drivefolder.DeletedAtIsNil()).Select(ent_drivefolder.FieldID)
		})
}

func (r *Repository) CreatePass(ctx context.Context, name string, opts ...PassOption) (*access.Pass, error) {
	create := r.db.AccessPass.Create().SetName(name)
	mutation := create.Mutation()
	for _, fn := range opts {
		fn(mutation)
	}

	p, err := create.Save(ctx)
	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.InvalidArgument))
		}
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return r.GetPass(ctx, access.PassID(p.ID))
}

func (r *Repository) UpdatePass(ctx context.Context, id access.PassID, opts ...PassOption) (*access.Pass, error) {
	update := r.db.AccessPass.UpdateOneID(xid.ID(id))
	mutation := update.Mutation()
	for _, fn := range opts {
		fn(mutation)
	}

	if err := update.Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return nil, fault.Wrap(ErrNotFound, fctx.With(ctx))
		}
		if ent.IsConstraintError(err) {
			return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.InvalidArgument))
		}
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return r.GetPass(ctx, id)
}

func (r *Repository) DeletePass(ctx context.Context, id access.PassID) error {
	if err := r.db.AccessPass.DeleteOneID(xid.ID(id)).Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return fault.Wrap(ErrNotFound, fctx.With(ctx))
		}
		return fault.Wrap(err, fctx.With(ctx))
	}
	return nil
}

func (r *Repository) GetPass(ctx context.Context, id access.PassID) (*access.Pass, error) {
	p, err := withPassEdges(r.db.AccessPass.Query().
		Where(accesspass.ID(xid.ID(id)))).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, fault.Wrap(ErrNotFound, fctx.With(ctx))
		}
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return access.MapPass(p), nil
}

func (r *Repository) ListPasses(ctx context.Context) (access.Passes, error) {
	ps, err := withPassEdges(r.db.AccessPass.Query()).
		Order(ent.Asc(accesspass.FieldSort), ent.Asc(accesspass.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return dt.Map(ps, access.MapPass), nil
}

type GrantOptions struct {
	ExpiresAt opt.Optional[time.Time]
	DecidedBy opt.Optional[account.AccountID]
	Note      opt.Optional[string]
	Reason    string
	FirstName opt.Optional[string]
}

// SetGrant moves the account's single grant row for a pass to the given
// status, creating it first if it does not exist yet. The reference code is
// assigned once and kept across every later transition.
func (r *Repository) SetGrant(ctx context.Context, accountID account.AccountID, passID access.PassID, status access.GrantStatus, opts GrantOptions) (*access.Grant, error) {
	existing, err := r.db.AccessGrant.Query().
		Where(
			accessgrant.AccountID(xid.ID(accountID)),
			accessgrant.PassID(xid.ID(passID)),
		).
		Only(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	now := time.Now()
	entStatus := accessgrant.Status(status.String())

	if existing != nil {
		update := existing.Update().SetStatus(entStatus)
		applyGrantTransition(update.Mutation(), status, now, opts)
		g, err := update.Save(ctx)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		return access.MapGrant(g)
	}

	pass, err := r.db.AccessPass.Get(ctx, xid.ID(passID))
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, fault.Wrap(ErrNotFound, fctx.With(ctx))
		}
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	for attempt := 0; ; attempt++ {
		code, err := newReferenceCode(pass.Name)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}

		create := r.db.AccessGrant.Create().
			SetAccountID(xid.ID(accountID)).
			SetPassID(xid.ID(passID)).
			SetStatus(entStatus).
			SetReferenceCode(code)
		applyGrantTransition(create.Mutation(), status, now, opts)

		g, err := create.Save(ctx)
		if err != nil {
			if ent.IsConstraintError(err) && attempt < 5 {
				continue
			}
			return nil, fault.Wrap(err, fctx.With(ctx))
		}

		return access.MapGrant(g)
	}
}

func applyGrantTransition(m *ent.AccessGrantMutation, status access.GrantStatus, now time.Time, opts GrantOptions) {
	switch status {
	case access.GrantStatusRequested:
		m.SetRequestedAt(now)
		m.ClearDecidedAt()
		m.ClearDecidedBy()
		m.ClearExpiresAt()
		m.SetReason("")
		if name, ok := opts.FirstName.Get(); ok {
			m.SetFirstName(name)
		} else {
			m.ClearFirstName()
		}

	case access.GrantStatusActive:
		m.SetDecidedAt(now)
		m.ClearExpiryNotifiedAt()
		m.SetReason("")
		if exp, ok := opts.ExpiresAt.Get(); ok {
			m.SetExpiresAt(exp)
		} else {
			m.ClearExpiresAt()
		}

	default:
		m.SetDecidedAt(now)
		m.SetReason(opts.Reason)
		m.ClearFirstName()
	}

	if by, ok := opts.DecidedBy.Get(); ok {
		m.SetDecidedBy(xid.ID(by))
	}

	if note, ok := opts.Note.Get(); ok {
		m.SetNote(note)
	}
}

func (r *Repository) GetGrant(ctx context.Context, accountID account.AccountID, passID access.PassID) (*access.Grant, error) {
	g, err := r.db.AccessGrant.Query().
		Where(
			accessgrant.AccountID(xid.ID(accountID)),
			accessgrant.PassID(xid.ID(passID)),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.NotFound), fmsg.With("grant not found"))
		}
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return access.MapGrant(g)
}

func (r *Repository) ListAccountGrants(ctx context.Context, accountID account.AccountID) ([]*access.Grant, error) {
	gs, err := r.db.AccessGrant.Query().
		Where(accessgrant.AccountID(xid.ID(accountID))).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return dt.MapErr(gs, access.MapGrant)
}

type GrantFilter struct {
	Status    opt.Optional[string]
	PassID    opt.Optional[access.PassID]
	AccountID opt.Optional[account.AccountID]
}

func withMember(aq *ent.AccountQuery) {
	aq.WithAccountRoles(func(arq *ent.AccountRolesQuery) {
		arq.WithRole()
	})
}

func (r *Repository) ListGrants(ctx context.Context, filter GrantFilter, now time.Time) ([]*access.Grant, error) {
	q := r.db.AccessGrant.Query().
		WithAccount(withMember).
		WithPass()

	if filter.Status.OrZero() == access.GrantStatusRequested.String() {
		q.Order(ent.Asc(accessgrant.FieldRequestedAt))
	} else {
		q.Order(ent.Desc(accessgrant.FieldUpdatedAt))
	}

	if status, ok := filter.Status.Get(); ok {
		switch status {
		case "expired":
			q.Where(accessgrant.StatusEQ(accessgrant.StatusActive), accessgrant.ExpiresAtLTE(now))
		case "active":
			q.Where(accessgrant.StatusEQ(accessgrant.StatusActive), accessgrant.Or(
				accessgrant.ExpiresAtIsNil(),
				accessgrant.ExpiresAtGT(now),
			))
		default:
			q.Where(accessgrant.StatusEQ(accessgrant.Status(status)))
		}
	}
	filter.PassID.Call(func(id access.PassID) { q.Where(accessgrant.PassID(xid.ID(id))) })
	filter.AccountID.Call(func(id account.AccountID) { q.Where(accessgrant.AccountID(xid.ID(id))) })

	gs, err := q.All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return r.withDeciders(ctx, gs)
}

func (r *Repository) GetGrantDetailed(ctx context.Context, accountID account.AccountID, passID access.PassID) (*access.Grant, error) {
	g, err := r.db.AccessGrant.Query().
		Where(
			accessgrant.AccountID(xid.ID(accountID)),
			accessgrant.PassID(xid.ID(passID)),
		).
		WithAccount(withMember).
		WithPass().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.NotFound), fmsg.With("grant not found"))
		}
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	gs, err := r.withDeciders(ctx, []*ent.AccessGrant{g})
	if err != nil {
		return nil, err
	}

	return gs[0], nil
}

// withDeciders maps grants and attaches the profile of whoever decided each
// one. decided_by is a plain column rather than an edge so deleting a manager
// does not wipe the history of what they granted.
func (r *Repository) withDeciders(ctx context.Context, gs []*ent.AccessGrant) ([]*access.Grant, error) {
	ids := []xid.ID{}
	for _, g := range gs {
		if g.DecidedBy != nil {
			ids = append(ids, *g.DecidedBy)
		}
	}

	deciders := map[xid.ID]profile.Ref{}
	if len(ids) > 0 {
		accs, err := r.db.Account.Query().
			Where(ent_account.IDIn(ids...)).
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
			deciders[a.ID] = *ref
		}
	}

	out := make([]*access.Grant, 0, len(gs))
	for _, g := range gs {
		mapped, err := access.MapGrant(g)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		if g.DecidedBy != nil {
			if ref, ok := deciders[*g.DecidedBy]; ok {
				mapped.DecidedByMember = opt.New(ref)
			}
		}
		out = append(out, mapped)
	}

	return out, nil
}

func (r *Repository) DeleteGrant(ctx context.Context, id access.GrantID) error {
	if err := r.db.AccessGrant.DeleteOneID(xid.ID(id)).Exec(ctx); err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	return nil
}

// ListExpiringUnnotified finds active grants that lapse within the window and
// whose holder has not been warned yet.
func (r *Repository) ListExpiringUnnotified(ctx context.Context, now, until time.Time) ([]*access.Grant, error) {
	gs, err := r.db.AccessGrant.Query().
		Where(
			accessgrant.StatusEQ(accessgrant.StatusActive),
			accessgrant.ExpiresAtGT(now),
			accessgrant.ExpiresAtLTE(until),
			accessgrant.ExpiryNotifiedAtIsNil(),
		).
		WithPass().
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return dt.MapErr(gs, access.MapGrant)
}

func (r *Repository) MarkExpiryNotified(ctx context.Context, id access.GrantID, at time.Time) error {
	if err := r.db.AccessGrant.UpdateOneID(xid.ID(id)).SetExpiryNotifiedAt(at).Exec(ctx); err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	return nil
}

// HeldPassIDs returns the passes the account currently holds an effective
// grant for. Expiry is evaluated here so no background job is needed.
func (r *Repository) HeldPassIDs(ctx context.Context, accountID account.AccountID, now time.Time) (map[access.PassID]struct{}, error) {
	gs, err := r.db.AccessGrant.Query().
		Where(
			accessgrant.AccountID(xid.ID(accountID)),
			accessgrant.StatusEQ(accessgrant.StatusActive),
			accessgrant.Or(
				accessgrant.ExpiresAtIsNil(),
				accessgrant.ExpiresAtGT(now),
			),
		).
		Select(accessgrant.FieldPassID).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	held := make(map[access.PassID]struct{}, len(gs))
	for _, g := range gs {
		held[access.PassID(g.PassID)] = struct{}{}
	}

	return held, nil
}

func (r *Repository) EffectiveHolders(ctx context.Context, passIDs []access.PassID, now time.Time) (map[account.AccountID]struct{}, error) {
	holders := map[account.AccountID]struct{}{}
	if len(passIDs) == 0 {
		return holders, nil
	}

	ids := make([]xid.ID, len(passIDs))
	for i, id := range passIDs {
		ids[i] = xid.ID(id)
	}

	gs, err := r.db.AccessGrant.Query().
		Where(
			accessgrant.PassIDIn(ids...),
			accessgrant.StatusEQ(accessgrant.StatusActive),
			accessgrant.Or(
				accessgrant.ExpiresAtIsNil(),
				accessgrant.ExpiresAtGT(now),
			),
			accessgrant.HasAccountWith(ent_account.DeletedAtIsNil()),
		).
		Select(accessgrant.FieldAccountID).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	for _, g := range gs {
		holders[account.AccountID(g.AccountID)] = struct{}{}
	}

	return holders, nil
}

// FirstNames returns the first name members gave when requesting one of the
// passes, for requests still pending and grants still active.
func (r *Repository) FirstNames(ctx context.Context, passIDs []access.PassID) (map[account.AccountID]string, error) {
	names := map[account.AccountID]string{}
	if len(passIDs) == 0 {
		return names, nil
	}

	ids := make([]xid.ID, len(passIDs))
	for i, id := range passIDs {
		ids[i] = xid.ID(id)
	}

	gs, err := r.db.AccessGrant.Query().
		Where(
			accessgrant.PassIDIn(ids...),
			accessgrant.StatusIn(accessgrant.StatusRequested, accessgrant.StatusActive),
			accessgrant.FirstNameNotNil(),
			accessgrant.FirstNameNEQ(""),
		).
		Order(ent.Asc(accessgrant.FieldUpdatedAt)).
		Select(accessgrant.FieldAccountID, accessgrant.FieldFirstName).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	for _, g := range gs {
		if g.FirstName != nil {
			names[account.AccountID(g.AccountID)] = *g.FirstName
		}
	}

	return names, nil
}

// CategoryLocks maps every category covered by at least one pass, directly or
// through an ancestor, to the passes that unlock it. An installation without
// passes costs a single query that returns nothing.
func (r *Repository) CategoryLocks(ctx context.Context) (map[category.CategoryID][]access.PassRef, error) {
	cached, generation, ok := r.locks.get()
	if ok {
		return cached, nil
	}

	locks, err := r.loadCategoryLocks(ctx)
	if err != nil {
		return nil, err
	}

	r.locks.set(generation, locks)

	return locks, nil
}

func (r *Repository) loadCategoryLocks(ctx context.Context) (map[category.CategoryID][]access.PassRef, error) {
	passes, err := r.db.AccessPass.Query().
		Where(accesspass.HasCategories()).
		WithCategories(func(cq *ent.CategoryQuery) { cq.Select(ent_category.FieldID) }).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if len(passes) == 0 {
		return map[category.CategoryID][]access.PassRef{}, nil
	}

	direct := map[xid.ID][]access.PassRef{}
	for _, p := range passes {
		ref := access.MapPassRef(p)
		for _, c := range p.Edges.Categories {
			direct[c.ID] = append(direct[c.ID], ref)
		}
	}

	cats, err := r.db.Category.Query().
		Select(ent_category.FieldID, ent_category.FieldParentCategoryID).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	parents := make(map[xid.ID]xid.ID, len(cats))
	for _, c := range cats {
		parents[c.ID] = c.ParentCategoryID
	}

	return ResolveCategoryLocks(parents, direct), nil
}

// DriveFolderLocks maps each registered Drive folder covered by a pass to the
// passes that unlock it. Folders have no hierarchy here, so nothing inherits.
// HiddenCategories returns every category an administrator has hidden, along
// with all of their descendants.
func (r *Repository) HiddenCategories(ctx context.Context) (map[category.CategoryID]struct{}, error) {
	cached, generation, ok := r.hidden.get()
	if ok {
		return cached, nil
	}

	cats, err := r.db.Category.Query().
		Select(ent_category.FieldID, ent_category.FieldParentCategoryID, ent_category.FieldHidden).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	parents := make(map[xid.ID]xid.ID, len(cats))
	direct := map[xid.ID]struct{}{}
	for _, c := range cats {
		parents[c.ID] = c.ParentCategoryID
		if c.Hidden {
			direct[c.ID] = struct{}{}
		}
	}

	hidden := ResolveHiddenCategories(parents, direct)

	r.hidden.set(generation, hidden)

	return hidden, nil
}

func ResolveHiddenCategories(parents map[xid.ID]xid.ID, direct map[xid.ID]struct{}) map[category.CategoryID]struct{} {
	out := map[category.CategoryID]struct{}{}
	if len(direct) == 0 {
		return out
	}

	for id := range parents {
		cursor := id
		for depth := 0; !cursor.IsNil() && depth <= category.MaxCategoryDepth+1; depth++ {
			if _, ok := direct[cursor]; ok {
				out[category.CategoryID(id)] = struct{}{}
				break
			}
			cursor = parents[cursor]
		}
	}

	return out
}

// PostHidden reports whether a post, thread or reply, sits under a hidden
// category.
func (r *Repository) PostHidden(ctx context.Context, postID xid.ID) (bool, error) {
	hidden, err := r.HiddenCategories(ctx)
	if err != nil {
		return false, err
	}
	if len(hidden) == 0 {
		return false, nil
	}

	owners, err := r.PostThreads(ctx, postID)
	if err != nil {
		return false, err
	}

	_, ok := hidden[category.CategoryID(owners[postID].CategoryID)]

	return ok, nil
}

func (r *Repository) DriveFolderLocks(ctx context.Context) (map[xid.ID][]access.PassRef, error) {
	passes, err := r.db.AccessPass.Query().
		Where(accesspass.HasDriveFolders()).
		WithDriveFolders(func(dq *ent.DriveFolderQuery) { dq.Select(ent_drivefolder.FieldID) }).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := map[xid.ID][]access.PassRef{}
	for _, p := range passes {
		ref := access.MapPassRef(p)
		for _, f := range p.Edges.DriveFolders {
			out[f.ID] = append(out[f.ID], ref)
		}
	}

	return out, nil
}

// ResolveCategoryLocks walks each category up to its root and collects the
// passes attached anywhere along the way.
func ResolveCategoryLocks(parents map[xid.ID]xid.ID, direct map[xid.ID][]access.PassRef) map[category.CategoryID][]access.PassRef {
	out := map[category.CategoryID][]access.PassRef{}

	for id := range parents {
		var refs []access.PassRef
		seen := map[access.PassID]struct{}{}

		cursor := id
		for depth := 0; !cursor.IsNil() && depth <= category.MaxCategoryDepth+1; depth++ {
			for _, ref := range direct[cursor] {
				if _, dup := seen[ref.ID]; dup {
					continue
				}
				seen[ref.ID] = struct{}{}
				refs = append(refs, ref)
			}
			cursor = parents[cursor]
		}

		if len(refs) > 0 {
			out[category.CategoryID(id)] = refs
		}
	}

	return out
}

// PostOwnership is what an access decision needs to know about a post: the
// thread author, who may always read their own thread, and its category.
type PostOwnership struct {
	ThreadID     xid.ID
	ThreadAuthor account.AccountID
	CategoryID   xid.ID
}

// PostThreads resolves posts, threads or replies alike, to the thread they
// belong to. Unknown IDs are absent from the result.
func (r *Repository) PostThreads(ctx context.Context, ids ...xid.ID) (map[xid.ID]PostOwnership, error) {
	posts, err := r.db.Post.Query().
		Where(ent_post.IDIn(ids...)).
		Select(ent_post.FieldID, ent_post.FieldRootPostID, ent_post.FieldCategoryID, ent_post.FieldAccountPosts).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	rootIDs := []xid.ID{}
	for _, p := range posts {
		if p.RootPostID != nil && !p.RootPostID.IsNil() {
			rootIDs = append(rootIDs, *p.RootPostID)
		}
	}

	roots := map[xid.ID]*ent.Post{}
	if len(rootIDs) > 0 {
		rs, err := r.db.Post.Query().
			Where(ent_post.IDIn(rootIDs...)).
			Select(ent_post.FieldID, ent_post.FieldCategoryID, ent_post.FieldAccountPosts).
			All(ctx)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		for _, root := range rs {
			roots[root.ID] = root
		}
	}

	out := make(map[xid.ID]PostOwnership, len(posts))
	for _, p := range posts {
		thread := p
		if p.RootPostID != nil && !p.RootPostID.IsNil() {
			root, ok := roots[*p.RootPostID]
			if !ok {
				continue
			}
			thread = root
		}

		out[p.ID] = PostOwnership{
			ThreadID:     thread.ID,
			ThreadAuthor: account.AccountID(thread.AccountPosts),
			CategoryID:   thread.CategoryID,
		}
	}

	return out, nil
}

// LinkReferences describes where a link was found: the posts that carry it as
// their preview or mention it in their text, and whether any library page does.
type LinkReferences struct {
	Posts    []xid.ID
	HasNodes bool
}

func (r *Repository) LinkReferences(ctx context.Context, linkIDs ...xid.ID) (map[xid.ID]LinkReferences, error) {
	out := map[xid.ID]LinkReferences{}
	if len(linkIDs) == 0 {
		return out, nil
	}

	links, err := r.db.Link.Query().
		Where(ent_link.IDIn(linkIDs...)).
		Select(ent_link.FieldID).
		WithPosts(func(pq *ent.PostQuery) { pq.Select(ent_post.FieldID, ent_post.FieldLinkID) }).
		WithPostContentReferences(func(pq *ent.PostQuery) { pq.Select(ent_post.FieldID) }).
		WithNodes(func(nq *ent.NodeQuery) { nq.Select(ent_node.FieldID, ent_node.FieldLinkID) }).
		WithNodeContentReferences(func(nq *ent.NodeQuery) { nq.Select(ent_node.FieldID) }).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	for _, l := range links {
		refs := LinkReferences{
			HasNodes: len(l.Edges.Nodes) > 0 || len(l.Edges.NodeContentReferences) > 0,
		}
		for _, p := range l.Edges.Posts {
			refs.Posts = append(refs.Posts, p.ID)
		}
		for _, p := range l.Edges.PostContentReferences {
			refs.Posts = append(refs.Posts, p.ID)
		}
		out[l.ID] = refs
	}

	return out, nil
}

// AssetPosts lists the posts an asset is attached to, either directly or
// through the original it was derived from, such as a resized image.
func (r *Repository) AssetPosts(ctx context.Context, assetID xid.ID) ([]xid.ID, error) {
	ids, err := r.db.Post.Query().
		Where(ent_post.HasAssetsWith(ent_asset.Or(
			ent_asset.ID(assetID),
			ent_asset.HasAssetsWith(ent_asset.ID(assetID)),
		))).
		IDs(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return ids, nil
}

const referenceAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func newReferenceCode(passName string) (string, error) {
	prefix := strings.Builder{}
	for _, r := range passName {
		if prefix.Len() >= 4 {
			break
		}
		if r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
			prefix.WriteRune(unicode.ToUpper(r))
			continue
		}
		if prefix.Len() > 0 {
			break
		}
	}
	if prefix.Len() == 0 {
		prefix.WriteString("SD")
	}

	suffix := make([]byte, 4)
	for i := range suffix {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(referenceAlphabet))))
		if err != nil {
			return "", err
		}
		suffix[i] = referenceAlphabet[n.Int64()]
	}

	return prefix.String() + "-" + string(suffix), nil
}

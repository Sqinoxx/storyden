package push_subscription

import (
	"context"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/internal/ent"
	ent_push "github.com/Southclaws/storyden/internal/ent/pushsubscription"
)

type Subscription struct {
	ID        xid.ID
	AccountID account.AccountID
	Endpoint  string
	P256dh    string
	Auth      string
	UserAgent string
	CreatedAt time.Time
}

type Repository struct {
	db *ent.Client
}

func New(db *ent.Client) *Repository {
	return &Repository{db: db}
}

func mapSubscription(in *ent.PushSubscription) *Subscription {
	return &Subscription{
		ID:        in.ID,
		AccountID: account.AccountID(in.AccountID),
		Endpoint:  in.Endpoint,
		P256dh:    in.P256dh,
		Auth:      in.Auth,
		UserAgent: in.UserAgent,
		CreatedAt: in.CreatedAt,
	}
}

func (r *Repository) Upsert(ctx context.Context, accountID account.AccountID, endpoint, p256dh, auth, userAgent string) (*Subscription, error) {
	id, err := r.db.PushSubscription.Create().
		SetAccountID(xid.ID(accountID)).
		SetEndpoint(endpoint).
		SetP256dh(p256dh).
		SetAuth(auth).
		SetUserAgent(userAgent).
		OnConflictColumns(ent_push.FieldEndpoint).
		Update(func(u *ent.PushSubscriptionUpsert) {
			u.SetAccountID(xid.ID(accountID))
			u.SetP256dh(p256dh)
			u.SetAuth(auth)
			u.SetUserAgent(userAgent)
			u.UpdateUpdatedAt()
		}).
		ID(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	s, err := r.db.PushSubscription.Get(ctx, id)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return mapSubscription(s), nil
}

func (r *Repository) Delete(ctx context.Context, accountID account.AccountID, endpoint string) error {
	_, err := r.db.PushSubscription.Delete().
		Where(
			ent_push.AccountID(xid.ID(accountID)),
			ent_push.Endpoint(endpoint),
		).
		Exec(ctx)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	return nil
}

func (r *Repository) DeleteByID(ctx context.Context, id xid.ID) error {
	err := r.db.PushSubscription.DeleteOneID(id).Exec(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return fault.Wrap(err, fctx.With(ctx))
	}
	return nil
}

func (r *Repository) DeleteAll(ctx context.Context) (int, error) {
	n, err := r.db.PushSubscription.Delete().Exec(ctx)
	if err != nil {
		return 0, fault.Wrap(err, fctx.With(ctx))
	}
	return n, nil
}

func (r *Repository) ListByAccount(ctx context.Context, accountID account.AccountID) ([]*Subscription, error) {
	rows, err := r.db.PushSubscription.Query().
		Where(ent_push.AccountID(xid.ID(accountID))).
		Order(ent.Desc(ent_push.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make([]*Subscription, len(rows))
	for i, row := range rows {
		out[i] = mapSubscription(row)
	}
	return out, nil
}

func (r *Repository) Prune(ctx context.Context, accountID account.AccountID, keep int) error {
	stale, err := r.db.PushSubscription.Query().
		Where(ent_push.AccountID(xid.ID(accountID))).
		Order(ent.Desc(ent_push.FieldUpdatedAt), ent.Desc(ent_push.FieldID)).
		Offset(keep).
		Limit(1000).
		IDs(ctx)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	if len(stale) == 0 {
		return nil
	}

	_, err = r.db.PushSubscription.Delete().
		Where(ent_push.IDIn(stale...)).
		Exec(ctx)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	return nil
}

func (r *Repository) Touch(ctx context.Context, id xid.ID) error {
	err := r.db.PushSubscription.UpdateOneID(id).SetLastUsedAt(time.Now()).Exec(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return fault.Wrap(err, fctx.With(ctx))
	}
	return nil
}

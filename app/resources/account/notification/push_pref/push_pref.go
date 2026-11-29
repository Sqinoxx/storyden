package push_pref

import (
	"context"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/ftag"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/account/notification"
	"github.com/Southclaws/storyden/internal/ent"
)

type Repository struct {
	db *ent.Client
}

func New(db *ent.Client) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Get(ctx context.Context, accountID account.AccountID) (notification.PushPreferences, error) {
	acc, err := r.db.Account.Get(ctx, xid.ID(accountID))
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.NotFound))
		}
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if acc.PushPreferences == nil {
		return notification.PushPreferences{}, nil
	}

	return notification.PushPreferences(acc.PushPreferences), nil
}

func (r *Repository) Set(ctx context.Context, accountID account.AccountID, prefs notification.PushPreferences) error {
	err := r.db.Account.UpdateOneID(xid.ID(accountID)).
		SetPushPreferences(map[string]bool(prefs)).
		Exec(ctx)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	return nil
}

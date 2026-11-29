package push

import (
	"context"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/fmsg"
	"github.com/Southclaws/fault/ftag"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/account/account_querier"
	"github.com/Southclaws/storyden/app/resources/account/notification"
	"github.com/Southclaws/storyden/app/resources/account/notification/push_pref"
	"github.com/Southclaws/storyden/app/resources/account/push_subscription"
)

const MaxDevicesPerAccount = 10

var ErrNotPermitted = fault.New("not permitted to receive this notification")

type Preference struct {
	Event   notification.Event
	Enabled bool
	Default bool
	Locked  bool
}

type PreferenceGroup struct {
	ID          notification.PushGroup
	Preferences []Preference
}

type Change struct {
	Event   notification.Event
	Enabled bool
}

type Settings struct {
	prefs          *push_pref.Repository
	subs           *push_subscription.Repository
	accountQuerier *account_querier.Querier
}

func NewSettings(
	prefs *push_pref.Repository,
	subs *push_subscription.Repository,
	accountQuerier *account_querier.Querier,
) *Settings {
	return &Settings{prefs: prefs, subs: subs, accountQuerier: accountQuerier}
}

func (s *Settings) Preferences(ctx context.Context, accountID account.AccountID) ([]PreferenceGroup, error) {
	acc, err := s.accountQuerier.GetByID(ctx, accountID)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	stored, err := s.prefs.Get(ctx, accountID)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	perms := acc.Roles.Permissions()

	groups := []PreferenceGroup{}
	index := map[notification.PushGroup]int{}

	for _, c := range notification.PushCatalog {
		if !c.Permitted(perms) {
			continue
		}

		i, ok := index[c.Group]
		if !ok {
			i = len(groups)
			index[c.Group] = i
			groups = append(groups, PreferenceGroup{ID: c.Group})
		}

		groups[i].Preferences = append(groups[i].Preferences, Preference{
			Event:   c.Event,
			Enabled: stored.Enabled(c),
			Default: c.Default,
			Locked:  c.Locked,
		})
	}

	return groups, nil
}

func (s *Settings) Update(ctx context.Context, accountID account.AccountID, changes []Change) ([]PreferenceGroup, error) {
	acc, err := s.accountQuerier.GetByID(ctx, accountID)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	perms := acc.Roles.Permissions()

	stored, err := s.prefs.Get(ctx, accountID)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	for _, ch := range changes {
		c, ok := notification.LookupPushCatalog(ch.Event)
		if !ok || !c.Permitted(perms) {
			return nil, fault.Wrap(ErrNotPermitted,
				fctx.With(ctx),
				ftag.With(ftag.PermissionDenied),
				fmsg.WithDesc("not permitted", "Diese Benachrichtigung steht dir nicht zur Verfügung."))
		}
		if c.Locked {
			continue
		}
		if ch.Enabled == c.Default {
			delete(stored, c.Event.String())
		} else {
			stored[c.Event.String()] = ch.Enabled
		}
	}

	if err := s.prefs.Set(ctx, accountID, stored); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return s.Preferences(ctx, accountID)
}

func (s *Settings) Subscribe(ctx context.Context, accountID account.AccountID, endpoint, p256dh, auth, userAgent string) error {
	if endpoint == "" || p256dh == "" || auth == "" || len(p256dh) > maxKeyLength || len(auth) > maxKeyLength {
		return fault.New("incomplete push subscription", fctx.With(ctx), ftag.With(ftag.InvalidArgument))
	}

	if !ValidEndpoint(endpoint) {
		return fault.New("unsupported push service",
			fctx.With(ctx),
			ftag.With(ftag.InvalidArgument),
			fmsg.WithDesc("unsupported push service", "Dieser Push-Dienst wird nicht unterstützt."))
	}

	if _, err := s.subs.Upsert(ctx, accountID, endpoint, p256dh, auth, userAgent); err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	if err := s.subs.Prune(ctx, accountID, MaxDevicesPerAccount); err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	return nil
}

func (s *Settings) Unsubscribe(ctx context.Context, accountID account.AccountID, endpoint string) error {
	if err := s.subs.Delete(ctx, accountID, endpoint); err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	return nil
}

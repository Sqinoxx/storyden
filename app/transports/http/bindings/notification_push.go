package bindings

import (
	"context"

	"github.com/Southclaws/dt"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/ftag"

	"github.com/Southclaws/storyden/app/resources/account/notification"
	"github.com/Southclaws/storyden/app/services/authentication/session"
	"github.com/Southclaws/storyden/app/services/notification/push"
	"github.com/Southclaws/storyden/app/services/reqinfo"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
)

type NotificationPush struct {
	keys     *push.Keys
	settings *push.Settings
}

func NewNotificationPush(keys *push.Keys, settings *push.Settings) NotificationPush {
	return NotificationPush{keys: keys, settings: settings}
}

func (h *NotificationPush) NotificationPushConfigGet(ctx context.Context, request openapi.NotificationPushConfigGetRequestObject) (openapi.NotificationPushConfigGetResponseObject, error) {
	if _, err := session.GetAccountID(ctx); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if !h.keys.Enabled() {
		return openapi.NotificationPushConfigGet200JSONResponse{
			NotificationPushConfigGetOKJSONResponse: openapi.NotificationPushConfigGetOKJSONResponse{Enabled: false},
		}, nil
	}

	keys, err := h.keys.Get(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.NotificationPushConfigGet200JSONResponse{
		NotificationPushConfigGetOKJSONResponse: openapi.NotificationPushConfigGetOKJSONResponse{
			Enabled:        true,
			VapidPublicKey: keys.PublicKey,
		},
	}, nil
}

func (h *NotificationPush) NotificationPushSubscribe(ctx context.Context, request openapi.NotificationPushSubscribeRequestObject) (openapi.NotificationPushSubscribeResponseObject, error) {
	accountID, err := session.GetAccountID(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if !h.keys.Enabled() {
		return nil, fault.New("push notifications are disabled", fctx.With(ctx), ftag.With(ftag.InvalidArgument))
	}

	err = h.settings.Subscribe(ctx, accountID,
		request.Body.Endpoint,
		request.Body.Keys.P256dh,
		request.Body.Keys.Auth,
		reqinfo.GetDeviceName(ctx),
	)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.NotificationPushSubscribe200Response{}, nil
}

func (h *NotificationPush) NotificationPushUnsubscribe(ctx context.Context, request openapi.NotificationPushUnsubscribeRequestObject) (openapi.NotificationPushUnsubscribeResponseObject, error) {
	accountID, err := session.GetAccountID(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if err := h.settings.Unsubscribe(ctx, accountID, request.Body.Endpoint); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.NotificationPushUnsubscribe200Response{}, nil
}

func (h *NotificationPush) NotificationPreferencesGet(ctx context.Context, request openapi.NotificationPreferencesGetRequestObject) (openapi.NotificationPreferencesGetResponseObject, error) {
	accountID, err := session.GetAccountID(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	groups, err := h.settings.Preferences(ctx, accountID)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.NotificationPreferencesGet200JSONResponse{
		NotificationPreferencesOKJSONResponse: serialisePreferences(groups),
	}, nil
}

func (h *NotificationPush) NotificationPreferencesUpdate(ctx context.Context, request openapi.NotificationPreferencesUpdateRequestObject) (openapi.NotificationPreferencesUpdateResponseObject, error) {
	accountID, err := session.GetAccountID(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	changes, err := dt.MapErr(request.Body.Preferences, func(m openapi.NotificationPreferenceMutation) (push.Change, error) {
		e, err := notification.NewEvent(string(m.Event))
		if err != nil {
			return push.Change{}, fault.Wrap(err, ftag.With(ftag.InvalidArgument))
		}
		return push.Change{Event: e, Enabled: m.Enabled}, nil
	})
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	groups, err := h.settings.Update(ctx, accountID, changes)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.NotificationPreferencesUpdate200JSONResponse{
		NotificationPreferencesOKJSONResponse: serialisePreferences(groups),
	}, nil
}

func serialisePreferences(groups []push.PreferenceGroup) openapi.NotificationPreferencesOKJSONResponse {
	return openapi.NotificationPreferencesOKJSONResponse{
		Groups: dt.Map(groups, func(g push.PreferenceGroup) openapi.NotificationPreferenceGroup {
			return openapi.NotificationPreferenceGroup{
				Id: openapi.NotificationPreferenceGroupID(g.ID),
				Preferences: dt.Map(g.Preferences, func(p push.Preference) openapi.NotificationPreference {
					return openapi.NotificationPreference{
						Event:   openapi.NotificationEvent(p.Event.String()),
						Enabled: p.Enabled,
						Default: p.Default,
						Locked:  p.Locked,
					}
				}),
			}
		}),
	}
}

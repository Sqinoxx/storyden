package push

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/account/account_querier"
	"github.com/Southclaws/storyden/app/resources/account/notification"
	"github.com/Southclaws/storyden/app/resources/account/notification/notify_querier"
	"github.com/Southclaws/storyden/app/resources/account/notification/push_pref"
	"github.com/Southclaws/storyden/app/resources/account/push_subscription"
)

const deliveryTimeout = 10 * time.Second

type Sender struct {
	logger         *slog.Logger
	keys           *Keys
	transport      Transport
	subs           *push_subscription.Repository
	prefs          *push_pref.Repository
	accountQuerier *account_querier.Querier
	notifyQuerier  *notify_querier.Querier
}

func NewSender(
	logger *slog.Logger,
	keys *Keys,
	transport Transport,
	subs *push_subscription.Repository,
	prefs *push_pref.Repository,
	accountQuerier *account_querier.Querier,
	notifyQuerier *notify_querier.Querier,
) *Sender {
	return &Sender{
		logger:         logger,
		keys:           keys,
		transport:      transport,
		subs:           subs,
		prefs:          prefs,
		accountQuerier: accountQuerier,
		notifyQuerier:  notifyQuerier,
	}
}

func (s *Sender) Dispatch(ctx context.Context, targetID account.AccountID, ref *notification.NotificationRef) error {
	if !s.keys.Enabled() {
		return nil
	}

	entry, ok := notification.LookupPushCatalog(ref.Event)
	if !ok {
		return nil
	}

	acc, err := s.accountQuerier.GetByID(ctx, targetID)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	if acc.IsSuspended() || !entry.Permitted(acc.Roles.Permissions()) {
		return nil
	}

	prefs, err := s.prefs.Get(ctx, targetID)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	if !prefs.Enabled(entry) {
		return nil
	}

	subs, err := s.subs.ListByAccount(ctx, targetID)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	if len(subs) == 0 {
		return nil
	}

	n, ok, err := s.notifyQuerier.Hydrate(ctx, ref)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	if !ok {
		return nil
	}

	msg := BuildMessage(n)
	topic := TopicFor(msg.Tag)

	payload, err := json.Marshal(msg)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	keys, err := s.keys.Get(ctx)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	for _, sub := range subs {
		sendCtx, cancel := context.WithTimeout(ctx, deliveryTimeout)
		status, err := s.transport.Send(sendCtx, Delivery{
			Target:  Target{Endpoint: sub.Endpoint, P256dh: sub.P256dh, Auth: sub.Auth},
			Payload: payload,
			Topic:   topic,
			Keys:    keys,
			Subject: s.keys.Subject(),
		})
		cancel()
		if err != nil {
			s.logger.Warn("failed to deliver push notification",
				slog.String("subscription_id", sub.ID.String()),
				slog.String("error", err.Error()))
			continue
		}

		switch {
		case status == http.StatusNotFound || status == http.StatusGone:
			if err := s.subs.DeleteByID(ctx, sub.ID); err != nil {
				s.logger.Warn("failed to remove expired push subscription",
					slog.String("subscription_id", sub.ID.String()),
					slog.String("error", err.Error()))
			}
		case status >= 200 && status < 300:
			if err := s.subs.Touch(ctx, sub.ID); err != nil {
				s.logger.Warn("failed to touch push subscription", slog.String("error", err.Error()))
			}
		default:
			s.logger.Warn("push service rejected notification",
				slog.String("subscription_id", sub.ID.String()),
				slog.Int("status", status))
		}
	}

	return nil
}

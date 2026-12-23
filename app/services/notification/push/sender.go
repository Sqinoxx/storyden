package push

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"golang.org/x/sync/errgroup"

	"github.com/Southclaws/storyden/app/resources/access/access_repo"
	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/account/account_querier"
	"github.com/Southclaws/storyden/app/resources/account/notification"
	"github.com/Southclaws/storyden/app/resources/account/notification/notify_querier"
	"github.com/Southclaws/storyden/app/resources/account/notification/push_pref"
	"github.com/Southclaws/storyden/app/resources/account/push_subscription"
	"github.com/Southclaws/storyden/app/resources/datagraph"
	"github.com/Southclaws/storyden/app/resources/rbac"
	"github.com/Southclaws/storyden/app/services/analytics"
)

const (
	deliveryTimeout     = 10 * time.Second
	deliveryConcurrency = 4
	defaultRetryDelay   = time.Second
	maxRetryDelay       = 3 * time.Second
)

type Sender struct {
	logger         *slog.Logger
	keys           *Keys
	transport      Transport
	subs           *push_subscription.Repository
	prefs          *push_pref.Repository
	accountQuerier *account_querier.Querier
	notifyQuerier  *notify_querier.Querier
	accessRepo     *access_repo.Repository
	usage          *analytics.Collector
}

func NewSender(
	logger *slog.Logger,
	keys *Keys,
	transport Transport,
	subs *push_subscription.Repository,
	prefs *push_pref.Repository,
	accountQuerier *account_querier.Querier,
	notifyQuerier *notify_querier.Querier,
	accessRepo *access_repo.Repository,
	usage *analytics.Collector,
) *Sender {
	return &Sender{
		logger:         logger,
		keys:           keys,
		transport:      transport,
		subs:           subs,
		prefs:          prefs,
		accountQuerier: accountQuerier,
		notifyQuerier:  notifyQuerier,
		accessRepo:     accessRepo,
		usage:          usage,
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

	permissions := acc.Roles.Permissions()

	if acc.IsSuspended() || !entry.Permitted(permissions) {
		return nil
	}

	if item, ok := ref.ItemRef.Get(); ok && item.Kind == datagraph.KindPost && !permissions.HasAny(rbac.PermissionAdministrator) {
		hidden, err := s.accessRepo.PostHidden(ctx, item.ID)
		if err != nil {
			return fault.Wrap(err, fctx.With(ctx))
		}
		if hidden {
			return nil
		}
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

	d := Delivery{
		Payload: payload,
		Topic:   topic,
		Keys:    keys,
		Subject: s.keys.Subject(),
	}

	var g errgroup.Group
	g.SetLimit(deliveryConcurrency)
	for _, sub := range subs {
		g.Go(func() error {
			s.usage.Push(ctx, ref.Event.String(), s.deliver(ctx, sub, d))
			return nil
		})
	}
	_ = g.Wait()

	return nil
}

func (s *Sender) deliver(ctx context.Context, sub *push_subscription.Subscription, d Delivery) bool {
	d.Target = Target{Endpoint: sub.Endpoint, P256dh: sub.P256dh, Auth: sub.Auth}

	resp, err := s.send(ctx, d)
	if transient(resp, err) {
		select {
		case <-ctx.Done():
			return false
		case <-time.After(retryDelay(resp)):
		}
		resp, err = s.send(ctx, d)
	}

	if err != nil {
		s.logger.Warn("failed to deliver push notification",
			slog.String("subscription_id", sub.ID.String()),
			slog.String("error", err.Error()))
		return false
	}

	switch {
	case resp.Status == http.StatusNotFound || resp.Status == http.StatusGone:
		if err := s.subs.DeleteByID(ctx, sub.ID); err != nil {
			s.logger.Warn("failed to remove expired push subscription",
				slog.String("subscription_id", sub.ID.String()),
				slog.String("error", err.Error()))
		}
	case resp.Status >= 200 && resp.Status < 300:
		if err := s.subs.Touch(ctx, sub.ID); err != nil {
			s.logger.Warn("failed to touch push subscription", slog.String("error", err.Error()))
		}
		return true
	default:
		s.logger.Warn("push service rejected notification",
			slog.String("subscription_id", sub.ID.String()),
			slog.String("user_agent", sub.UserAgent),
			slog.Int("status", resp.Status),
			slog.String("reason", resp.Reason))
	}

	return false
}

func (s *Sender) send(ctx context.Context, d Delivery) (Response, error) {
	sendCtx, cancel := context.WithTimeout(ctx, deliveryTimeout)
	defer cancel()
	return s.transport.Send(sendCtx, d)
}

func transient(resp Response, err error) bool {
	if err != nil {
		return true
	}
	return resp.Status == http.StatusTooManyRequests || resp.Status >= 500
}

func retryDelay(resp Response) time.Duration {
	if resp.RetryAfter <= 0 {
		return defaultRetryDelay
	}
	return min(resp.RetryAfter, maxRetryDelay)
}

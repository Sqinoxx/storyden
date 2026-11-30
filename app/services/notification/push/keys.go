package push

import (
	"context"
	"errors"
	"log/slog"
	"net/url"
	"strings"
	"sync"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"

	"github.com/Southclaws/storyden/app/resources/account/push_subscription"
	"github.com/Southclaws/storyden/internal/config"
)

type VAPID struct {
	PublicKey  string
	PrivateKey string
}

type Keys struct {
	logger *slog.Logger
	cfg    config.Config
	store  *push_subscription.KeyStore
	subs   *push_subscription.Repository

	mu     sync.Mutex
	cached *VAPID
}

func NewKeys(logger *slog.Logger, cfg config.Config, store *push_subscription.KeyStore, subs *push_subscription.Repository) *Keys {
	return &Keys{logger: logger, cfg: cfg, store: store, subs: subs}
}

func (k *Keys) Enabled() bool {
	return k.cfg.PushNotificationsEnabled
}

func (k *Keys) Subject() string {
	return normaliseSubject(k.cfg.PushVAPIDSubject, k.cfg.PublicWebAddress)
}

// webpush-go prefixes everything that is not an https: URL with "mailto:".
func normaliseSubject(configured string, public url.URL) string {
	s := strings.TrimSpace(configured)
	if s != "" {
		lower := strings.ToLower(s)
		if strings.HasPrefix(lower, "mailto:") {
			return strings.TrimSpace(s[len("mailto:"):])
		}
		if strings.HasPrefix(lower, "https:") || strings.Contains(s, "@") {
			return s
		}
	}

	if public.Scheme == "https" && public.Host != "" {
		return "https://" + public.Host
	}

	host := public.Hostname()
	if host == "" || !strings.Contains(host, ".") {
		host = "example.com"
	}
	return "noreply@" + host
}

func (k *Keys) Get(ctx context.Context) (VAPID, error) {
	k.mu.Lock()
	defer k.mu.Unlock()

	if k.cached != nil {
		return *k.cached, nil
	}

	if k.cfg.PushVAPIDPublicKey != "" && k.cfg.PushVAPIDPrivateKey != "" {
		k.cached = &VAPID{PublicKey: k.cfg.PushVAPIDPublicKey, PrivateKey: k.cfg.PushVAPIDPrivateKey}
		return *k.cached, nil
	}

	stored, ok, err := k.store.Load(ctx)
	if errors.Is(err, push_subscription.ErrUndecryptable) {
		return k.regenerate(ctx)
	}
	if err != nil {
		return VAPID{}, fault.Wrap(err, fctx.With(ctx))
	}

	if !ok {
		priv, pub, err := webpush.GenerateVAPIDKeys()
		if err != nil {
			return VAPID{}, fault.Wrap(err, fctx.With(ctx))
		}

		if err := k.store.Store(ctx, push_subscription.VAPIDKeys{PublicKey: pub, PrivateKey: priv}); err != nil {
			return VAPID{}, fault.Wrap(err, fctx.With(ctx))
		}

		stored, ok, err = k.store.Load(ctx)
		if err != nil {
			return VAPID{}, fault.Wrap(err, fctx.With(ctx))
		}
		if !ok {
			return VAPID{}, fault.New("vapid keys missing after store", fctx.With(ctx))
		}
	}

	k.cached = &VAPID{PublicKey: stored.PublicKey, PrivateKey: stored.PrivateKey}
	return *k.cached, nil
}

func (k *Keys) regenerate(ctx context.Context) (VAPID, error) {
	priv, pub, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		return VAPID{}, fault.Wrap(err, fctx.With(ctx))
	}

	if err := k.store.Replace(ctx, push_subscription.VAPIDKeys{PublicKey: pub, PrivateKey: priv}); err != nil {
		return VAPID{}, fault.Wrap(err, fctx.With(ctx))
	}

	removed, err := k.subs.DeleteAll(ctx)
	if err != nil {
		return VAPID{}, fault.Wrap(err, fctx.With(ctx))
	}

	k.logger.Warn("stored VAPID key could not be decrypted (JWT_SECRET changed?), generated a new key pair and removed subscriptions bound to the old one",
		slog.Int("removed_subscriptions", removed))

	k.cached = &VAPID{PublicKey: pub, PrivateKey: priv}
	return *k.cached, nil
}

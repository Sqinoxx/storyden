package push

import (
	"context"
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
	cfg   config.Config
	store *push_subscription.KeyStore

	mu     sync.Mutex
	cached *VAPID
}

func NewKeys(cfg config.Config, store *push_subscription.KeyStore) *Keys {
	return &Keys{cfg: cfg, store: store}
}

func (k *Keys) Enabled() bool {
	return k.cfg.PushNotificationsEnabled
}

func (k *Keys) Subject() string {
	if k.cfg.PushVAPIDSubject != "" {
		return k.cfg.PushVAPIDSubject
	}
	return k.cfg.PublicWebAddress.String()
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

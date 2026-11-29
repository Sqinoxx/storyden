package push

import (
	"context"
	"io"
	"net/http"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
)

type Target struct {
	Endpoint string
	P256dh   string
	Auth     string
}

type Delivery struct {
	Target  Target
	Payload []byte
	Topic   string
	Keys    VAPID
	Subject string
}

type Transport interface {
	Send(ctx context.Context, d Delivery) (status int, err error)
}

type WebPushTransport struct {
	client *http.Client
}

func NewTransport() Transport {
	return &WebPushTransport{
		client: &http.Client{
			Timeout: 15 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (t *WebPushTransport) Send(ctx context.Context, d Delivery) (int, error) {
	resp, err := webpush.SendNotificationWithContext(ctx, d.Payload, &webpush.Subscription{
		Endpoint: d.Target.Endpoint,
		Keys: webpush.Keys{
			P256dh: d.Target.P256dh,
			Auth:   d.Target.Auth,
		},
	}, &webpush.Options{
		HTTPClient:      t.client,
		Subscriber:      d.Subject,
		Topic:           d.Topic,
		TTL:             60 * 60 * 24,
		Urgency:         webpush.UrgencyNormal,
		VAPIDPublicKey:  d.Keys.PublicKey,
		VAPIDPrivateKey: d.Keys.PrivateKey,
	})
	if err != nil {
		return 0, fault.Wrap(err, fctx.With(ctx))
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)

	return resp.StatusCode, nil
}

package push

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"strings"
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

type Response struct {
	Status     int
	Reason     string
	RetryAfter time.Duration
}

type Transport interface {
	Send(ctx context.Context, d Delivery) (Response, error)
}

const maxReasonLength = 256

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

func (t *WebPushTransport) Send(ctx context.Context, d Delivery) (Response, error) {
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
		return Response{}, fault.Wrap(err, fctx.With(ctx))
	}
	defer resp.Body.Close()

	out := Response{Status: resp.StatusCode, RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After"))}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, maxReasonLength))
		out.Reason = strings.TrimSpace(string(b))
	}
	_, _ = io.Copy(io.Discard, resp.Body)

	return out, nil
}

func parseRetryAfter(v string) time.Duration {
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second
	}
	if at, err := http.ParseTime(v); err == nil {
		if d := time.Until(at); d > 0 {
			return d
		}
	}
	return 0
}

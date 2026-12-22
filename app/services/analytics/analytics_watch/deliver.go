package analytics_watch

import (
	"context"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/opt"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/account/notification"
	usage "github.com/Southclaws/storyden/app/resources/analytics"
	"github.com/Southclaws/storyden/app/resources/rbac"
	"github.com/Southclaws/storyden/app/services/analytics"
	"github.com/Southclaws/storyden/app/services/comms/mailtemplate"
)

const goalsPath = "/admin/statistik?bereich=ziele"

type recipient struct {
	sub     usage.Subscription
	name    string
	address *mail.Address
}

// recipients leaves out everyone who may no longer see the statistics.
func (s *Service) recipients(ctx context.Context, wants func(usage.Subscription) bool) ([]recipient, error) {
	subs, err := s.repo.Subscriptions(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := []recipient{}
	for _, sub := range subs {
		if !wants(sub) {
			continue
		}
		r, err := s.recipient(ctx, sub)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		if r != nil {
			out = append(out, *r)
		}
	}
	return out, nil
}

func (s *Service) recipient(ctx context.Context, sub usage.Subscription) (*recipient, error) {
	acc, err := s.accounts.GetByID(ctx, account.AccountID(sub.AccountID))
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	perms := acc.Roles.Permissions()
	if acc.IsSuspended() || !perms.HasAny(rbac.PermissionAdministrator, rbac.PermissionViewStatistics) {
		return nil, nil
	}
	return &recipient{
		sub:     sub,
		name:    acc.Name,
		address: verifiedAddress(acc),
	}, nil
}

func verifiedAddress(acc *account.AccountWithEdges) *mail.Address {
	for _, e := range acc.EmailAddresses {
		if e.Verified {
			return &e.Email
		}
	}
	return nil
}

type Subscription struct {
	usage.Subscription
	// Address is where email would go, if there is a confirmed one.
	Address *string
	// Mails is whether this instance can send email.
	Mails bool
}

func (s *Service) Subscription(ctx context.Context, id account.AccountID) (*Subscription, error) {
	sub, err := s.repo.Subscription(ctx, xid.ID(id))
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	if sub == nil {
		sub = &usage.Subscription{AccountID: xid.ID(id)}
	}
	acc, err := s.accounts.GetByID(ctx, id)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := &Subscription{Subscription: *sub, Mails: s.mail.Enabled()}
	if address := verifiedAddress(acc); address != nil {
		out.Address = &address.Address
	}
	return out, nil
}

func (s *Service) Subscribe(ctx context.Context, sub usage.Subscription) error {
	return s.repo.SaveSubscription(ctx, sub)
}

func (s *Service) notice(ctx context.Context, r recipient, event notification.Event) {
	err := s.notifier.Send(ctx, account.AccountID(r.sub.AccountID), opt.NewEmpty[account.AccountID](), event, nil)
	if err != nil {
		s.logger.Error("failed to notify about statistics", slog.String("event", event.String()), slog.String("error", err.Error()))
	}
}

func (s *Service) send(ctx context.Context, r recipient, subject string, body mailtemplate.Body) error {
	body.Name = r.name
	body.Greeting = "Hallo"
	body.Signature = "Viele Grüße"
	body.Outros = []string{"Was du bekommst, stellst du in der Statistik unter „Ziele & Warnungen“ ein."}
	return s.mail.QueueBody(ctx, *r.address, r.name, subject, body)
}

func (s *Service) announce(ctx context.Context, event notification.Event, subject string, body mailtemplate.Body) error {
	recipients, err := s.recipients(ctx, func(sub usage.Subscription) bool { return sub.AlertEmail || sub.AlertNotice })
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	for _, r := range recipients {
		if r.sub.AlertNotice {
			s.notice(ctx, r, event)
		}
		if r.sub.AlertEmail && r.address != nil && s.mail.Enabled() {
			if err := s.send(ctx, r, subject, body); err != nil {
				s.logger.Error("failed to mail about statistics", slog.String("error", err.Error()))
			}
		}
	}
	return nil
}

func (s *Service) link(path, text string) []mailtemplate.Action {
	return []mailtemplate.Action{{
		Button: mailtemplate.Button{Text: text, Link: strings.TrimRight(s.address.String(), "/") + path},
	}}
}

func (s *Service) announceAlerts(ctx context.Context, alerts []usage.Alert) error {
	lines := make([]string, len(alerts))
	for i, a := range alerts {
		lines[i] = describeAlert(a)
	}
	subject := "Warnung aus der Statistik"
	if len(alerts) > 1 {
		subject = fmt.Sprintf("%d Warnungen aus der Statistik", len(alerts))
	}
	return s.announce(ctx, notification.EventStatisticsAlert, subject, mailtemplate.Body{
		Intros:  lines,
		Actions: s.link(goalsPath, "Warnungen ansehen"),
	})
}

func (s *Service) announceGoals(ctx context.Context, goals []GoalStatus) error {
	lines := make([]string, len(goals))
	for i, g := range goals {
		m, _ := analytics.FindMeasure(g.Measure)
		lines[i] = fmt.Sprintf("%s: %s von %s sind geschafft.", m.Label, format(m.Unit, *g.Value), format(m.Unit, g.Target))
	}
	return s.announce(ctx, notification.EventStatisticsGoal, "Ziel erreicht", mailtemplate.Body{
		Intros:  lines,
		Actions: s.link(goalsPath, "Ziele ansehen"),
	})
}

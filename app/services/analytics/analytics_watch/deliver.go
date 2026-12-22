package analytics_watch

import (
	"context"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/fmsg"
	"github.com/Southclaws/fault/ftag"
	"github.com/Southclaws/opt"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/account/notification"
	usage "github.com/Southclaws/storyden/app/resources/analytics"
	"github.com/Southclaws/storyden/app/resources/rbac"
	"github.com/Southclaws/storyden/app/services/analytics"
	"github.com/Southclaws/storyden/app/services/comms/mailtemplate"
)

const (
	goalsPath  = "/admin/statistik?bereich=ziele"
	reportPath = "/admin/statistik?bereich=bericht&woche="
)

type recipient struct {
	sub        usage.Subscription
	name       string
	address    *mail.Address
	everything bool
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
		sub:        sub,
		name:       acc.Name,
		address:    verifiedAddress(acc),
		everything: perms.HasAny(rbac.PermissionAdministrator),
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

// Subscribe stores what a member wants. The first report is the one about the
// running week, not about the last one that is already over.
func (s *Service) Subscribe(ctx context.Context, sub usage.Subscription, now time.Time) error {
	existing, err := s.repo.Subscription(ctx, sub.AccountID)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	sub.ReportWeek = usage.Day(lastWeek(now))
	if existing != nil && (existing.ReportEmail || existing.ReportNotice) {
		sub.ReportWeek = existing.ReportWeek
	}
	return s.repo.SaveSubscription(ctx, sub)
}

// SendReport mails last week's report to one member right away.
func (s *Service) SendReport(ctx context.Context, id account.AccountID, now time.Time) error {
	r, err := s.recipient(ctx, usage.Subscription{AccountID: xid.ID(id)})
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	if r == nil || r.address == nil || !s.mail.Enabled() {
		return fault.New("no address to send to", fctx.With(ctx), ftag.With(ftag.InvalidArgument),
			fmsg.WithDesc("no address", "There is no confirmed email address or this community cannot send email."))
	}

	week, err := s.Week(ctx, "", r.everything, now)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	return s.mailReport(ctx, *r, week)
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

func (s *Service) deliverReport(ctx context.Context, r recipient, week *WeekReport) {
	if r.sub.ReportNotice {
		s.notice(ctx, r, notification.EventStatisticsReport)
	}
	if r.sub.ReportEmail && r.address != nil && s.mail.Enabled() {
		if err := s.mailReport(ctx, r, week); err != nil {
			s.logger.Error("failed to mail weekly report", slog.String("error", err.Error()))
		}
	}
}

func (s *Service) mailReport(ctx context.Context, r recipient, week *WeekReport) error {
	span := spanOf(week.From, week.To)
	return s.send(ctx, r, "Wochenbericht "+span, mailtemplate.Body{
		Intros:  []string{"Das war die Woche vom " + span + "."},
		Tables:  reportTables(week),
		Actions: s.link(reportPath+week.From, "Ganzen Bericht ansehen"),
	})
}

func reportTables(week *WeekReport) []mailtemplate.Table {
	tables := []mailtemplate.Table{}
	add := func(title string, rows [][]mailtemplate.Entry) {
		if len(rows) > 0 {
			tables = append(tables, mailtemplate.Table{Title: title, Data: rows})
		}
	}

	figures := [][]mailtemplate.Entry{}
	for _, f := range week.Figures {
		change := changeText(f.Value, f.Previous)
		if f.Best {
			change = strings.TrimPrefix(change+", bester Wert seit Wochen", ", ")
		}
		figures = append(figures, []mailtemplate.Entry{
			{Key: "Kennzahl", Value: f.Measure.Label},
			{Key: "Diese Woche", Value: format(f.Measure.Unit, *f.Value)},
			{Key: "Zur Vorwoche", Value: change},
		})
	}
	add("Zahlen der Woche", figures)

	goals := [][]mailtemplate.Entry{}
	for _, g := range week.Goals {
		m, _ := analytics.FindMeasure(g.Measure)
		value := "–"
		if g.Value != nil {
			value = format(m.Unit, *g.Value)
		}
		goals = append(goals, []mailtemplate.Entry{
			{Key: "Ziel", Value: m.Label},
			{Key: "Stand", Value: value + " von " + format(m.Unit, g.Target)},
			{Key: "Aussicht", Value: goalText[g.State]},
		})
	}
	add("Ziele", goals)

	alerts := [][]mailtemplate.Entry{}
	for _, a := range week.Alerts {
		alerts = append(alerts, []mailtemplate.Entry{{Key: "Warnung", Value: describeAlert(a)}})
	}
	add("Warnungen", alerts)

	read := [][]mailtemplate.Entry{}
	for _, item := range week.Read {
		read = append(read, []mailtemplate.Entry{
			{Key: "Thema", Value: item.Label},
			{Key: "Aufrufe", Value: format(analytics.UnitCount, item.Count)},
		})
	}
	add("Meistgelesen", read)

	unfound := [][]mailtemplate.Entry{}
	for _, t := range week.Unfound {
		unfound = append(unfound, []mailtemplate.Entry{
			{Key: "Suchbegriff", Value: t.Term},
			{Key: "Gesucht", Value: format(analytics.UnitCount, float64(t.Count))},
		})
	}
	add("Gesucht und nichts gefunden", unfound)

	return tables
}

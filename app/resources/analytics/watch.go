package analytics

import (
	"context"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/ftag"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/internal/ent"
	"github.com/Southclaws/storyden/internal/ent/analyticsalert"
	"github.com/Southclaws/storyden/internal/ent/analyticsgoal"
	"github.com/Southclaws/storyden/internal/ent/analyticssubscription"
	"github.com/Southclaws/storyden/internal/ent/analyticsview"
)

type View struct {
	ID        xid.ID
	AccountID xid.ID
	Name      string
	Query     string
	Shared    bool
}

type Goal struct {
	ID      xid.ID
	Measure string
	Period  string
	Target  float64
	// ReachedPeriod is the first day of the last period in which people were
	// told that the goal was reached.
	ReachedPeriod string
}

type Alert struct {
	ID              xid.ID
	Measure         string
	Condition       string
	Threshold       float64
	Window          string
	Enabled         bool
	TriggeredAt     *time.Time
	LastTriggeredAt *time.Time
	CheckedAt       *time.Time
	Value           *float64
	Base            *float64
}

type Subscription struct {
	AccountID    xid.ID
	ReportEmail  bool
	ReportNotice bool
	AlertEmail   bool
	AlertNotice  bool
	ReportWeek   string
}

func wrapWatch(ctx context.Context, err error) error {
	if ent.IsNotFound(err) {
		return fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.NotFound))
	}
	return fault.Wrap(err, fctx.With(ctx))
}

func mapView(in *ent.AnalyticsView) View {
	return View{ID: in.ID, AccountID: in.AccountID, Name: in.Name, Query: in.Query, Shared: in.Shared}
}

// Views lists what a member saved and what others share.
func (r *Repository) Views(ctx context.Context, accountID xid.ID) ([]View, error) {
	rows, err := r.db.AnalyticsView.Query().
		Where(analyticsview.Or(analyticsview.AccountID(accountID), analyticsview.Shared(true))).
		Order(analyticsview.ByName(), analyticsview.ByID()).
		All(ctx)
	if err != nil {
		return nil, wrapWatch(ctx, err)
	}
	out := make([]View, len(rows))
	for i, row := range rows {
		out[i] = mapView(row)
	}
	return out, nil
}

func (r *Repository) View(ctx context.Context, id xid.ID) (*View, error) {
	row, err := r.db.AnalyticsView.Get(ctx, id)
	if err != nil {
		return nil, wrapWatch(ctx, err)
	}
	out := mapView(row)
	return &out, nil
}

func (r *Repository) AddView(ctx context.Context, v View) (*View, error) {
	row, err := r.db.AnalyticsView.Create().
		SetAccountID(v.AccountID).SetName(v.Name).SetQuery(v.Query).SetShared(v.Shared).
		Save(ctx)
	if err != nil {
		return nil, wrapWatch(ctx, err)
	}
	out := mapView(row)
	return &out, nil
}

func (r *Repository) DeleteView(ctx context.Context, id xid.ID) error {
	if err := r.db.AnalyticsView.DeleteOneID(id).Exec(ctx); err != nil {
		return wrapWatch(ctx, err)
	}
	return nil
}

func mapGoal(in *ent.AnalyticsGoal) Goal {
	return Goal{ID: in.ID, Measure: in.Measure, Period: in.Period, Target: in.Target, ReachedPeriod: in.ReachedPeriod}
}

func (r *Repository) Goals(ctx context.Context) ([]Goal, error) {
	rows, err := r.db.AnalyticsGoal.Query().Order(analyticsgoal.ByID()).All(ctx)
	if err != nil {
		return nil, wrapWatch(ctx, err)
	}
	out := make([]Goal, len(rows))
	for i, row := range rows {
		out[i] = mapGoal(row)
	}
	return out, nil
}

func (r *Repository) AddGoal(ctx context.Context, g Goal) (*Goal, error) {
	row, err := r.db.AnalyticsGoal.Create().
		SetMeasure(g.Measure).SetPeriod(g.Period).SetTarget(g.Target).
		Save(ctx)
	if err != nil {
		return nil, wrapWatch(ctx, err)
	}
	out := mapGoal(row)
	return &out, nil
}

func (r *Repository) UpdateGoal(ctx context.Context, g Goal) (*Goal, error) {
	row, err := r.db.AnalyticsGoal.UpdateOneID(g.ID).
		SetMeasure(g.Measure).SetPeriod(g.Period).SetTarget(g.Target).SetReachedPeriod("").
		Save(ctx)
	if err != nil {
		return nil, wrapWatch(ctx, err)
	}
	out := mapGoal(row)
	return &out, nil
}

func (r *Repository) DeleteGoal(ctx context.Context, id xid.ID) error {
	if err := r.db.AnalyticsGoal.DeleteOneID(id).Exec(ctx); err != nil {
		return wrapWatch(ctx, err)
	}
	return nil
}

// ClaimGoal is true for the one caller that may announce this period.
func (r *Repository) ClaimGoal(ctx context.Context, id xid.ID, period string) (bool, error) {
	n, err := r.db.AnalyticsGoal.Update().
		Where(analyticsgoal.ID(id), analyticsgoal.ReachedPeriodNEQ(period)).
		SetReachedPeriod(period).
		Save(ctx)
	if err != nil {
		return false, wrapWatch(ctx, err)
	}
	return n > 0, nil
}

func mapAlert(in *ent.AnalyticsAlert) Alert {
	return Alert{
		ID: in.ID, Measure: in.Measure, Condition: in.Condition, Threshold: in.Threshold,
		Window: in.Window, Enabled: in.Enabled, TriggeredAt: in.TriggeredAt,
		LastTriggeredAt: in.LastTriggeredAt, CheckedAt: in.CheckedAt, Value: in.Value, Base: in.Base,
	}
}

func (r *Repository) Alerts(ctx context.Context) ([]Alert, error) {
	rows, err := r.db.AnalyticsAlert.Query().Order(analyticsalert.ByID()).All(ctx)
	if err != nil {
		return nil, wrapWatch(ctx, err)
	}
	out := make([]Alert, len(rows))
	for i, row := range rows {
		out[i] = mapAlert(row)
	}
	return out, nil
}

func (r *Repository) Alert(ctx context.Context, id xid.ID) (*Alert, error) {
	row, err := r.db.AnalyticsAlert.Get(ctx, id)
	if err != nil {
		return nil, wrapWatch(ctx, err)
	}
	out := mapAlert(row)
	return &out, nil
}

func (r *Repository) AddAlert(ctx context.Context, a Alert) (*Alert, error) {
	row, err := r.db.AnalyticsAlert.Create().
		SetMeasure(a.Measure).SetCondition(a.Condition).SetThreshold(a.Threshold).
		SetWindow(a.Window).SetEnabled(a.Enabled).
		Save(ctx)
	if err != nil {
		return nil, wrapWatch(ctx, err)
	}
	out := mapAlert(row)
	return &out, nil
}

// UpdateAlert changes the rule and forgets what the old one found.
func (r *Repository) UpdateAlert(ctx context.Context, a Alert) (*Alert, error) {
	row, err := r.db.AnalyticsAlert.UpdateOneID(a.ID).
		SetMeasure(a.Measure).SetCondition(a.Condition).SetThreshold(a.Threshold).
		SetWindow(a.Window).SetEnabled(a.Enabled).
		ClearTriggeredAt().ClearLastTriggeredAt().ClearCheckedAt().ClearValue().ClearBase().
		Save(ctx)
	if err != nil {
		return nil, wrapWatch(ctx, err)
	}
	out := mapAlert(row)
	return &out, nil
}

func (r *Repository) DeleteAlert(ctx context.Context, id xid.ID) error {
	if err := r.db.AnalyticsAlert.DeleteOneID(id).Exec(ctx); err != nil {
		return wrapWatch(ctx, err)
	}
	return nil
}

// RecordAlert stores the outcome of a check. It is true when the condition has
// just started to hold, and only for one of several callers.
func (r *Repository) RecordAlert(ctx context.Context, id xid.ID, value, base *float64, holds bool, now time.Time) (bool, error) {
	update := r.db.AnalyticsAlert.Update().
		Where(analyticsalert.ID(id)).
		SetCheckedAt(now).
		ClearValue().ClearBase()
	if value != nil {
		update.SetValue(*value)
	}
	if base != nil {
		update.SetBase(*base)
	}
	if !holds {
		update.ClearTriggeredAt()
	}
	if err := update.Exec(ctx); err != nil {
		return false, wrapWatch(ctx, err)
	}
	if !holds {
		return false, nil
	}

	n, err := r.db.AnalyticsAlert.Update().
		Where(analyticsalert.ID(id), analyticsalert.TriggeredAtIsNil()).
		SetTriggeredAt(now).SetLastTriggeredAt(now).
		Save(ctx)
	if err != nil {
		return false, wrapWatch(ctx, err)
	}
	return n > 0, nil
}

func mapSubscription(in *ent.AnalyticsSubscription) Subscription {
	return Subscription{
		AccountID: in.AccountID, ReportEmail: in.ReportEmail, ReportNotice: in.ReportNotice,
		AlertEmail: in.AlertEmail, AlertNotice: in.AlertNotice, ReportWeek: in.ReportWeek,
	}
}

func (r *Repository) Subscriptions(ctx context.Context) ([]Subscription, error) {
	rows, err := r.db.AnalyticsSubscription.Query().Order(analyticssubscription.ByID()).All(ctx)
	if err != nil {
		return nil, wrapWatch(ctx, err)
	}
	out := make([]Subscription, len(rows))
	for i, row := range rows {
		out[i] = mapSubscription(row)
	}
	return out, nil
}

// Subscription is nil when the member never chose anything.
func (r *Repository) Subscription(ctx context.Context, accountID xid.ID) (*Subscription, error) {
	row, err := r.db.AnalyticsSubscription.Query().Where(analyticssubscription.AccountID(accountID)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, wrapWatch(ctx, err)
	}
	out := mapSubscription(row)
	return &out, nil
}

func (r *Repository) SaveSubscription(ctx context.Context, s Subscription) error {
	err := r.db.AnalyticsSubscription.Create().
		SetAccountID(s.AccountID).
		SetReportEmail(s.ReportEmail).SetReportNotice(s.ReportNotice).
		SetAlertEmail(s.AlertEmail).SetAlertNotice(s.AlertNotice).
		SetReportWeek(s.ReportWeek).
		OnConflictColumns(analyticssubscription.FieldAccountID).
		Update(func(u *ent.AnalyticsSubscriptionUpsert) {
			u.UpdateReportEmail().UpdateReportNotice().UpdateAlertEmail().UpdateAlertNotice().UpdateReportWeek()
		}).
		Exec(ctx)
	if err != nil {
		return wrapWatch(ctx, err)
	}
	return nil
}

// ClaimReport is true for the one caller that may send this week's report.
func (r *Repository) ClaimReport(ctx context.Context, accountID xid.ID, week string) (bool, error) {
	n, err := r.db.AnalyticsSubscription.Update().
		Where(analyticssubscription.AccountID(accountID), analyticssubscription.ReportWeekLT(week)).
		SetReportWeek(week).
		Save(ctx)
	if err != nil {
		return false, wrapWatch(ctx, err)
	}
	return n > 0, nil
}

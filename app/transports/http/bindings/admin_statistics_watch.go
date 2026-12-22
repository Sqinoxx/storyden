package bindings

import (
	"context"
	"time"

	"github.com/Southclaws/dt"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/opt"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/account"
	usage_data "github.com/Southclaws/storyden/app/resources/analytics"
	"github.com/Southclaws/storyden/app/resources/rbac"
	"github.com/Southclaws/storyden/app/services/analytics"
	"github.com/Southclaws/storyden/app/services/analytics/analytics_watch"
	"github.com/Southclaws/storyden/app/services/authentication/session"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
)

func statisticsReader(ctx context.Context) (id account.AccountID, everything bool, err error) {
	if everything, err = statisticsAccess(ctx); err != nil {
		return id, false, err
	}
	if id, err = session.GetAccountID(ctx); err != nil {
		return id, false, fault.Wrap(err, fctx.With(ctx))
	}
	return id, everything, nil
}

func (a *Admin) AdminStatisticsViewList(ctx context.Context, request openapi.AdminStatisticsViewListRequestObject) (openapi.AdminStatisticsViewListResponseObject, error) {
	id, _, err := statisticsReader(ctx)
	if err != nil {
		return nil, err
	}

	views, err := a.usageWatch.Views(ctx, id)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminStatisticsViewList200JSONResponse{
		Views: dt.Map(views, func(v usage_data.View) openapi.StatisticsView { return serialiseUsageView(v, id) }),
	}, nil
}

func (a *Admin) AdminStatisticsViewCreate(ctx context.Context, request openapi.AdminStatisticsViewCreateRequestObject) (openapi.AdminStatisticsViewCreateResponseObject, error) {
	id, _, err := statisticsReader(ctx)
	if err != nil {
		return nil, err
	}

	v, err := a.usageWatch.AddView(ctx, usage_data.View{
		AccountID: xid.ID(id),
		Name:      request.Body.Name,
		Query:     request.Body.Query,
		Shared:    request.Body.Shared,
	})
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminStatisticsViewCreate200JSONResponse(serialiseUsageView(*v, id)), nil
}

func (a *Admin) AdminStatisticsViewDelete(ctx context.Context, request openapi.AdminStatisticsViewDeleteRequestObject) (openapi.AdminStatisticsViewDeleteResponseObject, error) {
	id, everything, err := statisticsReader(ctx)
	if err != nil {
		return nil, err
	}

	if err := a.usageWatch.DeleteView(ctx, openapi.ParseID(request.ViewId), id, everything); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminStatisticsViewDelete204Response{}, nil
}

func (a *Admin) AdminStatisticsWatch(ctx context.Context, request openapi.AdminStatisticsWatchRequestObject) (openapi.AdminStatisticsWatchResponseObject, error) {
	if _, err := statisticsAccess(ctx); err != nil {
		return nil, err
	}

	goals, err := a.usageWatch.Goals(ctx, time.Now())
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	alerts, err := a.usageWatch.Alerts(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminStatisticsWatch200JSONResponse{
		Goals:  dt.Map(goals, serialiseUsageGoal),
		Alerts: dt.Map(alerts, serialiseUsageAlert),
	}, nil
}

func (a *Admin) AdminStatisticsGoalCreate(ctx context.Context, request openapi.AdminStatisticsGoalCreateRequestObject) (openapi.AdminStatisticsGoalCreateResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	g, err := a.usageWatch.AddGoal(ctx, deserialiseUsageGoal(xid.NilID(), *request.Body), time.Now())
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminStatisticsGoalCreate200JSONResponse(serialiseUsageGoal(*g)), nil
}

func (a *Admin) AdminStatisticsGoalUpdate(ctx context.Context, request openapi.AdminStatisticsGoalUpdateRequestObject) (openapi.AdminStatisticsGoalUpdateResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	g, err := a.usageWatch.UpdateGoal(ctx, deserialiseUsageGoal(openapi.ParseID(request.GoalId), *request.Body), time.Now())
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminStatisticsGoalUpdate200JSONResponse(serialiseUsageGoal(*g)), nil
}

func (a *Admin) AdminStatisticsGoalDelete(ctx context.Context, request openapi.AdminStatisticsGoalDeleteRequestObject) (openapi.AdminStatisticsGoalDeleteResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if err := a.usageWatch.DeleteGoal(ctx, openapi.ParseID(request.GoalId)); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminStatisticsGoalDelete204Response{}, nil
}

func (a *Admin) AdminStatisticsAlertCreate(ctx context.Context, request openapi.AdminStatisticsAlertCreateRequestObject) (openapi.AdminStatisticsAlertCreateResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	alert, err := a.usageWatch.AddAlert(ctx, deserialiseUsageAlert(xid.NilID(), *request.Body), time.Now())
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminStatisticsAlertCreate200JSONResponse(serialiseUsageAlert(*alert)), nil
}

func (a *Admin) AdminStatisticsAlertUpdate(ctx context.Context, request openapi.AdminStatisticsAlertUpdateRequestObject) (openapi.AdminStatisticsAlertUpdateResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	alert, err := a.usageWatch.UpdateAlert(ctx, deserialiseUsageAlert(openapi.ParseID(request.AlertId), *request.Body), time.Now())
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminStatisticsAlertUpdate200JSONResponse(serialiseUsageAlert(*alert)), nil
}

func (a *Admin) AdminStatisticsAlertDelete(ctx context.Context, request openapi.AdminStatisticsAlertDeleteRequestObject) (openapi.AdminStatisticsAlertDeleteResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if err := a.usageWatch.DeleteAlert(ctx, openapi.ParseID(request.AlertId)); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminStatisticsAlertDelete204Response{}, nil
}

func (a *Admin) AdminStatisticsSubscriptionGet(ctx context.Context, request openapi.AdminStatisticsSubscriptionGetRequestObject) (openapi.AdminStatisticsSubscriptionGetResponseObject, error) {
	id, _, err := statisticsReader(ctx)
	if err != nil {
		return nil, err
	}

	sub, err := a.usageWatch.Subscription(ctx, id)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminStatisticsSubscriptionGet200JSONResponse(serialiseUsageSubscription(sub)), nil
}

func (a *Admin) AdminStatisticsSubscriptionUpdate(ctx context.Context, request openapi.AdminStatisticsSubscriptionUpdateRequestObject) (openapi.AdminStatisticsSubscriptionUpdateResponseObject, error) {
	id, _, err := statisticsReader(ctx)
	if err != nil {
		return nil, err
	}

	if err := a.usageWatch.Subscribe(ctx, usage_data.Subscription{
		AccountID:    xid.ID(id),
		ReportEmail:  request.Body.ReportEmail,
		ReportNotice: request.Body.ReportNotice,
		AlertEmail:   request.Body.AlertEmail,
		AlertNotice:  request.Body.AlertNotice,
	}, time.Now()); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	sub, err := a.usageWatch.Subscription(ctx, id)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminStatisticsSubscriptionUpdate200JSONResponse(serialiseUsageSubscription(sub)), nil
}

func (a *Admin) AdminStatisticsWeek(ctx context.Context, request openapi.AdminStatisticsWeekRequestObject) (openapi.AdminStatisticsWeekResponseObject, error) {
	everything, err := statisticsAccess(ctx)
	if err != nil {
		return nil, err
	}

	week, err := a.usageWatch.Week(ctx, opt.NewPtr(request.Params.Day).OrZero(), everything, time.Now())
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminStatisticsWeek200JSONResponse{
		From:     week.From,
		To:       week.To,
		Finished: week.Finished,
		Figures: dt.Map(week.Figures, func(f analytics_watch.WeekFigure) openapi.StatisticsWeekFigure {
			return openapi.StatisticsWeekFigure{
				Measure:  f.Measure.ID,
				Value:    *f.Value,
				Previous: f.Previous,
				Best:     f.Best,
				Points:   dt.Map(f.Points, serialiseMeasurePoint),
			}
		}),
		Read:    dt.Map(week.Read, serialiseReportBreakdownItem),
		Unfound: dt.Map(week.Unfound, serialiseSearchTerm),
		Goals:   dt.Map(week.Goals, serialiseUsageGoal),
		Alerts:  dt.Map(week.Alerts, serialiseUsageAlert),
	}, nil
}

func (a *Admin) AdminStatisticsWeekSend(ctx context.Context, request openapi.AdminStatisticsWeekSendRequestObject) (openapi.AdminStatisticsWeekSendResponseObject, error) {
	id, _, err := statisticsReader(ctx)
	if err != nil {
		return nil, err
	}

	if err := a.usageWatch.SendReport(ctx, id, time.Now()); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminStatisticsWeekSend204Response{}, nil
}

func serialiseUsageView(in usage_data.View, reader account.AccountID) openapi.StatisticsView {
	return openapi.StatisticsView{
		Id:     in.ID.String(),
		Name:   in.Name,
		Query:  in.Query,
		Shared: in.Shared,
		Own:    in.AccountID == xid.ID(reader),
	}
}

func deserialiseUsageGoal(id xid.ID, in openapi.StatisticsGoalInput) usage_data.Goal {
	return usage_data.Goal{ID: id, Measure: in.Measure, Period: string(in.Period), Target: in.Target}
}

func serialiseMeasurePoint(in analytics.MeasurePoint) openapi.StatisticsMeasurePoint {
	return openapi.StatisticsMeasurePoint{Date: in.Date, Value: in.Value}
}

func serialiseUsageGoal(in analytics_watch.GoalStatus) openapi.StatisticsGoal {
	return openapi.StatisticsGoal{
		Id:       in.ID.String(),
		Measure:  in.Measure,
		Period:   openapi.StatisticsGoalPeriod(in.Period),
		Target:   in.Target,
		Lower:    in.Lower,
		From:     in.From,
		To:       in.To,
		Elapsed:  in.Elapsed,
		Value:    in.Value,
		Forecast: in.Forecast,
		State:    openapi.StatisticsGoalState(in.State),
		Earlier:  dt.Map(in.Earlier, serialiseMeasurePoint),
	}
}

func deserialiseUsageAlert(id xid.ID, in openapi.StatisticsAlertInput) usage_data.Alert {
	return usage_data.Alert{
		ID:        id,
		Measure:   in.Measure,
		Condition: string(in.Condition),
		Threshold: in.Threshold,
		Window:    string(in.Window),
		Enabled:   in.Enabled,
	}
}

func serialiseUsageAlert(in usage_data.Alert) openapi.StatisticsAlert {
	return openapi.StatisticsAlert{
		Id:              in.ID.String(),
		Measure:         in.Measure,
		Condition:       openapi.StatisticsAlertCondition(in.Condition),
		Threshold:       in.Threshold,
		Window:          openapi.StatisticsAlertWindow(in.Window),
		Enabled:         in.Enabled,
		TriggeredAt:     in.TriggeredAt,
		LastTriggeredAt: in.LastTriggeredAt,
		CheckedAt:       in.CheckedAt,
		Value:           in.Value,
		Base:            in.Base,
	}
}

func serialiseUsageSubscription(in *analytics_watch.Subscription) openapi.StatisticsSubscription {
	return openapi.StatisticsSubscription{
		ReportEmail:  in.ReportEmail,
		ReportNotice: in.ReportNotice,
		AlertEmail:   in.AlertEmail,
		AlertNotice:  in.AlertNotice,
		Address:      in.Address,
		Mails:        in.Mails,
	}
}

package bindings

import (
	"context"
	"time"

	"github.com/Southclaws/dt"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/opt"

	"github.com/Southclaws/storyden/app/resources/rbac"
	"github.com/Southclaws/storyden/app/services/analytics"
	"github.com/Southclaws/storyden/app/services/authentication/session"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
)

func (a *Admin) AdminStatisticsReport(ctx context.Context, request openapi.AdminStatisticsReportRequestObject) (openapi.AdminStatisticsReportResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionViewStatistics); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	p := request.Params
	report, err := a.usage.Report(ctx, analytics.ReportQuery{
		From:       opt.NewPtr(p.From).OrZero(),
		To:         opt.NewPtr(p.To).OrZero(),
		Compare:    analytics.Compare(opt.NewPtr(p.Compare).Or(openapi.StatisticsReportCompareNone)),
		Step:       analytics.Step(opt.NewPtr(p.Step).OrZero()),
		Segment:    opt.NewPtr(p.Segment).OrZero(),
		Metrics:    opt.NewPtr(p.Metric).OrZero(),
		Breakdowns: opt.NewPtr(p.Breakdown).OrZero(),
		Heatmap:    opt.NewPtr(p.Heatmap).OrZero(),
		Everything: session.Authorise(ctx, nil, rbac.PermissionAdministrator) == nil,
	}, time.Now())
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminStatisticsReport200JSONResponse(serialiseUsageReport(report)), nil
}

func serialiseUsageReport(report *analytics.PeriodReport) openapi.StatisticsReport {
	return openapi.StatisticsReport{
		From:              report.From,
		To:                report.To,
		PreviousFrom:      nonEmpty(report.PreviousFrom),
		PreviousTo:        nonEmpty(report.PreviousTo),
		PreviousUntilHour: report.PreviousUntilHour,
		Step:              openapi.StatisticsReportStep(report.Step),
		Segment:           report.Segment,
		Metrics:           dt.Map(report.Metrics, serialiseReportMetric),
		Breakdowns:        dt.Map(report.Breakdowns, serialiseReportBreakdown),
		Heatmap: dt.Map(report.Heatmap, func(h analytics.ReportHour) openapi.StatisticsReportHour {
			return openapi.StatisticsReportHour{Weekday: h.Weekday, Hour: h.Hour, Count: int(h.Count)}
		}),
	}
}

func nonEmpty(s string) *string {
	return opt.NewIf(s, func(s string) bool { return s != "" }).Ptr()
}

func serialiseReportValue(in *analytics.Value) *openapi.StatisticsReportValue {
	if in == nil {
		return nil
	}
	return &openapi.StatisticsReportValue{Count: in.Count, Sum: in.Sum}
}

func serialiseReportMetric(in analytics.ReportMetric) openapi.StatisticsReportMetric {
	return openapi.StatisticsReportMetric{
		Metric:    in.Metric,
		Aggregate: openapi.StatisticsReportAggregate(in.Aggregate),
		Segmented: in.Segmented,
		Since:     nonEmpty(in.Since),
		Current:   serialiseReportValue(in.Current),
		Previous:  serialiseReportValue(in.Previous),
		Points: dt.Map(in.Points, func(p analytics.ReportPoint) openapi.StatisticsReportPoint {
			return openapi.StatisticsReportPoint{
				Date:     p.Date,
				Hour:     p.Hour,
				Current:  serialiseReportValue(p.Current),
				Previous: serialiseReportValue(p.Previous),
			}
		}),
	}
}

func serialiseReportBreakdown(in analytics.ReportBreakdown) openapi.StatisticsReportBreakdown {
	return openapi.StatisticsReportBreakdown{
		Metric:    in.Metric,
		Dimension: in.Dimension,
		Total:     in.Total,
		Items:     dt.Map(in.Items, serialiseReportBreakdownItem),
	}
}

func serialiseReportBreakdownItem(in analytics.ReportBreakdownItem) openapi.StatisticsReportBreakdownItem {
	return openapi.StatisticsReportBreakdownItem{
		Key:           in.Key,
		Label:         nonEmpty(in.Label),
		Path:          nonEmpty(in.Path),
		Count:         in.Count,
		Sum:           in.Sum,
		PreviousCount: in.PreviousCount,
	}
}

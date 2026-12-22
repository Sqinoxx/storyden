package bindings

import (
	"context"
	"time"

	"github.com/Southclaws/dt"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/opt"

	usage_data "github.com/Southclaws/storyden/app/resources/analytics"
	"github.com/Southclaws/storyden/app/services/analytics"
	"github.com/Southclaws/storyden/app/services/exam_survey"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
)

func statisticsPeriod(from, to *string, everything bool) analytics.ReportQuery {
	return analytics.ReportQuery{
		From:       opt.NewPtr(from).OrZero(),
		To:         opt.NewPtr(to).OrZero(),
		Everything: everything,
	}
}

func serialiseNamedCount(n analytics.NamedCount) openapi.StatisticsNamedCount {
	return openapi.StatisticsNamedCount{Name: n.Name, Count: n.Count}
}

func (a *Admin) AdminStatisticsMarket(ctx context.Context, request openapi.AdminStatisticsMarketRequestObject) (openapi.AdminStatisticsMarketResponseObject, error) {
	everything, err := statisticsAccess(ctx)
	if err != nil {
		return nil, err
	}

	m, err := a.usage.Market(ctx, statisticsPeriod(request.Params.From, request.Params.To, everything), time.Now())
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	listing := func(l analytics.MarketListing) openapi.StatisticsMarketListing {
		return openapi.StatisticsMarketListing{
			Key: l.Key, Title: l.Title, Path: l.Path, Category: l.Category, Status: l.Status,
			PriceCents: l.PriceCents, CreatedAt: l.CreatedAt,
			Views: l.Views, Favourites: l.Favourites, Offers: l.Offers,
		}
	}
	return openapi.AdminStatisticsMarket200JSONResponse{
		From:             m.From,
		To:               m.To,
		Active:           m.Active,
		Reserved:         m.Reserved,
		Expired:          m.Expired,
		Sold:             m.Sold,
		SoldCents:        m.SoldCents,
		MedianPriceCents: m.MedianPriceCents,
		MedianDays:       m.MedianDays,
		OfferShare:       m.OfferShare,
		Outcome: openapi.StatisticsMarketOutcome{
			Created: m.Outcome.Created, Viewed: m.Outcome.Viewed, Favourited: m.Outcome.Favourited,
			Offered: m.Outcome.Offered, Sold: m.Outcome.Sold,
		},
		Categories: dt.Map(m.Categories, func(c analytics.MarketCategory) openapi.StatisticsMarketCategory {
			return openapi.StatisticsMarketCategory{
				Category: c.Category, Created: c.Created, Sold: c.Sold, Active: c.Active,
				MedianPriceCents: c.MedianPriceCents, MedianDays: c.MedianDays,
			}
		}),
		Popular:   dt.Map(m.Popular, listing),
		Idle:      dt.Map(m.Idle, listing),
		IdleCount: m.IdleCount,
	}, nil
}

func (a *Admin) AdminStatisticsExams(ctx context.Context, request openapi.AdminStatisticsExamsRequestObject) (openapi.AdminStatisticsExamsResponseObject, error) {
	everything, err := statisticsAccess(ctx)
	if err != nil {
		return nil, err
	}

	r, err := a.usage.Exams(ctx, statisticsPeriod(request.Params.From, request.Params.To, everything), time.Now())
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	surveys, err := a.examSurveys.List(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminStatisticsExams200JSONResponse{
		From: r.From,
		To:   r.To,
		Surveys: dt.Map(surveys, func(s *exam_survey.SurveyView) openapi.StatisticsExamSurvey {
			return openapi.StatisticsExamSurvey{
				Id: s.ID.String(), Title: s.Title, Category: s.CategoryName,
				CreatedAt: s.CreatedAt, ClosedAt: s.ClosedAt.Ptr(),
				Participants: s.Progress.Participants, Complete: s.Progress.Complete,
			}
		}),
		Submitted:    r.Submitted,
		MedianDays:   r.MedianDays,
		Subjects:     dt.Map(r.Subjects, serialiseNamedCount),
		Evaluated:    r.Evaluated,
		AverageGrade: r.AverageGrade,
		Grades:       dt.Map(r.Grades, serialiseNamedCount),
		Questions: dt.Map(r.Questions, func(q analytics.ExamQuestion) openapi.StatisticsExamQuestion {
			return openapi.StatisticsExamQuestion{
				Id: q.ID, Label: q.Label, Answered: q.Answered, Options: dt.Map(q.Options, serialiseNamedCount),
			}
		}),
		Filled: dt.Map(r.Filled, serialiseNamedCount),
	}, nil
}

func (a *Admin) AdminStatisticsModeration(ctx context.Context, request openapi.AdminStatisticsModerationRequestObject) (openapi.AdminStatisticsModerationResponseObject, error) {
	everything, err := statisticsAccess(ctx)
	if err != nil {
		return nil, err
	}

	m, err := a.usage.Moderation(ctx, statisticsPeriod(request.Params.From, request.Params.To, everything), time.Now())
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := openapi.AdminStatisticsModeration200JSONResponse{
		From: m.From,
		To:   m.To,
		Queue: dt.Map(m.Queue, func(i analytics.QueueItem) openapi.StatisticsQueueItem {
			return openapi.StatisticsQueueItem{Kind: i.Kind, Count: i.Count, OldestAt: i.OldestAt}
		}),
		Reports: openapi.StatisticsReportsHandled{
			Total: m.Reports.Total, Resolved: m.Reports.Resolved, Automatic: m.Reports.Automatic,
			MedianHours: m.Reports.MedianHours, Kinds: dt.Map(m.Reports.Kinds, serialiseNamedCount),
		},
		Warnings: m.Warnings,
		Passes: dt.Map(m.Passes, func(p analytics.PassSummary) openapi.StatisticsPass {
			return openapi.StatisticsPass{
				Name: p.Name, Active: p.Active, Waiting: p.Waiting, Requested: p.Requested,
				Approved: p.Approved, Rejected: p.Rejected, MedianHours: p.MedianHours,
			}
		}),
		Feedback: dt.Map(m.Feedback, func(f analytics.FeedbackSummary) openapi.StatisticsFeedback {
			return openapi.StatisticsFeedback{Category: f.Category, Total: f.Total, Statuses: f.Statuses}
		}),
	}
	if everything {
		team := dt.Map(m.Team, func(h analytics.Helper) openapi.StatisticsHelper {
			return openapi.StatisticsHelper{Key: h.Key, Name: h.Name, Actions: h.Actions, Reports: h.Reports}
		})
		out.Team = &team
	}
	return out, nil
}

func serialiseServerPoint(h usage_data.ServerHour) openapi.StatisticsServerPoint {
	out := openapi.StatisticsServerPoint{
		At: h.Hour, Cpu: h.CPUAvg, CpuMax: h.CPUMax, Memory: h.MemAvg, MemoryMax: h.MemMax,
		Requests: h.Requests, Errors: h.Errors, Latency: h.LatencyAvgMs, LatencyMax: h.LatencyP95MaxMs,
		DbBytes: h.DBSizeBytes,
	}
	if h.TemperatureSamples > 0 {
		out.Temperature, out.TemperatureMax = &h.TemperatureAvg, &h.TemperatureMax
	}
	return out
}

func (a *Admin) AdminStatisticsTechnology(ctx context.Context, request openapi.AdminStatisticsTechnologyRequestObject) (openapi.AdminStatisticsTechnologyResponseObject, error) {
	everything, err := statisticsAccess(ctx)
	if err != nil {
		return nil, err
	}

	t, err := a.usage.Technology(ctx, statisticsPeriod(request.Params.From, request.Params.To, everything), time.Now())
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := openapi.AdminStatisticsTechnology200JSONResponse{
		From:  t.From,
		To:    t.To,
		Since: nonEmpty(t.Since),
		Vitals: dt.Map(t.Vitals, func(v analytics.Vital) openapi.StatisticsVital {
			return openapi.StatisticsVital{Name: v.Name, Good: v.Good, Medium: v.Medium, Poor: v.Poor, Average: v.Average}
		}),
		Routes: dt.Map(t.Routes, func(r analytics.RouteSpeed) openapi.StatisticsRouteSpeed {
			return openapi.StatisticsRouteSpeed{Route: r.Route, Loads: r.Loads, Fast: r.Fast}
		}),
	}
	if s := t.Server; s != nil {
		out.Server = &openapi.StatisticsServerLoad{
			Step:          openapi.StatisticsReportStep(s.Step),
			Points:        dt.Map(s.Points, serialiseServerPoint),
			Total:         opt.Map(opt.NewPtr(s.Total), serialiseServerPoint).Ptr(),
			DbGrowthBytes: s.DBGrowthBytes,
			ErrorCount:    s.ErrorCount,
			Errors: dt.Map(s.Errors, func(e usage_data.OpenError) openapi.StatisticsOpenError {
				return openapi.StatisticsOpenError{
					Id: e.ID.String(), Method: e.Method, Route: e.Route, Status: e.Status, Panic: e.Panic,
					Count: e.Count, FirstSeenAt: e.FirstSeenAt, LastSeenAt: e.LastSeenAt,
				}
			}),
		}
	}
	return out, nil
}

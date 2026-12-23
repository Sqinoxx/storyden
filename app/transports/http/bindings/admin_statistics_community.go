package bindings

import (
	"context"
	"time"

	"github.com/Southclaws/dt"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/opt"

	usage_data "github.com/Southclaws/storyden/app/resources/analytics"
	"github.com/Southclaws/storyden/app/resources/rbac"
	"github.com/Southclaws/storyden/app/services/analytics"
	"github.com/Southclaws/storyden/app/services/authentication/session"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
)

func (a *Admin) AdminStatisticsMembers(ctx context.Context, request openapi.AdminStatisticsMembersRequestObject) (openapi.AdminStatisticsMembersResponseObject, error) {
	everything, err := statisticsAccess(ctx)
	if err != nil {
		return nil, err
	}

	m, err := a.usage.Members(ctx, statisticsPeriod(request.Params.From, request.Params.To, everything), time.Now())
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := openapi.AdminStatisticsMembers200JSONResponse{
		From:  m.From,
		To:    m.To,
		Since: nonEmpty(m.Since),
		Path: openapi.StatisticsMemberPath{
			Joined: m.Path.Joined, Returned: m.Path.Returned, Wrote: m.Path.Wrote,
			Regular: m.Path.Regular, MedianHours: m.Path.MedianHours,
		},
		Cohorts: dt.Map(m.Cohorts, func(c analytics.Cohort) openapi.StatisticsCohort {
			return openapi.StatisticsCohort{
				Month: c.Month,
				Size:  c.Size,
				Months: dt.Map(c.Months, func(v analytics.CohortMonth) openapi.StatisticsCohortMonth {
					return openapi.StatisticsCohortMonth{Month: v.Month, Present: v.Present, Wrote: v.Wrote, Partial: v.Partial}
				}),
			}
		}),
		LastSigns: openapi.StatisticsLastSigns{
			Week: m.LastSigns.Week, Month: m.LastSigns.Month, Quarter: m.LastSigns.Quarter,
			Longer: m.LastSigns.Longer, Unknown: m.LastSigns.Unknown,
		},
		Semesters: dt.Map(m.Semesters, func(v analytics.SemesterActivity) openapi.StatisticsSemesterActivity {
			return openapi.StatisticsSemesterActivity{Semester: v.Semester, Members: v.Members, Active: v.Active, Writers: v.Writers}
		}),
	}
	if everything {
		missed := dt.Map(m.Missed, func(v analytics.MissedMember) openapi.StatisticsMissedMember {
			return openapi.StatisticsMissedMember{Key: v.Key, Name: v.Name, Posts: v.Posts, LastAt: v.LastAt}
		})
		out.Missed = &missed
	}
	return out, nil
}

func serialiseAnswers(in analytics.AnswerFigures) openapi.StatisticsAnswers {
	return openapi.StatisticsAnswers{Threads: in.Threads, Answered: in.Answered, Quick: in.Quick, MedianHours: in.MedianHours}
}

func serialiseDiscussionThread(in analytics.DiscussionThread) openapi.StatisticsDiscussionThread {
	return openapi.StatisticsDiscussionThread{
		Key: in.Key, Title: in.Title, Path: in.Path, CreatedAt: in.CreatedAt,
		Views: in.Views, Replies: in.Replies, AnswerHours: in.AnswerHours,
	}
}

func serialiseTopic(in analytics.Topic) openapi.StatisticsTopic {
	return openapi.StatisticsTopic{
		Key: in.Key, Label: nonEmpty(in.Label), Path: nonEmpty(in.Path),
		Threads: in.Threads, Replies: in.Replies, Authors: in.Authors, PreviousPosts: in.PreviousPosts,
	}
}

func (a *Admin) AdminStatisticsDiscussions(ctx context.Context, request openapi.AdminStatisticsDiscussionsRequestObject) (openapi.AdminStatisticsDiscussionsResponseObject, error) {
	everything, err := statisticsAccess(ctx)
	if err != nil {
		return nil, err
	}

	q := statisticsPeriod(request.Params.From, request.Params.To, everything)
	q.Compare = analytics.Compare(opt.NewPtr(request.Params.Compare).Or(openapi.StatisticsReportCompareNone))
	d, err := a.usage.Discussions(ctx, q, time.Now())
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminStatisticsDiscussions200JSONResponse{
		From:            d.From,
		To:              d.To,
		ViewsSince:      nonEmpty(d.ViewsSince),
		Answers:         serialiseAnswers(d.Answers),
		PreviousAnswers: opt.Map(opt.NewPtr(d.PreviousAnswers), serialiseAnswers).Ptr(),
		Authors: openapi.StatisticsAuthors{
			Posts: d.Authors.Posts, Authors: d.Authors.Authors, First: d.Authors.First, TopShare: d.Authors.TopShare,
		},
		Unanswered:      dt.Map(d.Unanswered, serialiseDiscussionThread),
		UnansweredCount: d.UnansweredCount,
		Popular:         dt.Map(d.Popular, serialiseDiscussionThread),
		Categories:      dt.Map(d.Categories, serialiseTopic),
		Tags:            dt.Map(d.Tags, serialiseTopic),
	}, nil
}

func serialiseUsageMarker(in usage_data.Marker) openapi.StatisticsMarker {
	return openapi.StatisticsMarker{
		Id: openapi.Identifier(in.ID.String()), Kind: openapi.StatisticsMarkerKind(in.Kind),
		Label: in.Label, From: in.From, To: in.To,
	}
}

func (a *Admin) AdminStatisticsMarkerList(ctx context.Context, request openapi.AdminStatisticsMarkerListRequestObject) (openapi.AdminStatisticsMarkerListResponseObject, error) {
	if _, err := statisticsAccess(ctx); err != nil {
		return nil, err
	}

	markers, err := a.usageWatch.Markers(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return openapi.AdminStatisticsMarkerList200JSONResponse{Markers: dt.Map(markers, serialiseUsageMarker)}, nil
}

func (a *Admin) AdminStatisticsMarkerCreate(ctx context.Context, request openapi.AdminStatisticsMarkerCreateRequestObject) (openapi.AdminStatisticsMarkerCreateResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	m, err := a.usageWatch.AddMarker(ctx, usage_data.Marker{
		Kind: string(request.Body.Kind), Label: request.Body.Label, From: request.Body.From, To: request.Body.To,
	})
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return openapi.AdminStatisticsMarkerCreate200JSONResponse(serialiseUsageMarker(*m)), nil
}

func (a *Admin) AdminStatisticsMarkerDelete(ctx context.Context, request openapi.AdminStatisticsMarkerDeleteRequestObject) (openapi.AdminStatisticsMarkerDeleteResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if err := a.usageWatch.DeleteMarker(ctx, openapi.ParseID(request.MarkerId)); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return openapi.AdminStatisticsMarkerDelete204Response{}, nil
}

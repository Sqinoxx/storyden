package bindings

import (
	"context"
	"sort"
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

// statisticsAccess tells whether somebody may see everything or only content
// that is public anyway.
func statisticsAccess(ctx context.Context) (everything bool, err error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionViewStatistics); err != nil {
		return false, fault.Wrap(err, fctx.With(ctx))
	}
	return session.Authorise(ctx, nil, rbac.PermissionAdministrator) == nil, nil
}

func (a *Admin) AdminStatisticsLive(ctx context.Context, request openapi.AdminStatisticsLiveRequestObject) (openapi.AdminStatisticsLiveResponseObject, error) {
	everything, err := statisticsAccess(ctx)
	if err != nil {
		return nil, err
	}

	live, err := a.usage.Live(ctx, time.Now(), everything)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := openapi.AdminStatisticsLive200JSONResponse{
		Members:     live.Members,
		Guests:      live.Guests,
		Devices:     live.Devices,
		PagesHidden: live.PagesHidden,
		Pages: dt.Map(live.Pages, func(p analytics.LivePage) openapi.StatisticsLivePage {
			return openapi.StatisticsLivePage{
				Route: p.Route,
				Kind:  nonEmpty(p.TargetKind),
				Key:   nonEmpty(p.TargetKey),
				Label: nonEmpty(p.Label),
				Path:  nonEmpty(p.Path),
				Count: p.Count,
			}
		}),
		Minutes: dt.Map(live.Minutes, func(m analytics.LiveMinute) openapi.StatisticsLiveMinute {
			return openapi.StatisticsLiveMinute{At: m.At, Views: m.Views, Searches: m.Searches, Files: m.Files}
		}),
		Happenings: dt.Map(live.Happenings, func(h usage_data.Happening) openapi.StatisticsHappening {
			out := openapi.StatisticsHappening{Kind: h.Kind, At: h.At, Name: h.Name, Path: h.Path}
			if h.TargetKind != "" {
				out.Subject = &openapi.StatisticsSubjectRef{
					Kind: openapi.StatisticsSubjectKind(h.TargetKind),
					Key:  h.TargetKey,
				}
			}
			return out
		}),
	}
	if everything {
		today := dt.Map(live.Today, func(v usage_data.Attendance) openapi.StatisticsAttendance {
			return openapi.StatisticsAttendance{
				Id:            v.AccountID.String(),
				Name:          v.Name,
				Handle:        v.Handle,
				FirstSeenAt:   v.Activity.FirstSeenAt,
				LastSeenAt:    v.Activity.LastSeenAt,
				ActiveSeconds: v.Activity.ActiveSeconds,
				PageViews:     v.Activity.PageViews,
				Visits:        v.Activity.Visits,
			}
		})
		out.Today = &today
	}

	return out, nil
}

func (a *Admin) AdminStatisticsSearches(ctx context.Context, request openapi.AdminStatisticsSearchesRequestObject) (openapi.AdminStatisticsSearchesResponseObject, error) {
	if _, err := statisticsAccess(ctx); err != nil {
		return nil, err
	}

	report, err := a.usage.Searches(ctx, analytics.ReportQuery{
		From: opt.NewPtr(request.Params.From).OrZero(),
		To:   opt.NewPtr(request.Params.To).OrZero(),
	}, time.Now())
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminStatisticsSearches200JSONResponse{
		From:       report.From,
		To:         report.To,
		Since:      nonEmpty(report.Since),
		Total:      int(report.Total),
		Terms:      dt.Map(report.Terms, serialiseSearchTerm),
		Unanswered: dt.Map(report.Unanswered, serialiseSearchTerm),
		MissingPages: dt.Map(report.MissingPages, func(p analytics.MissingPage) openapi.StatisticsMissingPage {
			return openapi.StatisticsMissingPage{Path: p.Path, Count: int(p.Count), LastDay: p.LastDay}
		}),
	}, nil
}

func (a *Admin) AdminStatisticsPages(ctx context.Context, request openapi.AdminStatisticsPagesRequestObject) (openapi.AdminStatisticsPagesResponseObject, error) {
	everything, err := statisticsAccess(ctx)
	if err != nil {
		return nil, err
	}

	p := request.Params
	report, err := a.usage.Pages(ctx, string(p.Kind), analytics.ReportQuery{
		From:       opt.NewPtr(p.From).OrZero(),
		To:         opt.NewPtr(p.To).OrZero(),
		Compare:    analytics.Compare(opt.NewPtr(p.Compare).Or(openapi.StatisticsReportCompareNone)),
		Everything: everything,
	}, time.Now())
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminStatisticsPages200JSONResponse{
		From:  report.From,
		To:    report.To,
		Since: nonEmpty(report.Since),
		Kind:  openapi.StatisticsPageKind(report.Kind),
		Total: int(report.Total),
		Pages: dt.Map(report.Pages, func(r analytics.PageRow) openapi.StatisticsPage {
			return openapi.StatisticsPage{
				Key:     r.Key,
				Label:   nonEmpty(r.Label),
				Path:    nonEmpty(r.Path),
				Views:   int(r.Views),
				Readers: int(r.Readers),
				Exits:   int(r.Exits),
				Seconds: r.Seconds,
				PreviousViews: opt.Map(opt.NewPtr(r.PreviousViews), func(v int64) int {
					return int(v)
				}).Ptr(),
			}
		}),
	}, nil
}

func (a *Admin) AdminStatisticsFiles(ctx context.Context, request openapi.AdminStatisticsFilesRequestObject) (openapi.AdminStatisticsFilesResponseObject, error) {
	everything, err := statisticsAccess(ctx)
	if err != nil {
		return nil, err
	}

	report, err := a.usage.Files(ctx, analytics.ReportQuery{
		From:       opt.NewPtr(request.Params.From).OrZero(),
		To:         opt.NewPtr(request.Params.To).OrZero(),
		Everything: everything,
	}, time.Now())
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	file := func(f analytics.FileRow) openapi.StatisticsFile {
		return openapi.StatisticsFile{
			Kind:      f.Kind,
			Key:       f.Key,
			Name:      nonEmpty(f.Name),
			Type:      nonEmpty(f.Type),
			Size:      f.Size,
			CreatedAt: f.CreatedAt,
			Previews:  int(f.Previews),
			Downloads: int(f.Downloads),
		}
	}

	out := openapi.AdminStatisticsFiles200JSONResponse{
		From:          report.From,
		To:            report.To,
		Since:         nonEmpty(report.Since),
		Opened:        dt.Map(report.Opened, file),
		Unopened:      dt.Map(report.Unopened, file),
		UnopenedCount: int(report.UnopenedCount),
		UnopenedBytes: report.UnopenedBytes,
		Documents:     int(report.Documents),
		Types: dt.Map(report.Types, func(t analytics.FileType) openapi.StatisticsFileType {
			return openapi.StatisticsFileType{Type: t.Type, Count: int(t.Count), Bytes: t.Bytes}
		}),
		UnreadPages: dt.Map(report.UnreadPages, func(p analytics.UnreadPage) openapi.StatisticsUnreadPage {
			return openapi.StatisticsUnreadPage{Key: p.Key, Name: p.Name, Path: p.Path, UpdatedAt: p.UpdatedAt}
		}),
		UnreadPageCount: int(report.UnreadPageCount),
		PublishedPages:  int(report.PublishedPages),
	}

	st := report.Storage
	out.Storage.Files = int(st.Files)
	out.Storage.Bytes = st.Bytes
	out.Storage.BytesPerDay = st.BytesPerDay
	out.Storage.FullInDays = st.FullInDays
	if st.DiskTotal > 0 {
		out.Storage.DiskUsed, out.Storage.DiskTotal = &st.DiskUsed, &st.DiskTotal
	}
	out.Storage.Points = make([]struct {
		Bytes int64  `json:"bytes"`
		Day   string `json:"day"`
	}, len(st.Points))
	for i, p := range st.Points {
		out.Storage.Points[i].Day, out.Storage.Points[i].Bytes = p.Day, p.Bytes
	}

	return out, nil
}

func serialiseSubjectLink(l usage_data.Link) openapi.StatisticsSubjectLink {
	return openapi.StatisticsSubjectLink{
		Kind: openapi.StatisticsSubjectKind(l.Kind), Key: l.Key, Name: l.Name, Path: l.Path,
	}
}

func (a *Admin) AdminStatisticsSubjectFind(ctx context.Context, request openapi.AdminStatisticsSubjectFindRequestObject) (openapi.AdminStatisticsSubjectFindResponseObject, error) {
	everything, err := statisticsAccess(ctx)
	if err != nil {
		return nil, err
	}

	found, err := a.usage.FindSubjects(ctx, request.Params.Q, everything)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminStatisticsSubjectFind200JSONResponse{
		Subjects: dt.Map(found, serialiseSubjectLink),
	}, nil
}

func (a *Admin) AdminStatisticsSubject(ctx context.Context, request openapi.AdminStatisticsSubjectRequestObject) (openapi.AdminStatisticsSubjectResponseObject, error) {
	everything, err := statisticsAccess(ctx)
	if err != nil {
		return nil, err
	}

	p := request.Params
	s, err := a.usage.Subject(ctx, string(p.Kind), p.Key, analytics.ReportQuery{
		From:       opt.NewPtr(p.From).OrZero(),
		To:         opt.NewPtr(p.To).OrZero(),
		Compare:    analytics.Compare(opt.NewPtr(p.Compare).Or(openapi.StatisticsReportCompareNone)),
		Step:       analytics.Step(opt.NewPtr(p.Step).OrZero()),
		Everything: everything,
	}, time.Now())
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	link := func(l *usage_data.Link) *openapi.StatisticsSubjectLink {
		return opt.Map(opt.NewPtr(l), serialiseSubjectLink).Ptr()
	}
	lists := []openapi.StatisticsSubjectList{}
	for name, items := range s.Lists {
		lists = append(lists, openapi.StatisticsSubjectList{
			Name: name,
			Items: dt.Map(items, func(i usage_data.LinkCount) openapi.StatisticsSubjectListItem {
				return openapi.StatisticsSubjectListItem{
					Subject: serialiseSubjectLink(i.Link), Count: int(i.Count), Sum: i.Sum,
				}
			}),
		})
	}
	sort.Slice(lists, func(i, j int) bool { return lists[i].Name < lists[j].Name })

	return openapi.AdminStatisticsSubject200JSONResponse{
		Subject:   serialiseSubjectLink(s.Link),
		CreatedAt: s.CreatedAt,
		LastAt:    s.LastAt,
		Type:      nonEmpty(s.Type),
		Semester:  nonEmpty(s.Semester),
		Author:    link(s.Author),
		Parent:    link(s.Parent),
		Facts:     s.Facts,
		Lists:     lists,
		Report:    serialiseUsageReport(&s.Report),
	}, nil
}

func serialiseSearchTerm(t analytics.SearchTerm) openapi.StatisticsSearchTerm {
	return openapi.StatisticsSearchTerm{
		Term: t.Term, Count: int(t.Count), Empty: int(t.Empty), Results: t.Results, LastDay: t.LastDay,
	}
}

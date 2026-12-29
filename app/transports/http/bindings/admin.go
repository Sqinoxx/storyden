package bindings

import (
	"context"
	"fmt"
	"github.com/Southclaws/storyden/app/services/analytics"
	"github.com/Southclaws/storyden/app/services/analytics/analytics_watch"
	"github.com/Southclaws/storyden/app/services/semester_backfill"
	"github.com/Southclaws/storyden/app/services/tag/tag_backfill"
	"github.com/Southclaws/storyden/app/services/tag/tag_suggest"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Southclaws/dt"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/fmsg"
	"github.com/Southclaws/fault/ftag"
	"github.com/Southclaws/opt"
	"github.com/labstack/echo/v4"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/account/account_querier"
	"github.com/Southclaws/storyden/app/resources/account/account_search"
	"github.com/Southclaws/storyden/app/resources/account/authentication"
	"github.com/Southclaws/storyden/app/resources/account/authentication/access_key"
	"github.com/Southclaws/storyden/app/resources/asset/asset_querier"
	"github.com/Southclaws/storyden/app/resources/asset/asset_writer"
	"github.com/Southclaws/storyden/app/resources/audit"
	"github.com/Southclaws/storyden/app/resources/audit/audit_querier"
	"github.com/Southclaws/storyden/app/resources/datagraph"
	"github.com/Southclaws/storyden/app/resources/email_queue"
	"github.com/Southclaws/storyden/app/resources/email_queue/email_queue_querier"
	"github.com/Southclaws/storyden/app/resources/exam_protocol"
	"github.com/Southclaws/storyden/app/resources/message"
	oauthresource "github.com/Southclaws/storyden/app/resources/oauth"
	"github.com/Southclaws/storyden/app/resources/pagination"
	"github.com/Southclaws/storyden/app/resources/profile/profile_querier"
	"github.com/Southclaws/storyden/app/resources/profile/profile_stats"
	"github.com/Southclaws/storyden/app/resources/rbac"
	"github.com/Southclaws/storyden/app/resources/robot/model_ref"
	"github.com/Southclaws/storyden/app/resources/settings"
	"github.com/Southclaws/storyden/app/resources/sortrule"
	"github.com/Southclaws/storyden/app/resources/statistics/statistics_querier"
	"github.com/Southclaws/storyden/app/resources/timerange"
	"github.com/Southclaws/storyden/app/services/account/account_deletion"
	"github.com/Southclaws/storyden/app/services/account/account_suspension"
	"github.com/Southclaws/storyden/app/services/admin/settings_manager"
	oauthservice "github.com/Southclaws/storyden/app/services/authentication/oauth"
	"github.com/Southclaws/storyden/app/services/authentication/session"
	"github.com/Southclaws/storyden/app/services/comms/mailqueue"
	"github.com/Southclaws/storyden/app/services/exam_survey"
	"github.com/Southclaws/storyden/app/services/moderation/action_dispatcher"
	"github.com/Southclaws/storyden/app/services/moderation/warning_manager"
	"github.com/Southclaws/storyden/app/services/ocr"
	"github.com/Southclaws/storyden/app/services/pdf_summary"
	"github.com/Southclaws/storyden/app/services/system/instance_info"
	"github.com/Southclaws/storyden/app/services/system/server_metrics"
	"github.com/Southclaws/storyden/app/services/system/storage_volumes"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	ent_asset "github.com/Southclaws/storyden/internal/ent/asset"
	"github.com/Southclaws/storyden/internal/infrastructure/pubsub"
)

var errNotAuthorised = fault.Wrap(fault.New("not authorised"), ftag.With(ftag.PermissionDenied))

type Admin struct {
	accountQuery      *account_querier.Querier
	accountSearch     *account_search.Querier
	profileQuery      *profile_querier.Querier
	profileStats      *profile_stats.Querier
	auditQuerier      *audit_querier.Querier
	emailQueueQuerier *email_queue_querier.Querier
	emailQueueService *mailqueue.Queuer
	as                account_suspension.Service
	accountDeletion   account_deletion.Service
	settingsManager   *settings_manager.Manager
	akr               *access_key.Repository
	oauth             *oauthservice.Service
	actionDispatcher  *action_dispatcher.Service
	warnings          *warning_manager.Manager
	instanceInfo      *instance_info.Provider
	assetQuerier      *asset_querier.Querier
	assetWriter       *asset_writer.Writer
	statisticsQuerier *statistics_querier.Querier
	ocrProcessor      *ocr.Processor
	bus               *pubsub.Bus
	tagSuggester      *tag_suggest.Suggester
	tagBackfill       *tag_backfill.Backfill
	semesterBackfill  *semester_backfill.Backfill
	serverMetrics     *server_metrics.Service
	pdfSummary        *pdf_summary.Service
	storageVolumes    *storage_volumes.Service
	usage             *analytics.Service
	usageCollector    *analytics.Collector
	usageWatch        *analytics_watch.Service
	examSurveys       *exam_survey.Manager
}

func NewAdmin(
	accountQuery *account_querier.Querier,
	accountSearch *account_search.Querier,
	profileQuery *profile_querier.Querier,
	profileStats *profile_stats.Querier,
	auditQuerier *audit_querier.Querier,
	emailQueueQuerier *email_queue_querier.Querier,
	emailQueueService *mailqueue.Queuer,
	as account_suspension.Service,
	accountDeletion account_deletion.Service,
	settingsManager *settings_manager.Manager,
	akr *access_key.Repository,
	oauth *oauthservice.Service,
	actionDispatcher *action_dispatcher.Service,
	warnings *warning_manager.Manager,
	instanceInfo *instance_info.Provider,
	assetQuerier *asset_querier.Querier,
	assetWriter *asset_writer.Writer,
	statisticsQuerier *statistics_querier.Querier,
	ocrProcessor *ocr.Processor,
	bus *pubsub.Bus,
	router *echo.Echo,
	tagSuggester *tag_suggest.Suggester,
	tagBackfill *tag_backfill.Backfill,
	semesterBackfill *semester_backfill.Backfill,
	serverMetrics *server_metrics.Service,
	pdfSummary *pdf_summary.Service,
	storageVolumes *storage_volumes.Service,
	usage *analytics.Service,
	usageCollector *analytics.Collector,
	usageWatch *analytics_watch.Service,
	examSurveys *exam_survey.Manager,
) Admin {
	a := Admin{
		accountQuery:      accountQuery,
		accountSearch:     accountSearch,
		profileQuery:      profileQuery,
		profileStats:      profileStats,
		auditQuerier:      auditQuerier,
		emailQueueQuerier: emailQueueQuerier,
		emailQueueService: emailQueueService,
		as:                as,
		accountDeletion:   accountDeletion,
		settingsManager:   settingsManager,
		akr:               akr,
		oauth:             oauth,
		actionDispatcher:  actionDispatcher,
		warnings:          warnings,
		instanceInfo:      instanceInfo,
		assetQuerier:      assetQuerier,
		assetWriter:       assetWriter,
		statisticsQuerier: statisticsQuerier,
		ocrProcessor:      ocrProcessor,
		bus:               bus,
		tagSuggester:      tagSuggester,
		tagBackfill:       tagBackfill,
		semesterBackfill:  semesterBackfill,
		serverMetrics:     serverMetrics,
		pdfSummary:        pdfSummary,
		storageVolumes:    storageVolumes,
		usage:             usage,
		usageCollector:    usageCollector,
		usageWatch:        usageWatch,
		examSurveys:       examSurveys,
	}

	router.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if c.Path() != adminSettingsPath {
				return next(c)
			}

			switch c.Request().Method {
			case http.MethodGet:
				sample := buildNetworkHeadersSample(c.Request())
				if sample != nil {
					ctx := context.WithValue(c.Request().Context(), networkHeadersSampleContextKey{}, sample)
					c.SetRequest(c.Request().WithContext(ctx))
				}
			}

			return next(c)
		}
	})

	return a
}

func (a *Admin) AdminOCRStats(ctx context.Context, request openapi.AdminOCRStatsRequestObject) (openapi.AdminOCRStatsResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	stats, err := a.assetQuerier.GetOCRStats(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	summaries, err := a.assetQuerier.GetSummaryStats(ctx, pdf_summary.Version)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	largeModel := a.pdfSummary.LargeModel()
	return openapi.AdminOCRStats200JSONResponse{
		PdfSummariesTotal:    &summaries.Total,
		PdfSummariesDone:     &summaries.Done,
		PdfSummaryLargeModel: &largeModel,
		Total:                stats.Total,
		Pending:              stats.Pending,
		Processing:           stats.Processing,
		Completed:            stats.Completed,
		Failed:               stats.Failed,
		Skipped:              stats.Skipped,
	}, nil
}

const adminOCRAssetListLimit = 1000

func (a *Admin) AdminOCRAssetList(ctx context.Context, request openapi.AdminOCRAssetListRequestObject) (openapi.AdminOCRAssetListResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	statuses := []ent_asset.OcrStatus{
		ent_asset.OcrStatusPending,
		ent_asset.OcrStatusProcessing,
		ent_asset.OcrStatusFailed,
		ent_asset.OcrStatusSkipped,
	}
	if request.Params.Status != nil {
		statuses = []ent_asset.OcrStatus{ent_asset.OcrStatus(*request.Params.Status)}
	}

	assets, err := a.assetQuerier.ListByOCRStatus(ctx, statuses, adminOCRAssetListLimit)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	resp := openapi.AdminOCRAssetList200JSONResponse{}
	resp.Assets = make([]struct {
		Error       *string    `json:"error,omitempty"`
		Filename    string     `json:"filename"`
		Id          string     `json:"id"`
		MimeType    string     `json:"mime_type"`
		Path        string     `json:"path"`
		ProcessedAt *time.Time `json:"processed_at,omitempty"`
		Size        int        `json:"size"`
		Status      string     `json:"status"`
	}, len(assets))
	for i, as := range assets {
		r := &resp.Assets[i]
		r.Id = as.ID.String()
		r.Filename = as.Name.String()
		r.Path = fmt.Sprintf(`/api/assets/%s`, as.Name.String())
		r.MimeType = as.MIME.String()
		r.Size = as.Size
		r.Status = as.OCRStatus
		r.Error = as.OCRError.Ptr()
		r.ProcessedAt = as.OCRProcessedAt.Ptr()
	}

	return resp, nil
}

func (a *Admin) AdminStatistics(ctx context.Context, request openapi.AdminStatisticsRequestObject) (openapi.AdminStatisticsResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionViewStatistics); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	stats, err := a.statisticsQuerier.Get(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminStatistics200JSONResponse{
		Totals: openapi.StatisticsTotals{
			Accounts:          stats.Totals.Accounts,
			Threads:           stats.Totals.Threads,
			Replies:           stats.Totals.Replies,
			Categories:        stats.Totals.Categories,
			ActiveAccounts7d:  stats.Totals.ActiveAccounts7d,
			ActiveAccounts30d: stats.Totals.ActiveAccounts30d,
			SessionsActive:    stats.Totals.SessionsActive,
			SessionsExpired:   stats.Totals.SessionsExpired,
			SessionsRevoked:   stats.Totals.SessionsRevoked,

			Likes:               stats.Totals.Likes,
			Reacts:              stats.Totals.Reacts,
			Tags:                stats.Totals.Tags,
			ReportsSubmitted:    stats.Totals.ReportsSubmitted,
			ReportsAcknowledged: stats.Totals.ReportsAcknowledged,
			ReportsResolved:     stats.Totals.ReportsResolved,
			ReportsLast30d:      stats.Totals.ReportsLast30d,
		},
		AccountsDaily:         mapSeries(stats.AccountsDaily),
		AccountsMonthly:       mapSeries(stats.AccountsMonthly),
		AccountsYearly:        mapSeries(stats.AccountsYearly),
		ThreadsDaily:          mapSeries(stats.ThreadsDaily),
		ThreadsMonthly:        mapSeries(stats.ThreadsMonthly),
		ThreadsYearly:         mapSeries(stats.ThreadsYearly),
		ThreadsBySemester:     mapSemesterSeries(stats.ThreadsBySemester),
		ThreadsByFachsemester: mapFachsemesterSeries(stats.ThreadsByFachsemester),
		AssetsByFachsemester:  mapFachsemesterSeries(stats.AssetsByFachsemester),
		TopContributors:       mapContributors(stats.TopContributors),
		LoginsDaily:           mapSeries(stats.LoginsDaily),
		LoginsMonthly:         mapSeries(stats.LoginsMonthly),
		LoginsYearly:          mapSeries(stats.LoginsYearly),
		LoginsByHour:          mapHourSeries(stats.LoginsByHour),
		LoginsByWeekday:       mapWeekdaySeries(stats.LoginsByWeekday),
		ActiveAccountsDaily:   mapSeries(stats.ActiveAccountsDaily),
		ActiveAccountsMonthly: mapSeries(stats.ActiveAccountsMonthly),
		ActiveAccountsYearly:  mapSeries(stats.ActiveAccountsYearly),
		AssetsDaily:           mapSeries(stats.AssetsDaily),
		AssetsMonthly:         mapSeries(stats.AssetsMonthly),
		AssetsYearly:          mapSeries(stats.AssetsYearly),
		TopCategories:         mapCategorySeries(stats.TopCategories),
		LikesDaily:            mapSeries(stats.LikesDaily),
		LikesMonthly:          mapSeries(stats.LikesMonthly),
		LikesYearly:           mapSeries(stats.LikesYearly),
		ReactsDaily:           mapSeries(stats.ReactsDaily),
		ReactsMonthly:         mapSeries(stats.ReactsMonthly),
		ReactsYearly:          mapSeries(stats.ReactsYearly),
		TopEmojis:             mapEmojiSeries(stats.TopEmojis),
		TopLikedThreads:       mapThreadSeries(stats.TopLikedThreads),
		TopTags:               mapTagSeries(stats.TopTags),
		Trends: openapi.StatisticsTrends{
			Accounts:       mapTrend(stats.Trends.Accounts),
			Threads:        mapTrend(stats.Trends.Threads),
			Replies:        mapTrend(stats.Trends.Replies),
			Logins:         mapTrend(stats.Trends.Logins),
			Likes:          mapTrend(stats.Trends.Likes),
			Reacts:         mapTrend(stats.Trends.Reacts),
			Assets:         mapTrend(stats.Trends.Assets),
			ActiveAccounts: mapTrend(stats.Trends.ActiveAccounts),
		},
	}, nil
}

func mapTrend(t statistics_querier.TrendPoint) openapi.StatisticsTrend {
	return openapi.StatisticsTrend{Current: t.Current, Previous: t.Previous}
}

func mapEmojiSeries(points []statistics_querier.EmojiPoint) []openapi.StatisticsEmojiPoint {
	out := make([]openapi.StatisticsEmojiPoint, len(points))
	for i, p := range points {
		out[i] = openapi.StatisticsEmojiPoint{
			Emoji: p.Emoji,
			Count: p.Count,
		}
	}
	return out
}

func mapThreadSeries(points []statistics_querier.ThreadPoint) []openapi.StatisticsThreadPoint {
	out := make([]openapi.StatisticsThreadPoint, len(points))
	for i, p := range points {
		out[i] = openapi.StatisticsThreadPoint{
			Id:    openapi.Identifier(p.ID.String()),
			Title: p.Title,
			Slug:  p.Slug,
			Count: p.Count,
		}
	}
	return out
}

func mapTagSeries(points []statistics_querier.TagPoint) []openapi.StatisticsTagPoint {
	out := make([]openapi.StatisticsTagPoint, len(points))
	for i, p := range points {
		out[i] = openapi.StatisticsTagPoint{
			Name:        p.Name,
			ThreadCount: p.ThreadCount,
		}
	}
	return out
}

func mapSeries(points []statistics_querier.SeriesPoint) []openapi.StatisticsSeriesPoint {
	out := make([]openapi.StatisticsSeriesPoint, len(points))
	for i, p := range points {
		out[i] = openapi.StatisticsSeriesPoint{
			Date:  openapi_types.Date{Time: p.Date},
			Count: p.Count,
		}
	}
	return out
}

func mapSemesterSeries(points []statistics_querier.SemesterPoint) []openapi.StatisticsSemesterPoint {
	out := make([]openapi.StatisticsSemesterPoint, len(points))
	for i, p := range points {
		out[i] = openapi.StatisticsSemesterPoint{
			Term:  p.Term.String(),
			Count: p.Count,
		}
	}
	return out
}

func mapFachsemesterSeries(points []statistics_querier.FachsemesterPoint) []openapi.StatisticsFachsemesterPoint {
	out := make([]openapi.StatisticsFachsemesterPoint, len(points))
	for i, p := range points {
		out[i] = openapi.StatisticsFachsemesterPoint{
			Semester: p.Semester,
			Count:    p.Count,
		}
	}
	return out
}

func mapContributors(contributors []statistics_querier.Contributor) []openapi.StatisticsContributor {
	out := make([]openapi.StatisticsContributor, len(contributors))
	for i, c := range contributors {
		out[i] = openapi.StatisticsContributor{
			AccountId:    openapi.Identifier(c.AccountID.String()),
			Handle:       c.Handle,
			Name:         c.Name,
			Semester:     c.Semester,
			ThreadCount:  c.ThreadCount,
			LastThreadAt: c.LastThreadAt,
		}
	}
	return out
}

func mapHourSeries(points []statistics_querier.HourOfDayPoint) []openapi.StatisticsHourPoint {
	out := make([]openapi.StatisticsHourPoint, len(points))
	for i, p := range points {
		out[i] = openapi.StatisticsHourPoint{
			Hour:  p.Hour,
			Count: p.Count,
		}
	}
	return out
}

func mapWeekdaySeries(points []statistics_querier.WeekdayPoint) []openapi.StatisticsWeekdayPoint {
	out := make([]openapi.StatisticsWeekdayPoint, len(points))
	for i, p := range points {
		out[i] = openapi.StatisticsWeekdayPoint{
			Weekday: p.Weekday,
			Count:   p.Count,
		}
	}
	return out
}

func mapCategorySeries(points []statistics_querier.CategoryPoint) []openapi.StatisticsCategoryPoint {
	out := make([]openapi.StatisticsCategoryPoint, len(points))
	for i, p := range points {
		out[i] = openapi.StatisticsCategoryPoint{
			CategoryId:  openapi.Identifier(p.CategoryID.String()),
			Name:        p.Name,
			ThreadCount: p.ThreadCount,
		}
	}
	return out
}

func (a *Admin) AdminOCRAssetSkip(ctx context.Context, request openapi.AdminOCRAssetSkipRequestObject) (openapi.AdminOCRAssetSkipResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	id, err := xid.FromString(request.AssetId)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.InvalidArgument))
	}

	status, err := a.ocrProcessor.SkipAsset(ctx, id)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminOCRAssetSkip200JSONResponse{Status: status}, nil
}

// adminOCRReindexBatchLimit bounds how many previously-processed assets are
// reset to pending and re-queued per reindex request, so this stays a cheap
// admin action rather than an unbounded table scan.
const adminOCRReindexBatchLimit = 500

func (a *Admin) AdminGenerateTagMeanings(ctx context.Context, request openapi.AdminGenerateTagMeaningsRequestObject) (openapi.AdminGenerateTagMeaningsResponseObject, error) {
	draft, err := a.tagSuggester.DraftMeanings(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminGenerateTagMeanings200JSONResponse{
		AdminGenerateTagMeaningsOKJSONResponse: openapi.AdminGenerateTagMeaningsOKJSONResponse{
			Meanings: draft.Meanings,
			Added:    draft.Added,
			Skipped:  draft.Skipped,
		},
	}, nil
}

func (a *Admin) AdminOCRReindex(ctx context.Context, request openapi.AdminOCRReindexRequestObject) (openapi.AdminOCRReindexResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	ids, err := a.assetWriter.ResetOCRForReindex(ctx, adminOCRReindexBatchLimit)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if a.bus != nil {
		for _, id := range ids {
			_ = a.bus.SendCommand(ctx, &message.CommandProcessAssetOCR{ID: id})
		}
	}

	return openapi.AdminOCRReindex200JSONResponse{
		Reindexed: len(ids),
	}, nil
}

func (a *Admin) AdminSettingsGet(ctx context.Context, request openapi.AdminSettingsGetRequestObject) (openapi.AdminSettingsGetResponseObject, error) {
	if err := a.settingsManager.AuthoriseRead(ctx); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	info, err := a.instanceInfo.Get(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminSettingsGet200JSONResponse{
		AdminSettingsGetOKJSONResponse: openapi.AdminSettingsGetOKJSONResponse(
			serialiseSettings(info, getNetworkHeadersSample(ctx)),
		),
	}, nil
}

func (a *Admin) AdminSettingsUpdate(ctx context.Context, request openapi.AdminSettingsUpdateRequestObject) (openapi.AdminSettingsUpdateResponseObject, error) {
	content, err := opt.MapErr(opt.NewPtr(request.Body.Content), datagraph.NewRichText)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	authMode, err := opt.MapErr(opt.NewPtr(request.Body.AuthenticationMode), deserialiseAuthMode)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	registrationMode, err := opt.MapErr(opt.NewPtr(request.Body.RegistrationMode), deserialiseRegistrationMode)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	var motd opt.Optional[settings.MessageOfTheDay]
	if request.Body.Motd != nil {
		// An explicitly empty MOTD object is interpreted as a clear request.
		if request.Body.Motd.Content == nil &&
			request.Body.Motd.StartAt == nil &&
			request.Body.Motd.EndAt == nil &&
			request.Body.Motd.Metadata == nil {
			motd = opt.New(settings.MessageOfTheDay{})
		} else {
			var motdBody datagraph.Content
			if request.Body.Motd.Content != nil {
				motdBody, err = datagraph.NewRichText(*request.Body.Motd.Content)
				if err != nil {
					return nil, fault.Wrap(err, fctx.With(ctx))
				}
			}

			motd = opt.New(settings.MessageOfTheDay{
				Content:  motdBody,
				StartAt:  opt.NewPtr(request.Body.Motd.StartAt),
				EndAt:    opt.NewPtr(request.Body.Motd.EndAt),
				Metadata: opt.NewPtr((*map[string]any)(request.Body.Motd.Metadata)),
			})
		}
	}

	var services opt.Optional[settings.ServiceSettings]
	if request.Body.Services != nil {
		var rateLimit opt.Optional[settings.RateLimitServiceSettings]
		if request.Body.Services.RateLimiting != nil {
			rl := request.Body.Services.RateLimiting
			rateLimit = opt.New(settings.RateLimitServiceSettings{
				RateLimit:          opt.NewPtr(rl.RateLimit),
				RateLimitPeriod:    opt.NewPtrMap(rl.RateLimitPeriod, func(seconds int) time.Duration { return time.Duration(seconds) * time.Second }),
				RateLimitBucket:    opt.NewPtrMap(rl.RateLimitBucket, func(seconds int) time.Duration { return time.Duration(seconds) * time.Second }),
				RateLimitGuestCost: opt.NewPtr(rl.RateLimitGuestCost),
				CostOverrides:      opt.NewPtr(rl.CostOverrides),

				LoginMaxAttempts:     opt.NewPtr(rl.LoginMaxAttempts),
				LoginLockoutDuration: opt.NewPtrMap(rl.LoginLockoutDuration, func(seconds int) time.Duration { return time.Duration(seconds) * time.Second }),
			})
		}

		var clientIP opt.Optional[settings.ClientIPServiceSettings]
		if request.Body.Services.ClientIp != nil {
			ip := request.Body.Services.ClientIp
			var clientIPMode opt.Optional[settings.ClientIPMode]
			if ip.ClientIpMode != nil {
				mode, ok := mapOpenAPIClientIPMode(*ip.ClientIpMode)
				if !ok {
					return nil, fault.Wrap(
						fault.New("invalid client_ip_mode: "+string(*ip.ClientIpMode)),
						fctx.With(ctx),
						fmsg.WithDesc("invalid client IP mode", "The selected client IP mode is not valid."),
						ftag.With(ftag.InvalidArgument),
					)
				}
				clientIPMode = opt.New(mode)
			}

			var trustedProxyCIDRs opt.Optional[[]string]
			if ip.TrustedProxyCidrs != nil {
				normalised, invalid := settings.NormaliseTrustedProxyCIDRs(*ip.TrustedProxyCidrs)
				if len(invalid) > 0 {
					return nil, fault.Wrap(
						fault.New("invalid trusted_proxy_cidrs: "+strings.Join(invalid, ", ")),
						fctx.With(ctx),
						fmsg.WithDesc(
							"invalid trusted proxy CIDRs",
							"One or more trusted proxy CIDR values are invalid. Use values like 172.16.0.0/12 or 2001:db8::/32.",
						),
						ftag.With(ftag.InvalidArgument),
					)
				}
				trustedProxyCIDRs = opt.New(normalised)
			}

			clientIP = opt.New(settings.ClientIPServiceSettings{
				ClientIPMode:      clientIPMode,
				ClientIPHeader:    opt.NewPtr(ip.ClientIpHeader),
				TrustedProxyCIDRs: trustedProxyCIDRs,
			})
		}

		var moderation opt.Optional[settings.ModerationServiceSettings]
		if request.Body.Services.Moderation != nil {
			moderationBody := request.Body.Services.Moderation
			moderation = opt.New(settings.ModerationServiceSettings{
				ThreadBodyLengthMax: opt.NewPtr(moderationBody.ThreadBodyLengthMax),
				ReplyBodyLengthMax:  opt.NewPtr(moderationBody.ReplyBodyLengthMax),
				SignatureLengthMax:  opt.NewPtr(moderationBody.SignatureLengthMax),
				WordBlockList:       opt.NewPtr(moderationBody.WordBlockList),
				WordReportList:      opt.NewPtr(moderationBody.WordReportList),
			})
		}

		var robots opt.Optional[settings.RobotServiceSettings]
		if request.Body.Services.Robots != nil {
			robotSettings := settings.RobotServiceSettings{}

			if request.Body.Services.Robots.DefaultModel != nil {
				if _, err := model_ref.ParseID(string(*request.Body.Services.Robots.DefaultModel)); err != nil {
					return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.InvalidArgument))
				}
				robotSettings.DefaultModel = opt.New(string(*request.Body.Services.Robots.DefaultModel))
			}
			robots = opt.New(robotSettings)
		}

		var content opt.Optional[settings.ContentServiceSettings]
		if request.Body.Services.Content != nil {
			contentBody := request.Body.Services.Content
			content = opt.New(settings.ContentServiceSettings{
				RepliesPerPage: opt.NewPtr(contentBody.RepliesPerPage),
				ThreadsPerPage: opt.NewPtr(contentBody.ThreadsPerPage),
			})
		}

		var sessionSettings opt.Optional[settings.SessionServiceSettings]
		if request.Body.Services.Session != nil {
			sessionBody := request.Body.Services.Session
			sessionSettings = opt.New(settings.SessionServiceSettings{
				IdleTimeout:       opt.Map(opt.NewPtr(sessionBody.IdleTimeoutMinutes), minutesToDuration),
				RememberMeDefault: opt.Map(opt.NewPtr(sessionBody.RememberMeDefaultDays), daysToDuration),
				RememberMeMax:     opt.Map(opt.NewPtr(sessionBody.RememberMeMaxDays), daysToDuration),
			})
		}

		var assets opt.Optional[settings.AssetServiceSettings]
		if request.Body.Services.Assets != nil {
			assetsBody := request.Body.Services.Assets
			assets = opt.New(settings.AssetServiceSettings{
				MaxUploadSizeMB:  opt.NewPtr(assetsBody.MaxUploadSizeMb),
				OCRMaxFileSizeMB: opt.NewPtr(assetsBody.OcrMaxFileSizeMb),
				OCRTimeout:       opt.Map(opt.NewPtr(assetsBody.OcrTimeoutSeconds), secondsToDuration),
			})
		}

		var market opt.Optional[settings.MarketServiceSettings]
		if request.Body.Services.Market != nil {
			categories, err := deserialiseMarketCategories(request.Body.Services.Market.Categories)
			if err != nil {
				return nil, fault.Wrap(err, fctx.With(ctx))
			}
			market = opt.New(settings.MarketServiceSettings{
				Enabled:              opt.NewPtr(request.Body.Services.Market.Enabled),
				ListingDurationDays:  opt.NewPtr(request.Body.Services.Market.ListingDurationDays),
				ExpiredRetentionDays: opt.NewPtr(request.Body.Services.Market.ExpiredRetentionDays),
				Categories:           categories,
			})
		}

		var exam opt.Optional[settings.ExamServiceSettings]
		if b := request.Body.Services.Exam; b != nil {
			exams, err := deserialiseExamTypes(b.Exams)
			if err != nil {
				return nil, fault.Wrap(err, fctx.With(ctx))
			}
			required, err := deserialiseExamRequiredFields(b.RequiredFields)
			if err != nil {
				return nil, fault.Wrap(err, fctx.With(ctx))
			}
			exam = opt.New(settings.ExamServiceSettings{
				Enabled:        opt.NewPtr(b.Enabled),
				Exams:          exams,
				RequiredFields: required,
				LogoAsset:      opt.NewPtr(b.LogoAsset),
			})
		}

		var ai opt.Optional[settings.AIServiceSettings]
		if b := request.Body.Services.Ai; b != nil {
			ai = opt.New(settings.AIServiceSettings{
				ThreadSummary:        opt.NewPtr(b.ThreadSummary),
				TagSuggestion:        opt.NewPtr(b.TagSuggestion),
				SemesterSuggestion:   opt.NewPtr(b.SemesterSuggestion),
				LibraryAssist:        opt.NewPtr(b.LibraryAssist),
				PDFSummary:           opt.NewPtr(b.PdfSummary),
				PDFSummaryBackground: opt.NewPtr(b.PdfSummaryBackground),
				PDFSummaryNightOnly:  opt.NewPtr(b.PdfSummaryNightOnly),
				PDFSummaryLargeModel: opt.NewPtr(b.PdfSummaryLargeModel),
				PDFSummaryNightStart: opt.NewPtr(b.PdfSummaryNightStart),
				PDFSummaryNightEnd:   opt.NewPtr(b.PdfSummaryNightEnd),
			})
		}

		statistics := opt.Map(opt.NewPtr(request.Body.Services.Statistics), deserialiseStatisticsSettings)

		if clientIP.Ok() || rateLimit.Ok() || moderation.Ok() || robots.Ok() || content.Ok() || sessionSettings.Ok() || assets.Ok() || market.Ok() || ai.Ok() || exam.Ok() || statistics.Ok() {
			services = opt.New(settings.ServiceSettings{
				ClientIP:   clientIP,
				RateLimit:  rateLimit,
				Moderation: moderation,
				Robots:     robots,
				Content:    content,
				Session:    sessionSettings,
				Assets:     assets,
				Market:     market,
				AI:         ai,
				Exam:       exam,
				Statistics: statistics,
			})
		}
	}

	_, err = a.settingsManager.Set(ctx, settings.Settings{
		Title:              opt.NewPtr(request.Body.Title),
		Description:        opt.NewPtr(request.Body.Description),
		Content:            content,
		AccentColour:       opt.NewPtr(request.Body.AccentColour),
		AuthenticationMode: authMode,
		RegistrationMode:   registrationMode,
		Services:           services,
		Metadata:           opt.NewPtr((*map[string]any)(request.Body.Metadata)),
		Motd:               motd,
	})
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	a.usageCollector.ForgetConfig()

	info, err := a.instanceInfo.Get(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminSettingsUpdate200JSONResponse{
		AdminSettingsUpdateOKJSONResponse: openapi.AdminSettingsUpdateOKJSONResponse(
			serialiseSettings(info, nil),
		),
	}, nil
}

func mapOpenAPIClientIPMode(in openapi.ClientIPServiceSettingsClientIpMode) (settings.ClientIPMode, bool) {
	switch in {
	case openapi.SingleHeader:
		return settings.ClientIPModeSingleHeader, true
	case openapi.XffTrustedProxies:
		return settings.ClientIPModeXFFTrustedProxies, true
	case openapi.RemoteAddr:
		return settings.ClientIPModeRemoteAddr, true
	default:
		return settings.ClientIPMode{}, false
	}
}

func (a *Admin) AuditEventList(ctx context.Context, request openapi.AuditEventListRequestObject) (openapi.AuditEventListResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionViewAuditLog); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	page := opt.NewPtrMap(request.Params.Page, func(pq openapi.PaginationQuery) int {
		v, err := strconv.ParseInt(pq, 10, 32)
		if err != nil {
			return 1
		}
		return max(1, int(v))
	}).Or(1)

	params := pagination.NewPageParams(uint(page), 50)

	var eventTypes opt.Optional[[]audit.EventType]
	if request.Params.Types != nil && len(*request.Params.Types) > 0 {
		types, err := dt.MapErr(*request.Params.Types, func(t openapi.AuditEventType) (audit.EventType, error) {
			return audit.NewEventType(string(t))
		})
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.InvalidArgument))
		}
		eventTypes = opt.New(types)
	}

	var filterTimeRange opt.Optional[audit_querier.TimeRange]
	if request.Params.Range != nil {
		tr, err := timerange.Parse(*request.Params.Range)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.InvalidArgument))
		}

		if tr.Start.Ok() || tr.End.Ok() {
			var start, end time.Time
			tr.Start.Call(func(t time.Time) { start = t })
			tr.End.Call(func(t time.Time) { end = t })

			filterTimeRange = opt.New(audit_querier.TimeRange{
				Start: start,
				End:   end,
			})
		}
	}

	result, err := a.auditQuerier.List(ctx, params, audit_querier.Filter{
		Types:     eventTypes,
		TimeRange: filterTimeRange,
	})
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	events := dt.Map(result.Items, serialiseAuditEvent)
	eventList := openapi.AuditEventList(events)

	return openapi.AuditEventList200JSONResponse{
		AuditEventListOKJSONResponse: openapi.AuditEventListOKJSONResponse{
			CurrentPage: result.CurrentPage,
			Events:      &eventList,
			NextPage:    result.NextPage.Ptr(),
			PageSize:    result.Size,
			Results:     result.Results,
			TotalPages:  result.TotalPages,
		},
	}, nil
}

func (a *Admin) EmailQueueList(ctx context.Context, request openapi.EmailQueueListRequestObject) (openapi.EmailQueueListResponseObject, error) {
	page := opt.NewPtrMap(request.Params.Page, func(pq openapi.PaginationQuery) int {
		v, err := strconv.ParseInt(pq, 10, 32)
		if err != nil {
			return 1
		}
		return max(1, int(v))
	}).Or(1)

	params := pagination.NewPageParams(uint(page), 50)

	var statuses opt.Optional[[]email_queue.Status]
	if request.Params.Statuses != nil && len(*request.Params.Statuses) > 0 {
		parsedStatuses, err := dt.MapErr(*request.Params.Statuses, func(status openapi.EmailQueueStatus) (email_queue.Status, error) {
			return email_queue.NewStatus(string(status))
		})
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.InvalidArgument))
		}
		statuses = opt.New(parsedStatuses)
	}

	var filterTimeRange opt.Optional[email_queue_querier.TimeRange]
	if request.Params.Range != nil {
		tr, err := timerange.Parse(*request.Params.Range)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.InvalidArgument))
		}

		if tr.Start.Ok() || tr.End.Ok() {
			filterTimeRange = opt.New(email_queue_querier.TimeRange{
				Start: tr.Start,
				End:   tr.End,
			})
		}
	}

	result, err := a.emailQueueQuerier.List(ctx, params, email_queue_querier.Filter{
		Statuses:  statuses,
		Query:     opt.NewPtr(request.Params.Q),
		TimeRange: filterTimeRange,
	})
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	emails := dt.Map(result.Items, serialiseEmailQueueItem)
	emailList := openapi.EmailQueueList(emails)

	return openapi.EmailQueueList200JSONResponse{
		EmailQueueListOKJSONResponse: openapi.EmailQueueListOKJSONResponse{
			CurrentPage: result.CurrentPage,
			Emails:      &emailList,
			NextPage:    result.NextPage.Ptr(),
			PageSize:    result.Size,
			Results:     result.Results,
			TotalPages:  result.TotalPages,
		},
	}, nil
}

func (a *Admin) EmailQueueRetry(ctx context.Context, request openapi.EmailQueueRetryRequestObject) (openapi.EmailQueueRetryResponseObject, error) {
	emailID := email_queue.ID(deserialiseID(request.EmailId))
	if xid.ID(emailID) == xid.NilID() {
		return nil, fault.New("invalid email ID", fctx.With(ctx), ftag.With(ftag.InvalidArgument))
	}

	item, err := a.emailQueueService.RetryNow(ctx, emailID)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.EmailQueueRetry200JSONResponse(
		openapi.EmailQueueRetry200JSONResponse{
			EmailQueueGetOKJSONResponse: openapi.EmailQueueGetOKJSONResponse(
				serialiseEmailQueueItem(item),
			),
		},
	), nil
}

func serialiseEmailQueueItem(in *email_queue.Email) openapi.EmailQueueItem {
	out := openapi.EmailQueueItem{
		Id:               openapi.Identifier(xid.ID(in.ID).String()),
		QueuedAt:         in.CreatedAt,
		UpdatedAt:        in.UpdatedAt,
		RecipientAddress: openapi_types.Email(in.RecipientAddress),
		RecipientName:    in.RecipientName,
		Subject:          in.Subject,
		Status:           openapi.EmailQueueStatus(in.Status.String()),
		Attempts:         dt.Map(in.Attempts, serialiseEmailQueueAttempt),
		ProcessedAt:      in.ProcessedAt.Ptr(),
	}

	return out
}

func serialiseEmailQueueAttempt(in *email_queue.Attempt) openapi.EmailQueueAttempt {
	out := openapi.EmailQueueAttempt{
		Timestamp: in.Timestamp,
		Status:    openapi.EmailQueueAttemptStatus(in.Status.String()),
		Error:     in.Error.Ptr(),
	}
	return out
}

func (a *Admin) AuditEventGet(ctx context.Context, request openapi.AuditEventGetRequestObject) (openapi.AuditEventGetResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionViewAuditLog); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	id := deserialiseID(request.AuditEventId)

	auditLog, err := a.auditQuerier.Get(ctx, audit.AuditLogID(id))
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	event := serialiseAuditEvent(auditLog)

	return openapi.AuditEventGet200JSONResponse{
		AuditEventGetOKJSONResponse: openapi.AuditEventGetOKJSONResponse(event),
	}, nil
}

func (a *Admin) ModerationActionCreate(ctx context.Context, request openapi.ModerationActionCreateRequestObject) (openapi.ModerationActionCreateResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	enactedBy, err := session.GetAccountID(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	discriminator, err := request.Body.Discriminator()
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.InvalidArgument))
	}

	switch discriminator {
	case "purge_account":
		purgeBody, err := request.Body.AsModerationActionCreatePurgeAccount()
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.InvalidArgument))
		}

		accountID := account.AccountID(deserialiseID(purgeBody.AccountId))

		contentTypes, err := dt.MapErr(purgeBody.Include, func(ct openapi.ModerationActionPurgeAccountContentType) (action_dispatcher.ContentType, error) {
			return action_dispatcher.NewContentType(string(ct))
		})
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.InvalidArgument))
		}

		auditLog, err := a.actionDispatcher.PurgeAccountContent(
			ctx,
			accountID,
			opt.New(enactedBy),
			contentTypes,
		)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}

		props := serialiseAuditEventProps(auditLog)

		return openapi.ModerationActionCreate201JSONResponse{
			AuditEventCreatedOKJSONResponse: openapi.AuditEventCreatedOKJSONResponse(props),
		}, nil

	default:
		return nil, fault.Wrap(
			fault.New("unknown moderation action: "+discriminator),
			fctx.With(ctx),
			ftag.With(ftag.InvalidArgument),
		)
	}
}

func (i *Admin) AdminAccountBanCreate(ctx context.Context, request openapi.AdminAccountBanCreateRequestObject) (openapi.AdminAccountBanCreateResponseObject, error) {
	id, err := openapi.ResolveHandle(ctx, i.profileQuery, request.AccountHandle)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	accountID, err := session.GetAccountID(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	acc, err := i.accountQuery.GetByID(ctx, accountID)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if !acc.Admin {
		return nil, fault.Wrap(errNotAuthorised, fctx.With(ctx), ftag.With(ftag.PermissionDenied))
	}

	acc, err = i.as.Suspend(ctx, id)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminAccountBanCreate200JSONResponse{
		AccountGetOKJSONResponse: openapi.AccountGetOKJSONResponse{
			Body: serialiseAccount(acc),
		},
	}, nil
}

func (i *Admin) AdminAccountBanRemove(ctx context.Context, request openapi.AdminAccountBanRemoveRequestObject) (openapi.AdminAccountBanRemoveResponseObject, error) {
	id, err := openapi.ResolveHandle(ctx, i.profileQuery, request.AccountHandle)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	accountID, err := session.GetAccountID(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	acc, err := i.accountQuery.GetByID(ctx, accountID)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if !acc.Admin {
		return nil, fault.Wrap(errNotAuthorised, fctx.With(ctx), ftag.With(ftag.PermissionDenied))
	}

	acc, err = i.as.Reinstate(ctx, id)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminAccountBanRemove200JSONResponse{
		AccountGetOKJSONResponse: openapi.AccountGetOKJSONResponse{
			Body: serialiseAccount(acc),
		},
	}, nil
}

func (i *Admin) AdminAccountDelete(ctx context.Context, request openapi.AdminAccountDeleteRequestObject) (openapi.AdminAccountDeleteResponseObject, error) {
	id, err := openapi.ResolveHandle(ctx, i.profileQuery, request.AccountHandle)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	accountID, err := session.GetAccountID(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	requester, err := i.accountQuery.GetByID(ctx, accountID)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if !requester.Admin {
		return nil, fault.Wrap(errNotAuthorised, fctx.With(ctx), ftag.With(ftag.PermissionDenied))
	}

	if id == accountID {
		return nil, fault.Wrap(
			fault.New("administrators cannot delete their own account"),
			ftag.With(ftag.InvalidArgument),
			fctx.With(ctx),
			fmsg.WithDesc("invalid action", "administrators cannot delete their own account"),
		)
	}

	err = i.accountDeletion.Delete(ctx, id)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminAccountDelete204Response{}, nil
}

func (a *Admin) AccountList(ctx context.Context, request openapi.AccountListRequestObject) (openapi.AccountListResponseObject, error) {
	page := opt.NewPtrMap(request.Params.Page, func(s string) uint {
		v, err := strconv.ParseUint(s, 10, 32)
		if err != nil {
			return 1
		}
		return uint(max(1, int(v)))
	}).Or(1)

	params := pagination.NewPageParams(page, 50)

	filters := []account_search.Filter{}

	if request.Params.Q != nil {
		filters = append(filters, account_search.WithQuery(*request.Params.Q))
	}

	if request.Params.Sort != nil {
		filters = append(filters, account_search.WithSortBy(sortrule.Parse(*request.Params.Sort)))
	} else {
		filters = append(filters, account_search.WithSortBy(sortrule.Parse("-created_at")))
	}

	if request.Params.Roles != nil && len(*request.Params.Roles) > 0 {
		roleIDs := make([]xid.ID, 0, len(*request.Params.Roles))
		for _, id := range *request.Params.Roles {
			parsed, err := xid.FromString(string(id))
			if err != nil {
				return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.InvalidArgument))
			}
			roleIDs = append(roleIDs, parsed)
		}
		filters = append(filters, account_search.WithRoles(roleIDs))
	}

	if request.Params.Joined != nil {
		tr, err := timerange.Parse(*request.Params.Joined)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.InvalidArgument))
		}
		filters = append(filters, account_search.WithJoinedInRange(tr))
	}

	if request.Params.InvitedBy != nil && len(*request.Params.InvitedBy) > 0 {
		handles := dt.Map(*request.Params.InvitedBy, func(h openapi.AccountHandle) string {
			return string(h)
		})
		filters = append(filters, account_search.WithInvitedByHandles(handles))
	}

	if request.Params.Suspended != nil {
		filters = append(filters, account_search.WithSuspended(*request.Params.Suspended))
	}

	if request.Params.Admin != nil {
		filters = append(filters, account_search.WithAdmin(*request.Params.Admin))
	}

	if request.Params.Kind != nil {
		kind, err := account.NewAccountKind(string(*request.Params.Kind))
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.InvalidArgument))
		}
		filters = append(filters, account_search.WithKind(kind))
	}

	if request.Params.AuthService != nil && len(*request.Params.AuthService) > 0 {
		filters = append(filters, account_search.WithAuthServices(dt.Map(*request.Params.AuthService, func(v openapi.AuthProviderIdentifier) string {
			return string(v)
		})))
	}

	if request.Params.Semester != nil {
		ids, err := a.profileStats.AccountIDsInSemester(ctx, *request.Params.Semester)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		filters = append(filters, account_search.WithIDs(ids))
	}

	result, err := a.accountSearch.Search(ctx, params, filters...)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AccountList200JSONResponse{
		AccountListOKJSONResponse: openapi.AccountListOKJSONResponse{
			PageSize:    result.Size,
			Results:     result.Results,
			TotalPages:  result.TotalPages,
			CurrentPage: result.CurrentPage,
			NextPage:    result.NextPage.Ptr(),
			Accounts: dt.Map(result.Items, func(acc *account.AccountWithEdges) openapi.Account {
				return serialiseAccount(acc)
			}),
		},
	}, nil
}

func (i *Admin) AdminAccessKeyList(ctx context.Context, request openapi.AdminAccessKeyListRequestObject) (openapi.AdminAccessKeyListResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	list, err := i.akr.ListAllAsAdmin(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminAccessKeyList200JSONResponse{
		AdminAccessKeyListOKJSONResponse: openapi.AdminAccessKeyListOKJSONResponse{
			Keys: serialiseOwnedAccessKeyList(list),
		},
	}, nil
}

func (i *Admin) AdminAccessKeyDelete(ctx context.Context, request openapi.AdminAccessKeyDeleteRequestObject) (openapi.AdminAccessKeyDeleteResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	_, err := i.akr.RevokeAsAdmin(ctx, deserialiseID(request.AccessKeyId))
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.NoContentResponse{}, nil
}

func (i *Admin) AdminOAuthClientList(ctx context.Context, request openapi.AdminOAuthClientListRequestObject) (openapi.AdminOAuthClientListResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	clients, err := i.oauth.ListClients(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminOAuthClientList200JSONResponse{
		OAuthClientListOKJSONResponse: openapi.OAuthClientListOKJSONResponse(openapi.OAuthClientListResult{
			Clients: serialiseOAuthClientList(clients),
		}),
	}, nil
}

func (i *Admin) AdminOAuthClientCreate(ctx context.Context, request openapi.AdminOAuthClientCreateRequestObject) (openapi.AdminOAuthClientCreateResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	if request.Body == nil {
		return openapi.AdminOAuthClientCreate400Response{}, nil
	}

	permissions, err := session.GetPermissions(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	clientType, err := oauthresource.NewClientType(string(request.Body.Type))
	if err != nil {
		return openapi.AdminOAuthClientCreate400Response{}, nil
	}

	client, err := i.oauth.CreateClient(ctx, oauthservice.ClientCreate{
		AccountID:          account.AccountID(deserialiseID(request.Body.AccountId)),
		AccountPermissions: permissions,
		ClientID:           request.Body.ClientId,
		ClientSecretHash:   opt.NewPtr(request.Body.ClientSecretHash),
		Name:               request.Body.Name,
		Type:               clientType,
		ScopePolicy:        optionalOAuthScopePolicy(request.Body.ScopePolicy),
		RedirectURIs:       request.Body.RedirectUris,
		AllowedScopes:      request.Body.AllowedScopes,
		AllowedGrants:      request.Body.AllowedGrants,
	})
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminOAuthClientCreate200JSONResponse{
		OAuthClientOKJSONResponse: openapi.OAuthClientOKJSONResponse(serialiseOAuthClient(client)),
	}, nil
}

func (i *Admin) AdminOAuthClientGet(ctx context.Context, request openapi.AdminOAuthClientGetRequestObject) (openapi.AdminOAuthClientGetResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	client, err := i.oauth.GetClient(ctx, oauthresource.ClientID(deserialiseID(request.OauthClientId)))
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminOAuthClientGet200JSONResponse{
		OAuthClientOKJSONResponse: openapi.OAuthClientOKJSONResponse(serialiseOAuthClient(client)),
	}, nil
}

func (i *Admin) AdminOAuthClientUpdate(ctx context.Context, request openapi.AdminOAuthClientUpdateRequestObject) (openapi.AdminOAuthClientUpdateResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	if request.Body == nil {
		return openapi.AdminOAuthClientUpdate400Response{}, nil
	}

	client, err := i.oauth.UpdateClient(ctx, oauthresource.ClientID(deserialiseID(request.OauthClientId)), oauthservice.ClientUpdate{
		Name:             opt.NewPtr(request.Body.Name),
		ClientSecretHash: opt.NewPtr(request.Body.ClientSecretHash),
		ScopePolicy:      optionalOAuthScopePolicy(request.Body.ScopePolicy),
		RedirectURIs:     opt.NewPtr(request.Body.RedirectUris),
		AllowedScopes:    opt.NewPtr(request.Body.AllowedScopes),
		AllowedGrants:    opt.NewPtr(request.Body.AllowedGrants),
	})
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminOAuthClientUpdate200JSONResponse{
		OAuthClientOKJSONResponse: openapi.OAuthClientOKJSONResponse(serialiseOAuthClient(client)),
	}, nil
}

func (i *Admin) AdminOAuthClientDelete(ctx context.Context, request openapi.AdminOAuthClientDeleteRequestObject) (openapi.AdminOAuthClientDeleteResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if err := i.oauth.DeleteClient(ctx, oauthresource.ClientID(deserialiseID(request.OauthClientId))); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminOAuthClientDelete204Response{}, nil
}

func (i *Admin) AdminOAuthDeviceAuthorisationList(ctx context.Context, request openapi.AdminOAuthDeviceAuthorisationListRequestObject) (openapi.AdminOAuthDeviceAuthorisationListResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	devices, err := i.oauth.ListDeviceAuthorisations(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminOAuthDeviceAuthorisationList200JSONResponse{
		OAuthDeviceAuthorisationListOKJSONResponse: openapi.OAuthDeviceAuthorisationListOKJSONResponse(openapi.OAuthDeviceAuthorisationListResult{
			DeviceAuthorisations: serialiseOAuthDeviceAuthorisationList(devices),
		}),
	}, nil
}

func (i *Admin) AdminOAuthRefreshTokenList(ctx context.Context, request openapi.AdminOAuthRefreshTokenListRequestObject) (openapi.AdminOAuthRefreshTokenListResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	tokens, err := i.oauth.ListRefreshTokens(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminOAuthRefreshTokenList200JSONResponse{
		OAuthRefreshTokenListOKJSONResponse: openapi.OAuthRefreshTokenListOKJSONResponse(openapi.OAuthRefreshTokenListResult{
			Tokens: serialiseOAuthRefreshTokenList(tokens),
		}),
	}, nil
}

func (i *Admin) AdminOAuthRefreshTokenDelete(ctx context.Context, request openapi.AdminOAuthRefreshTokenDeleteRequestObject) (openapi.AdminOAuthRefreshTokenDeleteResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if err := i.oauth.RevokeRefreshToken(ctx, oauthresource.RefreshTokenID(deserialiseID(request.OauthRefreshTokenId))); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminOAuthRefreshTokenDelete204Response{}, nil
}

func optionalOAuthScopePolicy(in *openapi.OAuthClientScopePolicy) opt.Optional[oauthresource.ScopePolicy] {
	if in == nil {
		return opt.NewEmpty[oauthresource.ScopePolicy]()
	}

	v, err := oauthresource.NewScopePolicy(string(*in))
	if err != nil {
		return opt.NewEmpty[oauthresource.ScopePolicy]()
	}

	return opt.New(v)
}

func serialiseSettings(in *instance_info.Info, headers *openapi.NetworkHeadersSample) openapi.AdminSettingsProps {
	services := opt.Map(in.Settings.Services, serialiseServiceSettings).OrZero()
	if services.Market == nil {
		services.Market = &openapi.MarketServiceSettings{}
	}
	categories := serialiseMarketCategories(in.Settings.MarketCategories())
	services.Market.Categories = &categories
	if services.Exam == nil {
		services.Exam = &openapi.ExamServiceSettings{}
	}
	exams := serialiseExamTypes(in.Settings.Exams())
	services.Exam.Exams = &exams

	return openapi.AdminSettingsProps{
		AccentColour:       in.Settings.AccentColour.OrZero(),
		Description:        in.Settings.Description.OrZero(),
		Content:            in.Settings.Content.OrZero().HTML(),
		Title:              in.Settings.Title.OrZero(),
		AuthenticationMode: openapi.AuthMode(in.Settings.AuthenticationMode.Or(authentication.ModeHandle).String()),
		RegistrationMode:   openapi.RegistrationMode(in.Settings.RegistrationMode.Or(settings.RegistrationModePublic).String()),
		WebAddress:         in.WebAddress.String(),
		ApiAddress:         in.APIAddress.String(),
		Services:           &services,
		Metadata:           (*openapi.Metadata)(in.Settings.Metadata.Ptr()),
		Motd:               opt.Map(in.Settings.Motd, serialiseMOTD).Ptr(),
		Headers:            headers,
	}
}

func serialiseMOTD(in settings.MessageOfTheDay) openapi.MessageOfTheDay {
	return openapi.MessageOfTheDay{
		Content:  in.Content.HTML(),
		StartAt:  in.StartAt.Ptr(),
		EndAt:    in.EndAt.Ptr(),
		Metadata: (*openapi.Metadata)(in.Metadata.Ptr()),
	}
}

func serialiseServiceSettings(in settings.ServiceSettings) openapi.AdminSettingsServiceProps {
	return openapi.AdminSettingsServiceProps{
		ClientIp:     opt.Map(in.ClientIP, serialiseClientIPSettings).Ptr(),
		RateLimiting: opt.Map(in.RateLimit, serialiseRateLimitSettings).Ptr(),
		Moderation:   opt.Map(in.Moderation, serialiseModerationSettings).Ptr(),
		Robots:       opt.Map(in.Robots, serialiseRobotServiceSettings).Ptr(),
		Content:      opt.Map(in.Content, serialiseContentSettings).Ptr(),
		Session:      opt.Map(in.Session, serialiseSessionSettings).Ptr(),
		Assets:       opt.Map(in.Assets, serialiseAssetSettings).Ptr(),
		Market:       opt.Map(in.Market, serialiseMarketSettings).Ptr(),
		Ai:           opt.Map(in.AI, serialiseAISettings).Ptr(),
		Exam:         opt.Map(in.Exam, serialiseExamSettings).Ptr(),
		Statistics:   opt.Map(in.Statistics, serialiseStatisticsSettings).Ptr(),
	}
}

func serialiseExamSettings(in settings.ExamServiceSettings) openapi.ExamServiceSettings {
	return openapi.ExamServiceSettings{
		Enabled:        in.Enabled.Ptr(),
		Exams:          opt.Map(in.Exams, serialiseExamTypes).Ptr(),
		RequiredFields: in.RequiredFields.Ptr(),
		LogoAsset:      in.LogoAsset.Ptr(),
	}
}

func serialiseExamSubjects(in []settings.ExamSubject) openapi.ExamSubjectList {
	return dt.Map(in, func(c settings.ExamSubject) openapi.ExamSubject {
		return openapi.ExamSubject{Id: c.ID, Name: c.Name}
	})
}

func serialiseExamTypes(in []settings.ExamType) openapi.ExamTypeList {
	return dt.Map(in, func(e settings.ExamType) openapi.ExamType {
		out := openapi.ExamType{
			Id:            e.ID,
			Name:          e.Name,
			TitleTemplate: e.TitleTemplate,
			Subjects:      serialiseExamSubjects(e.Subjects),
		}
		if e.CategoryID != "" {
			out.CategoryId = &e.CategoryID
		}
		return out
	})
}

func deserialiseExamTypes(in *openapi.ExamTypeList) (opt.Optional[[]settings.ExamType], error) {
	if in == nil {
		return opt.NewEmpty[[]settings.ExamType](), nil
	}
	if len(*in) == 0 {
		return opt.NewEmpty[[]settings.ExamType](), fault.New("at least one exam is required", ftag.With(ftag.InvalidArgument))
	}

	seen := map[string]struct{}{}
	out := make([]settings.ExamType, 0, len(*in))
	for _, e := range *in {
		id := strings.TrimSpace(e.Id)
		name := strings.TrimSpace(e.Name)
		if id == "" || name == "" {
			return opt.NewEmpty[[]settings.ExamType](), fault.New("exam id and name are required", ftag.With(ftag.InvalidArgument))
		}
		if _, ok := seen[id]; ok {
			return opt.NewEmpty[[]settings.ExamType](), fault.New("duplicate exam id", ftag.With(ftag.InvalidArgument))
		}
		seen[id] = struct{}{}

		subjects, err := deserialiseExamSubjects(e.Subjects)
		if err != nil {
			return opt.NewEmpty[[]settings.ExamType](), err
		}

		categoryID := ""
		if e.CategoryId != nil && *e.CategoryId != "" {
			if _, err := xid.FromString(*e.CategoryId); err != nil {
				return opt.NewEmpty[[]settings.ExamType](), fault.Wrap(err, ftag.With(ftag.InvalidArgument))
			}
			categoryID = *e.CategoryId
		}

		out = append(out, settings.ExamType{
			ID:            id,
			Name:          name,
			TitleTemplate: strings.TrimSpace(e.TitleTemplate),
			CategoryID:    categoryID,
			Subjects:      subjects,
		})
	}

	return opt.New(out), nil
}

func deserialiseExamSubjects(in openapi.ExamSubjectList) ([]settings.ExamSubject, error) {
	if len(in) == 0 {
		return nil, fault.New("at least one subject is required", ftag.With(ftag.InvalidArgument))
	}

	seen := map[string]struct{}{}
	out := make([]settings.ExamSubject, 0, len(in))
	for _, c := range in {
		id := strings.TrimSpace(c.Id)
		name := strings.TrimSpace(c.Name)
		if id == "" || name == "" {
			return nil, fault.New("subject id and name are required", ftag.With(ftag.InvalidArgument))
		}
		if _, ok := seen[id]; ok {
			return nil, fault.New("duplicate subject id", ftag.With(ftag.InvalidArgument))
		}
		seen[id] = struct{}{}
		out = append(out, settings.ExamSubject{ID: id, Name: name})
	}

	return out, nil
}

func deserialiseExamRequiredFields(in *map[string]bool) (opt.Optional[map[string]bool], error) {
	if in == nil {
		return opt.NewEmpty[map[string]bool](), nil
	}
	out := map[string]bool{}
	for k, v := range *in {
		if !exam_protocol.IsField(k) {
			return opt.NewEmpty[map[string]bool](), fault.New("unknown exam protocol field", ftag.With(ftag.InvalidArgument))
		}
		out[k] = v
	}
	return opt.New(out), nil
}

func serialiseAISettings(in settings.AIServiceSettings) openapi.AIServiceSettings {
	return openapi.AIServiceSettings{
		ThreadSummary:        in.ThreadSummary.Ptr(),
		TagSuggestion:        in.TagSuggestion.Ptr(),
		SemesterSuggestion:   in.SemesterSuggestion.Ptr(),
		LibraryAssist:        in.LibraryAssist.Ptr(),
		PdfSummary:           in.PDFSummary.Ptr(),
		PdfSummaryBackground: in.PDFSummaryBackground.Ptr(),
		PdfSummaryNightOnly:  in.PDFSummaryNightOnly.Ptr(),
		PdfSummaryLargeModel: in.PDFSummaryLargeModel.Ptr(),
		PdfSummaryNightStart: in.PDFSummaryNightStart.Ptr(),
		PdfSummaryNightEnd:   in.PDFSummaryNightEnd.Ptr(),
	}
}

func serialiseMarketSettings(in settings.MarketServiceSettings) openapi.MarketServiceSettings {
	return openapi.MarketServiceSettings{
		Enabled:              in.Enabled.Ptr(),
		ListingDurationDays:  in.ListingDurationDays.Ptr(),
		ExpiredRetentionDays: in.ExpiredRetentionDays.Ptr(),
		Categories:           opt.Map(in.Categories, serialiseMarketCategories).Ptr(),
	}
}

func serialiseMarketCategories(in []settings.MarketCategory) openapi.MarketCategoryList {
	return dt.Map(in, func(c settings.MarketCategory) openapi.MarketCategory {
		return openapi.MarketCategory{Id: c.ID, Name: c.Name}
	})
}

func deserialiseMarketCategories(in *openapi.MarketCategoryList) (opt.Optional[[]settings.MarketCategory], error) {
	if in == nil {
		return opt.NewEmpty[[]settings.MarketCategory](), nil
	}
	if len(*in) == 0 {
		return opt.NewEmpty[[]settings.MarketCategory](), fault.New("at least one category is required", ftag.With(ftag.InvalidArgument))
	}

	seen := map[string]bool{}
	out := make([]settings.MarketCategory, 0, len(*in))
	for _, c := range *in {
		id := strings.TrimSpace(c.Id)
		name := strings.TrimSpace(c.Name)
		if id == "" || name == "" {
			return opt.NewEmpty[[]settings.MarketCategory](), fault.New("category id and name are required", ftag.With(ftag.InvalidArgument))
		}
		if seen[id] {
			return opt.NewEmpty[[]settings.MarketCategory](), fault.New("duplicate category id", ftag.With(ftag.InvalidArgument))
		}
		seen[id] = true
		out = append(out, settings.MarketCategory{ID: id, Name: name})
	}

	return opt.New(out), nil
}

func serialiseContentSettings(in settings.ContentServiceSettings) openapi.ContentServiceSettings {
	return openapi.ContentServiceSettings{
		RepliesPerPage: in.RepliesPerPage.Ptr(),
		ThreadsPerPage: in.ThreadsPerPage.Ptr(),
	}
}

func serialiseAssetSettings(in settings.AssetServiceSettings) openapi.AssetServiceSettings {
	return openapi.AssetServiceSettings{
		MaxUploadSizeMb:   in.MaxUploadSizeMB.Ptr(),
		OcrMaxFileSizeMb:  in.OCRMaxFileSizeMB.Ptr(),
		OcrTimeoutSeconds: opt.Map(in.OCRTimeout, durationToSeconds).Ptr(),
	}
}

func serialiseSessionSettings(in settings.SessionServiceSettings) openapi.SessionServiceSettings {
	return openapi.SessionServiceSettings{
		IdleTimeoutMinutes:    opt.Map(in.IdleTimeout, durationToMinutes).Ptr(),
		RememberMeDefaultDays: opt.Map(in.RememberMeDefault, durationToDays).Ptr(),
		RememberMeMaxDays:     opt.Map(in.RememberMeMax, durationToDays).Ptr(),
	}
}

func secondsToDuration(v int) time.Duration { return time.Duration(v) * time.Second }
func minutesToDuration(v int) time.Duration { return time.Duration(v) * time.Minute }
func durationToSeconds(d time.Duration) int { return int(d.Seconds()) }
func daysToDuration(v int) time.Duration    { return time.Duration(v) * time.Hour * 24 }
func durationToMinutes(d time.Duration) int { return int(d.Minutes()) }
func durationToDays(d time.Duration) int    { return int(d.Hours() / 24) }

func serialiseRobotServiceSettings(in settings.RobotServiceSettings) openapi.RobotServiceSettings {
	return openapi.RobotServiceSettings{
		DefaultModel: (*openapi.RobotModelRef)(in.DefaultModel.Ptr()),
	}
}

func serialiseClientIPSettings(in settings.ClientIPServiceSettings) openapi.ClientIPServiceSettings {
	return openapi.ClientIPServiceSettings{
		ClientIpMode: opt.Map(in.ClientIPMode, func(v settings.ClientIPMode) openapi.ClientIPServiceSettingsClientIpMode {
			return openapi.ClientIPServiceSettingsClientIpMode(v.String())
		}).Ptr(),
		ClientIpHeader:    in.ClientIPHeader.Ptr(),
		TrustedProxyCidrs: in.TrustedProxyCIDRs.Ptr(),
	}
}

func serialiseRateLimitSettings(in settings.RateLimitServiceSettings) openapi.RateLimitServiceSettings {
	return openapi.RateLimitServiceSettings{
		RateLimit:          in.RateLimit.Ptr(),
		RateLimitPeriod:    opt.Map(in.RateLimitPeriod, func(d time.Duration) int { return int(d.Seconds()) }).Ptr(),
		RateLimitBucket:    opt.Map(in.RateLimitBucket, func(d time.Duration) int { return int(d.Seconds()) }).Ptr(),
		RateLimitGuestCost: in.RateLimitGuestCost.Ptr(),
		CostOverrides:      in.CostOverrides.Ptr(),

		LoginMaxAttempts:     in.LoginMaxAttempts.Ptr(),
		LoginLockoutDuration: opt.Map(in.LoginLockoutDuration, func(d time.Duration) int { return int(d.Seconds()) }).Ptr(),
	}
}

func serialiseModerationSettings(in settings.ModerationServiceSettings) openapi.ModerationServiceSettings {
	return openapi.ModerationServiceSettings{
		ThreadBodyLengthMax: in.ThreadBodyLengthMax.Ptr(),
		ReplyBodyLengthMax:  in.ReplyBodyLengthMax.Ptr(),
		SignatureLengthMax:  in.SignatureLengthMax.Ptr(),
		WordBlockList:       in.WordBlockList.Ptr(),
		WordReportList:      in.WordReportList.Ptr(),
	}
}

func serialiseOwnedAccessKey(in *authentication.Authentication) openapi.OwnedAccessKey {
	return openapi.OwnedAccessKey{
		Id:        in.ID.String(),
		CreatedAt: in.Account.CreatedAt,
		ExpiresAt: in.Expires.Ptr(),
		Enabled:   !in.Disabled,
		Name:      in.Name.Or("Unnamed"),
		CreatedBy: serialiseProfileReferenceFromAccount(in.Account),
	}
}

func serialiseOwnedAccessKeyList(in []*authentication.Authentication) openapi.OwnedAccessKeyList {
	return dt.Map(in, serialiseOwnedAccessKey)
}

func serialiseAuditEvent(in *audit.AuditLog) openapi.AuditEvent {
	out := openapi.AuditEvent{
		Id:        openapi.Identifier(in.ID.String()),
		Type:      openapi.AuditEventType(in.Type.String()),
		Timestamp: in.CreatedAt,
	}

	in.EnactedBy.Call(func(acc account.Account) {
		ref := serialiseProfileReferenceFromAccount(acc)
		out.EnactedBy = &ref
	})

	var err error

	switch in.Type {
	case audit.EventTypeThreadDeleted:
		err = out.FromAuditEventThreadDeleted(openapi.AuditEventThreadDeleted{
			Type:     openapi.ThreadDeleted,
			ThreadId: openapi.Identifier(in.Target.OrZero().ID.String()),
		})

	case audit.EventTypeThreadReplyDeleted:
		err = out.FromAuditEventThreadReplyDeleted(openapi.AuditEventThreadReplyDeleted{
			Type:    openapi.ThreadReplyDeleted,
			ReplyId: openapi.Identifier(in.Target.OrZero().ID.String()),
		})

	case audit.EventTypeAccountSuspended:
		accountID := metadataString(in.Metadata, "account_id")
		err = out.FromAuditEventAccountSuspended(openapi.AuditEventAccountSuspended{
			Type:      openapi.AccountSuspended,
			AccountId: openapi.Identifier(accountID),
		})

	case audit.EventTypeAccountUnsuspended:
		accountID := metadataString(in.Metadata, "account_id")
		err = out.FromAuditEventAccountUnsuspended(openapi.AuditEventAccountUnsuspended{
			Type:      openapi.AccountUnsuspended,
			AccountId: openapi.Identifier(accountID),
		})

	case audit.EventTypeAccountContentPurged:
		accountID := metadataString(in.Metadata, "account_id")
		var included []openapi.ModerationActionPurgeAccountContentType
		if inc, ok := in.Metadata["included"].([]interface{}); ok {
			for _, item := range inc {
				if str, ok := item.(string); ok {
					included = append(included, openapi.ModerationActionPurgeAccountContentType(str))
				}
			}
		}

		err = out.FromAuditEventAccountContentPurged(openapi.AuditEventAccountContentPurged{
			Type:      openapi.AccountContentPurged,
			AccountId: openapi.Identifier(accountID),
			Included:  &included,
		})

	case audit.EventTypeModerationNoteCreated:
		accountID := metadataString(in.Metadata, "account_id")
		noteID := metadataString(in.Metadata, "note_id")
		err = out.FromAuditEventModerationNoteCreated(openapi.AuditEventModerationNoteCreated{
			Type:      openapi.ModerationNoteCreated,
			AccountId: openapi.Identifier(accountID),
			NoteId:    openapi.Identifier(noteID),
		})

	case audit.EventTypeModerationNoteDeleted:
		accountID := metadataString(in.Metadata, "account_id")
		noteID := metadataString(in.Metadata, "note_id")
		err = out.FromAuditEventModerationNoteDeleted(openapi.AuditEventModerationNoteDeleted{
			Type:      openapi.ModerationNoteDeleted,
			AccountId: openapi.Identifier(accountID),
			NoteId:    openapi.Identifier(noteID),
		})

	case audit.EventTypeAccountWarned:
		accountID := metadataString(in.Metadata, "account_id")
		warningID := metadataString(in.Metadata, "warning_id")
		err = out.FromAuditEventAccountWarned(openapi.AuditEventAccountWarned{
			Type:      openapi.AccountWarned,
			AccountId: openapi.Identifier(accountID),
			WarningId: openapi.Identifier(warningID),
		})

	case audit.EventTypeAccountWarningUpdated:
		accountID := metadataString(in.Metadata, "account_id")
		warningID := metadataString(in.Metadata, "warning_id")
		previousReason := metadataString(in.Metadata, "previous_reason")
		reason := metadataString(in.Metadata, "reason")
		err = out.FromAuditEventAccountWarningUpdated(openapi.AuditEventAccountWarningUpdated{
			Type:           openapi.AccountWarningUpdated,
			AccountId:      openapi.Identifier(accountID),
			WarningId:      openapi.Identifier(warningID),
			PreviousReason: previousReason,
			Reason:         reason,
		})

	case audit.EventTypeAccountWarningDeleted:
		accountID := metadataString(in.Metadata, "account_id")
		warningID := metadataString(in.Metadata, "warning_id")
		err = out.FromAuditEventAccountWarningDeleted(openapi.AuditEventAccountWarningDeleted{
			Type:      openapi.AccountWarningDeleted,
			AccountId: openapi.Identifier(accountID),
			WarningId: openapi.Identifier(warningID),
		})

	case audit.EventTypeAccountPasswordResetTokenIssued:
		accountID := metadataString(in.Metadata, "account_id")
		err = out.FromAuditEventAccountPasswordResetTokenIssued(openapi.AuditEventAccountPasswordResetTokenIssued{
			Type:      openapi.AccountPasswordResetTokenIssued,
			AccountId: openapi.Identifier(accountID),
		})

	case audit.EventTypeAccountPasswordResetEmailSent:
		accountID := metadataString(in.Metadata, "account_id")
		emailAddressID := metadataString(in.Metadata, "email_address_id")
		err = out.FromAuditEventAccountPasswordResetEmailSent(openapi.AuditEventAccountPasswordResetEmailSent{
			Type:           openapi.AccountPasswordResetEmailSent,
			AccountId:      openapi.Identifier(accountID),
			EmailAddressId: openapi.Identifier(emailAddressID),
		})

	case audit.EventTypeAccessGrantUpdated:
		var expiresAt *time.Time
		if raw := metadataString(in.Metadata, "expires_at"); raw != "" {
			if t, perr := time.Parse(time.RFC3339, raw); perr == nil {
				expiresAt = &t
			}
		}
		var note *string
		if raw := metadataString(in.Metadata, "note"); raw != "" {
			note = &raw
		}
		var reason *string
		if raw := metadataString(in.Metadata, "reason"); raw != "" {
			reason = &raw
		}
		err = out.FromAuditEventAccessGrantUpdated(openapi.AuditEventAccessGrantUpdated{
			Type:      openapi.AccessGrantUpdated,
			AccountId: openapi.Identifier(metadataString(in.Metadata, "account_id")),
			PassId:    openapi.Identifier(metadataString(in.Metadata, "pass_id")),
			PassName:  metadataString(in.Metadata, "pass_name"),
			Status:    openapi.AccessGrantStatus(metadataString(in.Metadata, "status")),
			ExpiresAt: expiresAt,
			Note:      note,
			Reason:    reason,
		})

	case audit.EventTypeAccessPassUpdated:
		err = out.FromAuditEventAccessPassUpdated(openapi.AuditEventAccessPassUpdated{
			Type:     openapi.AccessPassUpdated,
			PassId:   openapi.Identifier(metadataString(in.Metadata, "pass_id")),
			PassName: metadataString(in.Metadata, "pass_name"),
			Action:   openapi.AuditEventAccessPassUpdatedAction(metadataString(in.Metadata, "action")),
		})
	}

	if err != nil {
		panic(err)
	}

	return out
}

func serialiseAuditEventProps(in *audit.AuditLog) openapi.AuditEventProps {
	var enactedBy *openapi.ProfileReference
	in.EnactedBy.Call(func(acc account.Account) {
		ref := serialiseProfileReferenceFromAccount(acc)
		enactedBy = &ref
	})

	return openapi.AuditEventProps{
		Id:        openapi.Identifier(in.ID.String()),
		Type:      openapi.AuditEventType(in.Type.String()),
		Timestamp: in.CreatedAt,
		EnactedBy: enactedBy,
	}
}

func metadataString(metadata map[string]any, key string) string {
	if metadata == nil {
		return ""
	}

	value, ok := metadata[key]
	if !ok || value == nil {
		return ""
	}

	switch v := value.(type) {
	case string:
		return v
	case fmt.Stringer:
		return v.String()
	default:
		return fmt.Sprint(v)
	}
}

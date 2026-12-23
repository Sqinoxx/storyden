package bindings

import (
	"context"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/opt"

	usage_data "github.com/Southclaws/storyden/app/resources/analytics"
	"github.com/Southclaws/storyden/app/resources/rbac"
	"github.com/Southclaws/storyden/app/resources/settings"
	"github.com/Southclaws/storyden/app/services/analytics"
	"github.com/Southclaws/storyden/app/services/authentication/session"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
)

func (a *Admin) AdminStatisticsCollectionGet(ctx context.Context, request openapi.AdminStatisticsCollectionGetRequestObject) (openapi.AdminStatisticsCollectionGetResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionViewStatistics); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	st, err := a.usage.Status(ctx, time.Now())
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	part := func(count int, since string) openapi.StatisticsCollectionPart {
		return openapi.StatisticsCollectionPart{
			Count: count,
			Since: opt.NewIf(since, func(s string) bool { return s != "" }).Ptr(),
		}
	}

	serverSince := ""
	if st.ServerSince != nil {
		serverSince = usage_data.Day(*st.ServerSince)
	}

	return openapi.AdminStatisticsCollectionGet200JSONResponse{
		Settings:       serialiseResolvedStatisticsSettings(st.Config),
		Events:         part(st.Events, st.EventsSince),
		Activity:       part(st.ActivityDays, st.ActivitySince),
		Counters:       part(st.Counters, st.CountersSince),
		Server:         part(st.ServerHours, serverSince),
		EventsByKind:   st.EventsByKindAll,
		EventsByKind7d: st.EventsByKind7d,
	}, nil
}

func (a *Admin) AdminStatisticsCollectionDelete(ctx context.Context, request openapi.AdminStatisticsCollectionDeleteRequestObject) (openapi.AdminStatisticsCollectionDeleteResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if err := a.usage.Delete(ctx, analytics.Scope(request.Params.Scope)); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminStatisticsCollectionDelete204Response{}, nil
}

func deserialiseStatisticsSettings(in openapi.StatisticsServiceSettings) settings.StatisticsServiceSettings {
	return settings.StatisticsServiceSettings{
		Enabled:               opt.NewPtr(in.Enabled),
		Pages:                 opt.NewPtr(in.Pages),
		Activity:              opt.NewPtr(in.Activity),
		Devices:               opt.NewPtr(in.Devices),
		Search:                opt.NewPtr(in.Search),
		Files:                 opt.NewPtr(in.Files),
		Notifications:         opt.NewPtr(in.Notifications),
		Logins:                opt.NewPtr(in.Logins),
		AI:                    opt.NewPtr(in.Ai),
		Performance:           opt.NewPtr(in.Performance),
		Server:                opt.NewPtr(in.Server),
		IncludeTeam:           opt.NewPtr(in.IncludeTeam),
		RawRetentionDays:      opt.NewPtr(in.RawRetentionDays),
		ActivityRetentionDays: opt.NewPtr(in.ActivityRetentionDays),
	}
}

func serialiseStatisticsSettings(in settings.StatisticsServiceSettings) openapi.StatisticsServiceSettings {
	return openapi.StatisticsServiceSettings{
		Enabled:               in.Enabled.Ptr(),
		Pages:                 in.Pages.Ptr(),
		Activity:              in.Activity.Ptr(),
		Devices:               in.Devices.Ptr(),
		Search:                in.Search.Ptr(),
		Files:                 in.Files.Ptr(),
		Notifications:         in.Notifications.Ptr(),
		Logins:                in.Logins.Ptr(),
		Ai:                    in.AI.Ptr(),
		Performance:           in.Performance.Ptr(),
		Server:                in.Server.Ptr(),
		IncludeTeam:           in.IncludeTeam.Ptr(),
		RawRetentionDays:      in.RawRetentionDays.Ptr(),
		ActivityRetentionDays: in.ActivityRetentionDays.Ptr(),
	}
}

func serialiseResolvedStatisticsSettings(in settings.Statistics) openapi.StatisticsServiceSettings {
	return openapi.StatisticsServiceSettings{
		Enabled:               &in.Enabled,
		Pages:                 &in.Pages,
		Activity:              &in.Activity,
		Devices:               &in.Devices,
		Search:                &in.Search,
		Files:                 &in.Files,
		Notifications:         &in.Notifications,
		Logins:                &in.Logins,
		Ai:                    &in.AI,
		Performance:           &in.Performance,
		Server:                &in.Server,
		IncludeTeam:           &in.IncludeTeam,
		RawRetentionDays:      &in.RawRetentionDays,
		ActivityRetentionDays: &in.ActivityRetentionDays,
	}
}

package bindings

import (
	"context"
	"slices"

	"github.com/Southclaws/dt"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/opt"

	"github.com/Southclaws/storyden/app/resources/account/account_querier"
	"github.com/Southclaws/storyden/app/resources/account/authentication"
	"github.com/Southclaws/storyden/app/resources/asset"
	"github.com/Southclaws/storyden/app/resources/cachecontrol"
	"github.com/Southclaws/storyden/app/resources/settings"
	"github.com/Southclaws/storyden/app/services/authentication/session"
	"github.com/Southclaws/storyden/app/services/branding/banner"
	"github.com/Southclaws/storyden/app/services/branding/icon"
	"github.com/Southclaws/storyden/app/services/reqinfo"
	"github.com/Southclaws/storyden/app/services/system/instance_info"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
)

type Info struct {
	systemInfo  *instance_info.Provider
	accountInfo *account_querier.Querier
	is          icon.Service
	os          banner.Service
}

func NewInfo(systemInfo *instance_info.Provider, accountInfo *account_querier.Querier, is icon.Service, os banner.Service) Info {
	return Info{
		systemInfo:  systemInfo,
		accountInfo: accountInfo,
		is:          is,
		os:          os,
	}
}

func (i Info) GetSession(ctx context.Context, request openapi.GetSessionRequestObject) (openapi.GetSessionResponseObject, error) {
	info, err := i.systemInfo.Get(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	sessionInfo := openapi.SessionInfo{
		Info: serialiseInfo(info),
		Client: &openapi.ClientInfo{
			IpAddress: reqinfo.GetClientAddress(ctx),
			IpAddressSsr: opt.NewIf(reqinfo.GetSSRClientAddress(ctx), func(v string) bool {
				return v != ""
			}).Ptr(),
		},
	}

	if accountID, ok := session.GetOptAccountID(ctx).Get(); ok {
		accountData, err := i.accountInfo.GetByID(ctx, accountID)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}

		account := serialiseAccount(accountData)
		sessionInfo.Account = &account
	}

	return openapi.GetSession200JSONResponse{
		GetSessionOKJSONResponse: openapi.GetSessionOKJSONResponse{
			Body: sessionInfo,
			Headers: openapi.GetSessionOKResponseHeaders{
				CacheControl: getAuthStateCacheControl(ctx, "no-cache"),
			},
		},
	}, nil
}

func (i Info) GetInfo(ctx context.Context, request openapi.GetInfoRequestObject) (openapi.GetInfoResponseObject, error) {
	info, err := i.systemInfo.Get(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.GetInfo200JSONResponse{
		GetInfoOKJSONResponse: openapi.GetInfoOKJSONResponse(serialiseInfo(info)),
	}, nil
}

func (i Info) IconGet(ctx context.Context, request openapi.IconGetRequestObject) (openapi.IconGetResponseObject, error) {
	a, r, err := i.is.Get(ctx, string(request.IconSize))
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.IconGet200AsteriskResponse{
		AssetGetOKAsteriskResponse: openapi.AssetGetOKAsteriskResponse{
			Body:          r,
			ContentType:   a.MIME.String(),
			ContentLength: int64(a.Size),
			Headers:       brandingCacheHeaders(a, "public, max-age=31536000"),
		},
	}, nil
}

// brandingCacheHeaders derives cache validators from the asset's xid, which
// embeds the time its row was created. Re-uploading branding inserts a new row
// (and asset_querier serves the newest), so the validator changes exactly when
// the bytes do. Without this the generated visitor emits empty ETag and
// Last-Modified headers, which caches treat as invalid.
func brandingCacheHeaders(a *asset.Asset, cacheControl string) openapi.AssetGetOKResponseHeaders {
	etag := cachecontrol.NewETag(a.ID.Time())

	return openapi.AssetGetOKResponseHeaders{
		CacheControl: cacheControl,
		ETag:         etag.String(),
		LastModified: cachecontrol.HTTPDate(etag.Time),
	}
}

func (i Info) IconUpload(ctx context.Context, request openapi.IconUploadRequestObject) (openapi.IconUploadResponseObject, error) {
	// This route bypasses the OpenAPI validator so the body can be streamed,
	// which means its authorisation must be applied here instead.
	if err := AuthoriseOperation(ctx, "IconUpload"); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	err := i.is.Upload(ctx, request.Body)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.IconUpload200Response{}, nil
}

func (i Info) BannerGet(ctx context.Context, request openapi.BannerGetRequestObject) (openapi.BannerGetResponseObject, error) {
	a, r, err := i.os.Get(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.BannerGet200AsteriskResponse{
		AssetGetOKAsteriskResponse: openapi.AssetGetOKAsteriskResponse{
			Body:          r,
			ContentType:   a.MIME.String(),
			ContentLength: int64(a.Size),
			Headers:       brandingCacheHeaders(a, "public, max-age=3600"),
		},
	}, nil
}

func (i Info) BannerUpload(ctx context.Context, request openapi.BannerUploadRequestObject) (openapi.BannerUploadResponseObject, error) {
	// This route bypasses the OpenAPI validator so the body can be streamed,
	// which means its authorisation must be applied here instead.
	if err := AuthoriseOperation(ctx, "BannerUpload"); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	err := i.os.Upload(ctx, request.Body)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.BannerUpload200Response{}, nil
}

func serialiseInfo(info *instance_info.Info) openapi.Info {
	return openapi.Info{
		Title:                           info.Settings.Title.OrZero(),
		Description:                     info.Settings.Description.OrZero(),
		Content:                         info.Settings.Content.OrZero().HTML(),
		AccentColour:                    info.Settings.AccentColour.OrZero(),
		OnboardingStatus:                openapi.OnboardingStatus(info.OnboardingStatus.String()),
		AuthenticationMode:              openapi.AuthMode(info.Settings.AuthenticationMode.Or(authentication.ModeHandle).String()),
		RegistrationMode:                openapi.RegistrationMode(info.Settings.RegistrationMode.Or(settings.RegistrationModePublic).String()),
		Capabilities:                    serialiseCapabilitiesList(info.Capabilities),
		MarketplaceEnabled:              opt.New(info.Settings.MarketEnabled()).Ptr(),
		ExamProtocolsEnabled:            opt.New(info.Settings.ExamEnabled()).Ptr(),
		MarketplaceCategories:           opt.New(serialiseMarketCategories(info.Settings.MarketCategories())).Ptr(),
		MarketplaceListingDurationDays:  opt.New(int(info.Settings.ListingDuration().Hours() / 24)).Ptr(),
		MarketplaceExpiredRetentionDays: opt.New(int(info.Settings.ExpiredListingRetention().Hours() / 24)).Ptr(),
		AiFeatures:                      serialiseAIFeatures(info),
		WebAddress:                      info.WebAddress.String(),
		ApiAddress:                      info.APIAddress.String(),
		MaxUploadSizeMb:                 maxUploadSizeMB(info.Settings),
		Metadata:                        (*openapi.Metadata)(info.Settings.Metadata.Ptr()),
		Motd:                            opt.Map(info.Settings.Motd, serialiseMOTD).Ptr(),
	}
}

func serialiseAIFeatures(info *instance_info.Info) *openapi.AIFeatureFlags {
	genAI := slices.Contains(info.Capabilities, instance_info.CapabilityGenAI)
	return &openapi.AIFeatureFlags{
		ThreadSummary:      genAI && info.Settings.AIThreadSummaryEnabled(),
		TagSuggestion:      genAI && info.Settings.AITagSuggestionEnabled(),
		SemesterSuggestion: info.Settings.AISemesterSuggestionEnabled(),
		LibraryAssist:      genAI && info.Settings.AILibraryAssistEnabled(),
		PdfSummary:         genAI && info.Settings.AIPDFSummaryEnabled(),
		SimilarThreads:     slices.Contains(info.Capabilities, instance_info.CapabilitySemdex),
	}
}

// maxUploadSizeMB reports the effective upload size limit so clients (not
// just admins) can reject oversized files before spending bandwidth on them.
// Falls back to the same default as config.Config.MaxUploadSizeMB in case
// settings were never hydrated (e.g. a settings row predating this field).
func maxUploadSizeMB(s *settings.Settings) *int {
	def := 50

	services, ok := s.Services.Get()
	if !ok {
		return &def
	}

	assets, ok := services.Assets.Get()
	if !ok {
		return &def
	}

	if v, ok := assets.MaxUploadSizeMB.Get(); ok && v > 0 {
		return &v
	}

	return &def
}

func serialiseCapabilitiesList(cs instance_info.Capabilities) openapi.InstanceCapabilityList {
	return dt.Map(cs, func(c instance_info.Capability) openapi.InstanceCapability {
		return openapi.InstanceCapability(c.String())
	})
}

package bindings

import (
	"context"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/ftag"

	"github.com/Southclaws/storyden/app/resources/rbac"
	"github.com/Southclaws/storyden/app/services/authentication/session"
	"github.com/Southclaws/storyden/app/services/system/storage_volumes"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
)

func (a *Admin) AdminStorageGet(ctx context.Context, request openapi.AdminStorageGetRequestObject) (openapi.AdminStorageGetResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminStorageGet200JSONResponse{
		AdminStorageOKJSONResponse: openapi.AdminStorageOKJSONResponse(serialiseAdminStorage(a.storageVolumes.Get())),
	}, nil
}

func (a *Admin) AdminStorageUpdate(ctx context.Context, request openapi.AdminStorageUpdateRequestObject) (openapi.AdminStorageUpdateResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if request.Body == nil {
		return nil, fault.New("missing body", fctx.With(ctx), ftag.With(ftag.InvalidArgument))
	}

	if on := request.Body.Automount; on != nil {
		if err := a.storageVolumes.SetAutomount(*on); err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
	}

	return openapi.AdminStorageUpdate200JSONResponse{
		AdminStorageOKJSONResponse: openapi.AdminStorageOKJSONResponse(serialiseAdminStorage(a.storageVolumes.Get())),
	}, nil
}

func serialiseAdminStorage(s storage_volumes.Status) openapi.AdminStorage {
	vols := make([]openapi.AdminStorageVolume, len(s.Volumes))
	for i, v := range s.Volumes {
		vols[i] = openapi.AdminStorageVolume{
			Path:    v.Path,
			Primary: v.Primary,
			Online:  v.Online,
		}
		if v.Online {
			total, used, free := int64(v.Total), int64(v.Used), int64(v.Free)
			vols[i].Total, vols[i].Used, vols[i].Free = &total, &used, &free
		}
	}

	host := openapi.AdminStorageHost{Installed: s.Host.Installed, LastRun: s.Host.LastRun}
	if s.Host.Result != "" {
		host.Result = &s.Host.Result
	}

	return openapi.AdminStorage{
		Volumes:   vols,
		Automount: s.Automount,
		Host:      host,
	}
}

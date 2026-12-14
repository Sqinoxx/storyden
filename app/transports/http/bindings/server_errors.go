package bindings

import (
	"context"

	"github.com/Southclaws/dt"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/ftag"
	"github.com/Southclaws/opt"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/pagination"
	"github.com/Southclaws/storyden/app/resources/rbac"
	"github.com/Southclaws/storyden/app/resources/server_error"
	"github.com/Southclaws/storyden/app/services/authentication/session"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
)

type ServerErrors struct {
	repo *server_error.Repository
}

func NewServerErrors(repo *server_error.Repository) ServerErrors {
	return ServerErrors{repo: repo}
}

func (h *ServerErrors) AdminServerErrorList(ctx context.Context, request openapi.AdminServerErrorListRequestObject) (openapi.AdminServerErrorListResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	result, err := h.repo.List(ctx, deserialisePageParams(request.Params.Page, 50), server_error.Filter{
		Resolved: opt.NewPtr(request.Params.Resolved),
	})
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminServerErrorList200JSONResponse{
		ServerErrorListOKJSONResponse: openapi.ServerErrorListOKJSONResponse(serialiseServerErrorList(result)),
	}, nil
}

func (h *ServerErrors) AdminServerErrorResolveAll(ctx context.Context, request openapi.AdminServerErrorResolveAllRequestObject) (openapi.AdminServerErrorResolveAllResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if _, err := h.repo.ResolveAll(ctx); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminServerErrorResolveAll204Response{}, nil
}

func (h *ServerErrors) AdminServerErrorUpdate(ctx context.Context, request openapi.AdminServerErrorUpdateRequestObject) (openapi.AdminServerErrorUpdateResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	id, err := xid.FromString(request.ServerErrorId)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.InvalidArgument))
	}

	updated, err := h.repo.SetResolved(ctx, server_error.ID(id), request.Body.Resolved)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminServerErrorUpdate200JSONResponse{
		ServerErrorUpdateOKJSONResponse: openapi.ServerErrorUpdateOKJSONResponse(serialiseServerError(updated)),
	}, nil
}

func (h *ServerErrors) AdminServerErrorDelete(ctx context.Context, request openapi.AdminServerErrorDeleteRequestObject) (openapi.AdminServerErrorDeleteResponseObject, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	id, err := xid.FromString(request.ServerErrorId)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.InvalidArgument))
	}

	if err := h.repo.Delete(ctx, server_error.ID(id)); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.AdminServerErrorDelete204Response{}, nil
}

func serialiseServerError(in *server_error.ServerError) openapi.ServerError {
	return openapi.ServerError{
		Id:          in.ID.String(),
		Method:      in.Method,
		Route:       in.Route,
		Status:      in.Status,
		Message:     in.Message,
		Panic:       in.Panic,
		Count:       in.Count,
		FirstSeenAt: in.FirstSeenAt,
		LastSeenAt:  in.LastSeenAt,
		LastTraceId: in.LastTraceID.Ptr(),
		ResolvedAt:  in.ResolvedAt.Ptr(),
	}
}

func serialiseServerErrorList(in pagination.Result[*server_error.ServerError]) openapi.ServerErrorListResult {
	return openapi.ServerErrorListResult{
		ServerErrors: dt.Map(in.Items, serialiseServerError),
		CurrentPage:  in.CurrentPage,
		NextPage:     in.NextPage.Ptr(),
		PageSize:     in.Size,
		Results:      in.Results,
		TotalPages:   in.TotalPages,
	}
}

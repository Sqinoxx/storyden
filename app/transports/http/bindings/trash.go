package bindings

import (
	"context"

	"github.com/Southclaws/dt"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/opt"

	trash_resource "github.com/Southclaws/storyden/app/resources/trash"
	"github.com/Southclaws/storyden/app/services/trash"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
)

const trashPageSize = 50

type Trash struct {
	service *trash.Service
}

func NewTrash(service *trash.Service) Trash {
	return Trash{service: service}
}

func (h *Trash) TrashList(ctx context.Context, request openapi.TrashListRequestObject) (openapi.TrashListResponseObject, error) {
	scope := trash_resource.Scope{
		OnlyOwnDeletions: opt.NewPtr(request.Params.Scope).Or(openapi.TrashListParamsScopeMine) == openapi.TrashListParamsScopeMine,
	}

	result, err := h.service.List(ctx, scope, deserialisePageParams(request.Params.Page, trashPageSize))
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.TrashList200JSONResponse{
		TrashListOKJSONResponse: openapi.TrashListOKJSONResponse{
			CurrentPage: result.CurrentPage,
			NextPage:    result.NextPage.Ptr(),
			PageSize:    result.Size,
			Results:     result.Results,
			TotalPages:  result.TotalPages,
			Items:       dt.Map(result.Items, serialiseTrashItem),
		},
	}, nil
}

func (h *Trash) TrashRestore(ctx context.Context, request openapi.TrashRestoreRequestObject) (openapi.TrashRestoreResponseObject, error) {
	item, err := h.service.Restore(ctx, openapi.ParseID(request.TrashItemId))
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.TrashRestore200JSONResponse{
		TrashRestoreOKJSONResponse: openapi.TrashRestoreOKJSONResponse(serialiseTrashItem(item)),
	}, nil
}

func serialiseTrashItem(in *trash_resource.Item) openapi.TrashItem {
	return openapi.TrashItem{
		Id:          *openapi.IdentifierFrom(in.ID),
		Kind:        openapi.TrashItemKind(in.Kind.String()),
		Slug:        in.Slug,
		Title:       in.Title,
		Description: in.Description,
		Owner:       serialiseProfileReference(in.Owner),
		DeletedBy:   opt.PtrMap(in.DeletedBy, serialiseProfileReference),
		DeletedAt:   in.DeletedAt,
		ExpiresAt:   in.ExpiresAt(),
	}
}

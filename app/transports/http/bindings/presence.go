package bindings

import (
	"context"
	"sort"
	"strings"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/opt"

	"github.com/Southclaws/storyden/app/resources/post/category"
	"github.com/Southclaws/storyden/app/resources/profile"
	"github.com/Southclaws/storyden/app/resources/profile/profile_querier"
	"github.com/Southclaws/storyden/app/services/analytics"
	"github.com/Southclaws/storyden/app/services/authentication/session"
	"github.com/Southclaws/storyden/app/services/presence"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
)

type Presence struct {
	tracker      *presence.Tracker
	profileQuery *profile_querier.Querier
	usage        *analytics.Collector
}

func NewPresence(tracker *presence.Tracker, profileQuery *profile_querier.Querier, usage *analytics.Collector) Presence {
	return Presence{tracker: tracker, profileQuery: profileQuery, usage: usage}
}

func (h *Presence) PresenceHeartbeat(ctx context.Context, request openapi.PresenceHeartbeatRequestObject) (openapi.PresenceHeartbeatResponseObject, error) {
	accountID, err := session.GetAccountID(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	categoryID := opt.NewEmpty[category.CategoryID]()
	if request.Body != nil && request.Body.CategoryId != nil {
		categoryID = opt.New(category.CategoryID(openapi.ParseID(*request.Body.CategoryId)))
	}

	counts, err := h.tracker.Heartbeat(ctx, accountID, categoryID)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	h.usage.Heartbeat(ctx, accountID, counts.Online)

	return openapi.PresenceHeartbeat200JSONResponse{
		PresenceHeartbeatOKJSONResponse: openapi.PresenceHeartbeatOKJSONResponse{
			Online:     counts.Online,
			InCategory: counts.InCategory.Ptr(),
		},
	}, nil
}

func (h *Presence) PresenceMemberList(ctx context.Context, request openapi.PresenceMemberListRequestObject) (openapi.PresenceMemberListResponseObject, error) {
	ids, err := h.tracker.Online(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	members := []openapi.ProfileReference{}
	if len(ids) > 0 {
		profiles, err := h.profileQuery.GetManyWithoutCounts(ctx, ids...)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}

		sort.Slice(profiles, func(i, j int) bool {
			return strings.ToLower(profiles[i].Name) < strings.ToLower(profiles[j].Name)
		})

		members = make([]openapi.ProfileReference, 0, len(profiles))
		for _, p := range profiles {
			if p.Deleted.Ok() {
				continue
			}
			members = append(members, serialiseProfileReference(profile.Ref(p.Ref)))
		}
	}

	return openapi.PresenceMemberList200JSONResponse{
		PresenceMemberListOKJSONResponse: openapi.PresenceMemberListOKJSONResponse{
			Members: members,
		},
	}, nil
}

package nodetree

import (
	"context"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/fmsg"

	"github.com/Southclaws/storyden/app/resources/library"
	"github.com/Southclaws/storyden/app/resources/library/node_querier"
	"github.com/Southclaws/storyden/app/resources/rbac"
	"github.com/Southclaws/storyden/app/resources/visibility"
	"github.com/Southclaws/storyden/app/services/authentication/session"
)

// ResolveParent looks up a node the current session wants to attach a child
// to. Nodes the session cannot see are reported as not found. Visible nodes
// may only be used as a parent if they are owned by the session's account or
// published, unless the session holds the Manage Library permission.
func ResolveParent(ctx context.Context, nq *node_querier.Querier, parent library.QueryKey) (*library.Node, error) {
	accountID, err := session.GetAccountID(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	pnode, err := nq.Get(ctx, parent, node_querier.WithVisibilityRulesApplied(&accountID))
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if err := session.Authorise(ctx, func() error {
		if pnode.Owner.ID != accountID && pnode.Visibility != visibility.VisibilityPublished {
			return fault.Wrap(rbac.ErrPermissions,
				fctx.With(ctx),
				fmsg.WithDesc("not owner", "You are not the owner of the parent page and do not have the Manage Library permission."))
		}
		return nil
	}, rbac.PermissionManageLibrary); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return pnode, nil
}

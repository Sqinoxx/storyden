// Package softdelete hides trashed library pages from every ent query. Raw SQL
// against the nodes table is not covered and must filter on deleted_at itself.
package softdelete

import (
	"context"

	"github.com/Southclaws/storyden/internal/ent"
	"github.com/Southclaws/storyden/internal/ent/node"
)

type includeKey struct{}

func Include(ctx context.Context) context.Context {
	return context.WithValue(ctx, includeKey{}, true)
}

func Register(client *ent.Client) {
	client.Node.Intercept(ent.TraverseFunc(func(ctx context.Context, q ent.Query) error {
		if included, _ := ctx.Value(includeKey{}).(bool); included {
			return nil
		}
		if nq, ok := q.(*ent.NodeQuery); ok {
			nq.Where(node.DeletedAtIsNil())
		}
		return nil
	}))
}

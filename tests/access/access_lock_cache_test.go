package access_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/access/access_repo"
	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	"github.com/Southclaws/storyden/app/resources/post/category"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/tests"
)

func TestCategoryLocksCacheInvalidation(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
		repo *access_repo.Repository,
	) {
		lc.Append(fx.StartHook(func() {
			r := require.New(t)

			adminCtx, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			admin := sh.WithSession(adminCtx)

			createCategory := func(parent *openapi.Identifier) category.CategoryID {
				c := tests.AssertRequest(cl.CategoryCreateWithResponse(root, openapi.CategoryInitialProps{
					Colour: "#fe4efd", Description: "c", Name: "c " + uuid.NewString(), Parent: parent,
				}, admin))(t, http.StatusOK).JSON200
				return category.CategoryID(openapi.ParseID(c.Id))
			}

			isLocked := func(id category.CategoryID) bool {
				locks, err := repo.CategoryLocks(root)
				r.NoError(err)
				_, ok := locks[id]
				return ok
			}

			parent := createCategory(nil)
			r.False(isLocked(parent))

			pass, err := repo.CreatePass(root, "lock-cache "+uuid.NewString(), access_repo.WithCategories([]category.CategoryID{parent}))
			r.NoError(err)
			r.True(isLocked(parent), "creating a pass must invalidate cached locks")

			parentID := openapi.Identifier(parent.String())
			child := createCategory(&parentID)
			r.True(isLocked(child), "a new subcategory must inherit the lock immediately")

			locks, err := repo.CategoryLocks(root)
			r.NoError(err)
			delete(locks, parent)
			r.True(isLocked(parent), "callers must not be able to mutate the cache")

			_, err = repo.UpdatePass(root, pass.ID, access_repo.WithCategories(nil))
			r.NoError(err)
			r.False(isLocked(parent), "updating a pass must invalidate cached locks")
			r.False(isLocked(child))

			_, err = repo.UpdatePass(root, pass.ID, access_repo.WithCategories([]category.CategoryID{parent}))
			r.NoError(err)
			r.True(isLocked(parent))

			r.NoError(repo.DeletePass(root, pass.ID))
			r.False(isLocked(parent), "deleting a pass must invalidate cached locks")
		}))
	}))
}

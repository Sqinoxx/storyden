package visibility_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/Southclaws/opt"
	"github.com/google/uuid"
	"github.com/oapi-codegen/nullable"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/tests"
)

func TestNodeParentAccess(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
	) {
		lc.Append(fx.StartHook(func() {
			ctxAdmin, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			ctxAuthor, _ := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
			ctxRando, _ := e2e.WithAccount(root, aw, seed.Account_004_Loki)
			adminSession := sh.WithSession(ctxAdmin)
			authorSession := sh.WithSession(ctxAuthor)
			randoSession := sh.WithSession(ctxRando)

			draft := openapi.VisibilityDraft
			unlisted := openapi.VisibilityUnlisted
			review := openapi.VisibilityReview
			published := openapi.VisibilityPublished

			slug := func() *string { return opt.New(uuid.NewString()).Ptr() }
			secret := "<p>top secret victim content</p>"

			newPrivate := func(t *testing.T, v openapi.Visibility) *openapi.NodeCreateResponse {
				return tests.AssertRequest(cl.NodeCreateWithResponse(root, openapi.NodeInitialProps{Name: "victim", Slug: slug(), Visibility: &v, Content: &secret}, authorSession))(t, http.StatusOK)
			}

			t.Run("create_with_invisible_parent_not_found", func(t *testing.T) {
				for _, v := range []openapi.Visibility{draft, unlisted, review} {
					victim := newPrivate(t, v)

					tests.AssertRequest(cl.NodeCreateWithResponse(root, openapi.NodeInitialProps{Name: "attacker", Slug: slug(), Parent: &victim.JSON200.Slug}, randoSession))(t, http.StatusNotFound)
				}
			})

			t.Run("update_with_invisible_parent_not_found", func(t *testing.T) {
				victim := newPrivate(t, draft)
				own := tests.AssertRequest(cl.NodeCreateWithResponse(root, openapi.NodeInitialProps{Name: "attacker", Slug: slug()}, randoSession))(t, http.StatusOK)

				tests.AssertRequest(cl.NodeUpdateWithResponse(root, own.JSON200.Slug, openapi.NodeMutableProps{Parent: &victim.JSON200.Slug}, randoSession))(t, http.StatusNotFound)

				get := tests.AssertRequest(cl.NodeGetWithResponse(root, own.JSON200.Slug, &openapi.NodeGetParams{}, randoSession))(t, http.StatusOK)
				assert.Nil(t, get.JSON200.Parent)
			})

			t.Run("move_under_invisible_parent_not_found", func(t *testing.T) {
				victim := newPrivate(t, draft)
				own := tests.AssertRequest(cl.NodeCreateWithResponse(root, openapi.NodeInitialProps{Name: "attacker", Slug: slug(), Visibility: &draft}, randoSession))(t, http.StatusOK)

				tests.AssertRequest(cl.NodeAddNodeWithResponse(root, victim.JSON200.Slug, own.JSON200.Slug, randoSession))(t, http.StatusNotFound)
				tests.AssertRequest(cl.NodeUpdatePositionWithResponse(root, own.JSON200.Slug, openapi.NodeUpdatePositionJSONRequestBody{Parent: nullable.NewNullableWithValue(victim.JSON200.Slug)}, randoSession))(t, http.StatusNotFound)

				get := tests.AssertRequest(cl.NodeGetWithResponse(root, own.JSON200.Slug, &openapi.NodeGetParams{}, randoSession))(t, http.StatusOK)
				assert.Nil(t, get.JSON200.Parent)
			})

			t.Run("move_other_members_node_not_found", func(t *testing.T) {
				victim := newPrivate(t, draft)
				own := tests.AssertRequest(cl.NodeCreateWithResponse(root, openapi.NodeInitialProps{Name: "attacker", Slug: slug(), Visibility: &draft}, randoSession))(t, http.StatusOK)

				tests.AssertRequest(cl.NodeAddNodeWithResponse(root, own.JSON200.Slug, victim.JSON200.Slug, randoSession))(t, http.StatusNotFound)
			})

			t.Run("delete_with_invisible_target_not_found", func(t *testing.T) {
				victim := newPrivate(t, draft)
				own := tests.AssertRequest(cl.NodeCreateWithResponse(root, openapi.NodeInitialProps{Name: "attacker", Slug: slug()}, randoSession))(t, http.StatusOK)

				tests.AssertRequest(cl.NodeDeleteWithResponse(root, own.JSON200.Slug, &openapi.NodeDeleteParams{TargetNode: &victim.JSON200.Slug}, randoSession))(t, http.StatusNotFound)
				tests.AssertRequest(cl.NodeGetWithResponse(root, own.JSON200.Slug, &openapi.NodeGetParams{}, randoSession))(t, http.StatusOK)
			})

			t.Run("owner_can_attach_to_own_parent", func(t *testing.T) {
				parent := newPrivate(t, draft)

				child := tests.AssertRequest(cl.NodeCreateWithResponse(root, openapi.NodeInitialProps{Name: "child", Slug: slug(), Visibility: &draft, Parent: &parent.JSON200.Slug}, authorSession))(t, http.StatusOK)
				require.NotNil(t, child.JSON200.Parent)
				assert.Equal(t, parent.JSON200.Id, child.JSON200.Parent.Id)

				other := tests.AssertRequest(cl.NodeCreateWithResponse(root, openapi.NodeInitialProps{Name: "other", Slug: slug(), Visibility: &draft}, authorSession))(t, http.StatusOK)
				updated := tests.AssertRequest(cl.NodeUpdateWithResponse(root, other.JSON200.Slug, openapi.NodeMutableProps{Parent: &parent.JSON200.Slug}, authorSession))(t, http.StatusOK)
				require.NotNil(t, updated.JSON200.Parent)
				assert.Equal(t, parent.JSON200.Id, updated.JSON200.Parent.Id)

				moved := tests.AssertRequest(cl.NodeCreateWithResponse(root, openapi.NodeInitialProps{Name: "moved", Slug: slug(), Visibility: &draft}, authorSession))(t, http.StatusOK)
				tests.AssertRequest(cl.NodeAddNodeWithResponse(root, parent.JSON200.Slug, moved.JSON200.Slug, authorSession))(t, http.StatusOK)

				get := tests.AssertRequest(cl.NodeGetWithResponse(root, child.JSON200.Slug, &openapi.NodeGetParams{}, authorSession))(t, http.StatusOK)
				require.NotNil(t, get.JSON200.Parent)
				assert.Equal(t, parent.JSON200.Id, get.JSON200.Parent.Id)
			})

			t.Run("member_can_attach_to_published_parent", func(t *testing.T) {
				parent := tests.AssertRequest(cl.NodeCreateWithResponse(root, openapi.NodeInitialProps{Name: "published", Slug: slug(), Visibility: &published}, adminSession))(t, http.StatusOK)

				tests.AssertRequest(cl.NodeCreateWithResponse(root, openapi.NodeInitialProps{Name: "child", Slug: slug(), Visibility: &draft, Parent: &parent.JSON200.Slug}, randoSession))(t, http.StatusOK)

				own := tests.AssertRequest(cl.NodeCreateWithResponse(root, openapi.NodeInitialProps{Name: "moved", Slug: slug(), Visibility: &draft}, randoSession))(t, http.StatusOK)
				tests.AssertRequest(cl.NodeAddNodeWithResponse(root, parent.JSON200.Slug, own.JSON200.Slug, randoSession))(t, http.StatusOK)
			})

			t.Run("manager_can_attach_to_any_parent", func(t *testing.T) {
				parent := newPrivate(t, draft)

				child := tests.AssertRequest(cl.NodeCreateWithResponse(root, openapi.NodeInitialProps{Name: "child", Slug: slug(), Visibility: &draft, Parent: &parent.JSON200.Slug}, adminSession))(t, http.StatusOK)
				require.NotNil(t, child.JSON200.Parent)
				assert.Equal(t, parent.JSON200.Id, child.JSON200.Parent.Id)

				moved := tests.AssertRequest(cl.NodeCreateWithResponse(root, openapi.NodeInitialProps{Name: "moved", Slug: slug(), Visibility: &draft}, adminSession))(t, http.StatusOK)
				tests.AssertRequest(cl.NodeAddNodeWithResponse(root, parent.JSON200.Slug, moved.JSON200.Slug, adminSession))(t, http.StatusOK)
			})

			t.Run("get_omits_parent_invisible_to_viewer", func(t *testing.T) {
				parent := tests.AssertRequest(cl.NodeCreateWithResponse(root, openapi.NodeInitialProps{Name: "published", Slug: slug(), Visibility: &published, Content: &secret}, adminSession))(t, http.StatusOK)
				child := tests.AssertRequest(cl.NodeCreateWithResponse(root, openapi.NodeInitialProps{Name: "child", Slug: slug(), Visibility: &draft, Parent: &parent.JSON200.Slug}, authorSession))(t, http.StatusOK)

				before := tests.AssertRequest(cl.NodeGetWithResponse(root, child.JSON200.Slug, &openapi.NodeGetParams{}, authorSession))(t, http.StatusOK)
				require.NotNil(t, before.JSON200.Parent)
				assert.Equal(t, parent.JSON200.Id, before.JSON200.Parent.Id)

				tests.AssertRequest(cl.NodeUpdateVisibilityWithResponse(root, parent.JSON200.Slug, openapi.NodeUpdateVisibilityJSONRequestBody{Visibility: draft}, adminSession))(t, http.StatusOK)

				after := tests.AssertRequest(cl.NodeGetWithResponse(root, child.JSON200.Slug, &openapi.NodeGetParams{}, authorSession))(t, http.StatusOK)
				assert.Nil(t, after.JSON200.Parent)

				asAdmin := tests.AssertRequest(cl.NodeGetWithResponse(root, child.JSON200.Slug, &openapi.NodeGetParams{}, adminSession))(t, http.StatusOK)
				require.NotNil(t, asAdmin.JSON200.Parent)
				assert.Equal(t, parent.JSON200.Id, asAdmin.JSON200.Parent.Id)
			})

			t.Run("mutation_responses_omit_parent_hidden_after_attach", func(t *testing.T) {
				parent := tests.AssertRequest(cl.NodeCreateWithResponse(root, openapi.NodeInitialProps{Name: "published", Slug: slug(), Visibility: &published, Content: &secret}, adminSession))(t, http.StatusOK)
				child := tests.AssertRequest(cl.NodeCreateWithResponse(root, openapi.NodeInitialProps{Name: "child", Slug: slug(), Visibility: &draft, Parent: &parent.JSON200.Slug}, authorSession))(t, http.StatusOK)
				sibling := tests.AssertRequest(cl.NodeCreateWithResponse(root, openapi.NodeInitialProps{Name: "sibling", Slug: slug(), Visibility: &draft, Parent: &parent.JSON200.Slug}, authorSession))(t, http.StatusOK)
				require.NotNil(t, child.JSON200.Parent)

				tests.AssertRequest(cl.NodeUpdateVisibilityWithResponse(root, parent.JSON200.Slug, openapi.NodeUpdateVisibilityJSONRequestBody{Visibility: draft}, adminSession))(t, http.StatusOK)

				description := "no-op"
				patched := tests.AssertRequest(cl.NodeUpdateWithResponse(root, child.JSON200.Slug, openapi.NodeMutableProps{Description: &description}, authorSession))(t, http.StatusOK)
				assert.Nil(t, patched.JSON200.Parent)

				noop := tests.AssertRequest(cl.NodeUpdatePositionWithResponse(root, child.JSON200.Slug, openapi.NodeUpdatePositionJSONRequestBody{}, authorSession))(t, http.StatusOK)
				assert.Nil(t, noop.JSON200.Parent)

				reordered := tests.AssertRequest(cl.NodeUpdatePositionWithResponse(root, child.JSON200.Slug, openapi.NodeUpdatePositionJSONRequestBody{After: &sibling.JSON200.Id}, authorSession))(t, http.StatusOK)
				assert.Nil(t, reordered.JSON200.Parent)

				revisibled := tests.AssertRequest(cl.NodeUpdateVisibilityWithResponse(root, child.JSON200.Slug, openapi.NodeUpdateVisibilityJSONRequestBody{Visibility: review}, authorSession))(t, http.StatusOK)
				assert.Nil(t, revisibled.JSON200.Parent)

				asAdmin := tests.AssertRequest(cl.NodeUpdateWithResponse(root, child.JSON200.Slug, openapi.NodeMutableProps{Description: &description}, adminSession))(t, http.StatusOK)
				require.NotNil(t, asAdmin.JSON200.Parent)
				assert.Equal(t, parent.JSON200.Id, asAdmin.JSON200.Parent.Id)
			})
		}))
	}))
}

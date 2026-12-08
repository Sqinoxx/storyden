package link_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/Southclaws/dt"
	"github.com/Southclaws/opt"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/ent"
	ent_node "github.com/Southclaws/storyden/internal/ent/node"
	ent_post "github.com/Southclaws/storyden/internal/ent/post"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/tests"
)

func TestLinkGetVisibility(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
		db *ent.Client,
	) {
		lc.Append(fx.StartHook(func() {
			r := require.New(t)

			adminCtx, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			authorCtx, _ := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
			otherCtx, _ := e2e.WithAccount(root, aw, seed.Account_004_Loki)
			admin := sh.WithSession(adminCtx)
			author := sh.WithSession(authorCtx)
			other := sh.WithSession(otherCtx)

			createNode := func(name string, vis ent_node.Visibility) string {
				n := tests.AssertRequest(cl.NodeCreateWithResponse(root, openapi.NodeInitialProps{
					Name: name,
					Slug: opt.New(uuid.NewString()).Ptr(),
				}, author))(t, http.StatusOK).JSON200
				r.NoError(db.Node.UpdateOneID(openapi.ParseID(n.Id)).SetVisibility(vis).Exec(root))
				return n.Id
			}

			published := createNode("published", ent_node.VisibilityPublished)
			draft := createNode("draft", ent_node.VisibilityDraft)
			review := createNode("review", ent_node.VisibilityReview)
			unlisted := createNode("unlisted", ent_node.VisibilityUnlisted)
			deleted := createNode("deleted", ent_node.VisibilityPublished)
			r.NoError(db.Node.UpdateOneID(openapi.ParseID(deleted)).SetDeletedAt(time.Now()).Exec(root))

			category := tests.AssertRequest(cl.CategoryCreateWithResponse(root, openapi.CategoryInitialProps{
				Colour: "#fe4efd", Description: "Links", Name: "Links " + uuid.NewString(),
			}, admin))(t, http.StatusOK).JSON200

			publishedThread := tests.AssertRequest(cl.ThreadCreateWithResponse(root, openapi.ThreadInitialProps{
				Title:      "Published",
				Body:       opt.New("<p>public</p>").Ptr(),
				Category:   &category.Id,
				Visibility: opt.New(openapi.VisibilityPublished).Ptr(),
			}, admin))(t, http.StatusOK).JSON200

			createDraftThread := func(title string) string {
				return tests.AssertRequest(cl.ThreadCreateWithResponse(root, openapi.ThreadInitialProps{
					Title:      title,
					Body:       opt.New("<p>secret</p>").Ptr(),
					Category:   &category.Id,
					Visibility: opt.New(openapi.VisibilityDraft).Ptr(),
				}, author))(t, http.StatusOK).JSON200.Id
			}

			draftThread := createDraftThread("Draft")
			reviewThread := createDraftThread("Review")
			r.NoError(db.Post.UpdateOneID(openapi.ParseID(reviewThread)).SetVisibility(ent_post.VisibilityReview).Exec(root))
			deletedThread := createDraftThread("Deleted")
			r.NoError(db.Post.UpdateOneID(openapi.ParseID(deletedThread)).
				SetVisibility(ent_post.VisibilityPublished).
				SetDeletedAt(time.Now()).
				Exec(root))

			l, err := db.Link.Create().
				SetURL("https://example.com/" + uuid.NewString()).
				SetSlug("visibility-" + uuid.NewString()).
				SetDomain("example.com").
				SetTitle("Visibility").
				SetDescription("").
				AddNodeIDs(dt.Map([]string{published, draft, review, unlisted, deleted}, openapi.ParseID)...).
				AddPostIDs(dt.Map([]string{publishedThread.Id, draftThread, reviewThread, deletedThread}, openapi.ParseID)...).
				Save(root)
			r.NoError(err)

			get := func(session openapi.RequestEditorFn) (nodes []string, posts []string) {
				res := tests.AssertRequest(cl.LinkGetWithResponse(root, l.Slug, session))(t, http.StatusOK).JSON200
				return dt.Map(res.Nodes, func(n openapi.Node) string { return n.Id }),
					dt.Map(res.Posts, func(p openapi.PostReference) string { return string(p.Id) })
			}

			t.Run("other_member", func(t *testing.T) {
				r := require.New(t)

				nodes, posts := get(other)
				r.ElementsMatch([]string{published}, nodes)
				r.ElementsMatch([]string{publishedThread.Id}, posts)
			})

			t.Run("owner", func(t *testing.T) {
				r := require.New(t)

				nodes, posts := get(author)
				r.ElementsMatch([]string{published, draft, review, unlisted}, nodes)
				r.ElementsMatch([]string{publishedThread.Id, draftThread, reviewThread}, posts)
			})

			t.Run("admin", func(t *testing.T) {
				r := require.New(t)

				nodes, posts := get(admin)
				r.ElementsMatch([]string{published, review}, nodes)
				r.ElementsMatch([]string{publishedThread.Id, reviewThread}, posts)
			})
		}))
	}))
}

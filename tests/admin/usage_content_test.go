package admin_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/rs/xid"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	usage_data "github.com/Southclaws/storyden/app/resources/analytics"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/ent"
	"github.com/Southclaws/storyden/internal/ent/node"
	"github.com/Southclaws/storyden/internal/ent/post"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
)

func TestUsageContent(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
		repo *usage_data.Repository,
		db *ent.Client,
	) {
		lc.Append(fx.StartHook(func() {
			r := require.New(t)

			adminCtx, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			admin := sh.WithSession(adminCtx)
			memberCtx, memberAcc := e2e.WithAccount(root, aw, seed.Account_004_Loki)
			member := sh.WithSession(memberCtx)
			author := xid.ID(memberAcc.ID)

			now := time.Now()
			today := usage_data.Day(now)

			hidden, err := db.Category.Create().SetName("Hidden usage").SetSlug("content-hidden").SetHidden(true).Save(root)
			r.NoError(err)
			thread, err := db.Post.Create().SetTitle("Secret usage thread").SetSlug("secret").SetBody("").SetShort("").
				SetUpdatedAt(now).SetLastReplyAt(now).SetVisibility(post.VisibilityPublished).
				SetAccountPosts(author).SetCategoryID(hidden.ID).Save(root)
			r.NoError(err)
			reply, err := db.Post.Create().SetBody("").SetShort("").SetUpdatedAt(now).SetLastReplyAt(now).
				SetVisibility(post.VisibilityPublished).SetAccountPosts(author).SetRootPostID(thread.ID).Save(root)
			r.NoError(err)
			page, err := db.Node.Create().SetName("Usage page").SetSlug("usage-page").
				SetVisibility(node.VisibilityPublished).SetAccountID(author).Save(root)
			r.NoError(err)
			unread, err := db.Node.Create().SetName("Unread usage page").SetSlug("unread-usage-page").
				SetVisibility(node.VisibilityPublished).SetAccountID(author).Save(root)
			r.NoError(err)

			file := func(name, mimeType string, size int) *ent.Asset {
				id := xid.New()
				a, err := db.Asset.Create().SetID(id).SetFilename(id.String() + "-" + name).
					SetMimeType(mimeType).SetSize(size).SetAccountID(author).Save(root)
				r.NoError(err)
				return a
			}
			opened := file("skript-pdf", "application/pdf", 2000)
			ignored := file("alt-pdf", "application/pdf", 500)
			file("bild-png", "image/png", 100)
			r.NoError(db.Post.UpdateOneID(reply.ID).AddAssetIDs(opened.ID).Exec(root))

			set := func(metric, dimension, key string, count, sum int64) {
				r.NoError(repo.SetCounters(root, usage_data.Counters{
					{Day: today, Metric: metric, Dimension: dimension, Key: key}: {Count: count, Sum: sum},
				}))
			}
			set("page_view", "thread", thread.ID.String(), 6, 0)
			set("page_time", "thread", thread.ID.String(), 2, 8000)
			set("page_view", "node", "usage-page", 3, 0)
			set("page_view", "node", page.ID.String(), 1, 0)
			set("file_preview", "asset", opened.ID.String(), 4, 0)
			set("file_download", "asset", opened.ID.String(), 1, 0)
			r.NoError(repo.AddEvents(root, []usage_data.Event{
				{At: now, Kind: usage_data.KindSearch, Label: "physikum", Value: 0},
				{At: now, Kind: usage_data.KindSearch, Label: "physikum", Value: 4},
				{At: now, Kind: usage_data.KindNotFound, Label: "/alt"},
			}))
			r.NoError(repo.AddActivity(root, map[usage_data.ActivityKey]usage_data.Activity{
				{AccountID: author, Day: today}: {FirstSeenAt: now, LastSeenAt: now, ActiveSeconds: 90, PageViews: 7, Visits: 2},
			}))

			live, err := cl.AdminStatisticsLiveWithResponse(root, admin)
			r.NoError(err)
			r.Equal(http.StatusOK, live.StatusCode(), string(live.Body))
			r.Len(live.JSON200.Minutes, 30)
			r.Len(*live.JSON200.Today, 1)
			r.Equal(90, (*live.JSON200.Today)[0].ActiveSeconds)
			kinds := map[string]bool{}
			for _, h := range live.JSON200.Happenings {
				kinds[h.Kind] = true
			}
			r.True(kinds["thread"] && kinds["reply"] && kinds["signup"], "%v", kinds)

			searches, err := cl.AdminStatisticsSearchesWithResponse(root, &openapi.AdminStatisticsSearchesParams{}, admin)
			r.NoError(err)
			r.Equal(http.StatusOK, searches.StatusCode(), string(searches.Body))
			r.Equal(2, searches.JSON200.Terms[0].Count)
			r.Equal(1, searches.JSON200.Unanswered[0].Empty)
			r.InDelta(2, searches.JSON200.Terms[0].Results, 0.001)
			r.Equal("/alt", searches.JSON200.MissingPages[0].Path)

			pages, err := cl.AdminStatisticsPagesWithResponse(root, &openapi.AdminStatisticsPagesParams{Kind: openapi.StatisticsPageKindNode}, admin)
			r.NoError(err)
			r.Equal(http.StatusOK, pages.StatusCode(), string(pages.Body))
			r.Len(pages.JSON200.Pages, 1, "ID and slug are the same page")
			r.Equal(4, pages.JSON200.Pages[0].Views)
			r.Equal("Usage page", *pages.JSON200.Pages[0].Label)

			files, err := cl.AdminStatisticsFilesWithResponse(root, &openapi.AdminStatisticsFilesParams{}, admin)
			r.NoError(err)
			r.Equal(http.StatusOK, files.StatusCode(), string(files.Body))
			r.Equal(4, files.JSON200.Opened[0].Previews)
			r.Equal(opened.Filename, *files.JSON200.Opened[0].Name)
			r.Equal(1, files.JSON200.UnopenedCount, "images don't count")
			r.Equal(ignored.ID.String(), files.JSON200.Unopened[0].Key)
			r.EqualValues(2600, files.JSON200.Storage.Bytes)
			unreadKeys := map[string]bool{}
			for _, p := range files.JSON200.UnreadPages {
				unreadKeys[p.Key] = true
			}
			r.True(unreadKeys[unread.ID.String()])
			r.False(unreadKeys[page.ID.String()])

			subject := func(kind openapi.StatisticsSubjectKind, key string) *openapi.StatisticsSubject {
				resp, err := cl.AdminStatisticsSubjectWithResponse(root, &openapi.AdminStatisticsSubjectParams{Kind: kind, Key: key}, admin)
				r.NoError(err)
				r.Equal(http.StatusOK, resp.StatusCode(), string(resp.Body))
				return resp.JSON200
			}
			metric := func(s *openapi.StatisticsSubject, name string) *openapi.StatisticsReportValue {
				for _, m := range s.Report.Metrics {
					if m.Metric == name {
						return m.Current
					}
				}
				return nil
			}
			list := func(s *openapi.StatisticsSubject, name string) []openapi.StatisticsSubjectListItem {
				for _, l := range s.Lists {
					if l.Name == name {
						return l.Items
					}
				}
				return nil
			}

			onThread := subject(openapi.StatisticsSubjectKindThread, thread.ID.String())
			r.EqualValues(6, metric(onThread, "page_view").Count)
			r.EqualValues(8000, metric(onThread, "page_time").Sum)
			r.EqualValues(1, onThread.Facts["replies"])
			r.EqualValues(1, onThread.Facts["participants"])

			onCategory := subject(openapi.StatisticsSubjectKindCategory, "content-hidden")
			r.EqualValues(1, onCategory.Facts["threads"])
			r.Equal(6, list(onCategory, "threads")[0].Count)

			r.EqualValues(4, metric(subject(openapi.StatisticsSubjectKindNode, page.ID.String()), "page_view").Count)

			onFile := subject(openapi.StatisticsSubjectKindAsset, opened.ID.String())
			r.EqualValues(4, metric(onFile, "file_preview").Count)
			r.Equal(thread.ID.String(), list(onFile, "used_in")[0].Subject.Key)

			onMember := subject(openapi.StatisticsSubjectKindMember, author.String())
			r.EqualValues(90, metric(onMember, "active").Sum)
			r.EqualValues(1, onMember.Facts["threads"])
			r.EqualValues(2, list(onMember, "categories")[0].Count)

			found, err := cl.AdminStatisticsSubjectFindWithResponse(root, &openapi.AdminStatisticsSubjectFindParams{Q: "usage"}, admin)
			r.NoError(err)
			r.Len(found.JSON200.Subjects, 4)

			missing, err := cl.AdminStatisticsSubjectWithResponse(root, &openapi.AdminStatisticsSubjectParams{Kind: openapi.StatisticsSubjectKindThread, Key: xid.New().String()}, admin)
			r.NoError(err)
			r.Equal(http.StatusNotFound, missing.StatusCode())
			forbidden, err := cl.AdminStatisticsLiveWithResponse(root, member)
			r.NoError(err)
			r.Equal(http.StatusForbidden, forbidden.StatusCode())

			_, err = repo.Subject(root, usage_data.SubjectThread, thread.ID.String(), false)
			r.Error(err, "hidden content stays closed to others")
			_, err = repo.Subject(root, usage_data.SubjectFile, opened.ID.String(), false)
			r.Error(err)
			links, err := repo.FindSubjects(root, "usage", 5, false)
			r.NoError(err)
			r.Len(links, 2)
			happenings, err := repo.Happenings(root, now.Add(-time.Hour), 10, false)
			r.NoError(err)
			for _, h := range happenings {
				r.NotEqual("Secret usage thread", h.Name)
			}
		}))
	}))
}

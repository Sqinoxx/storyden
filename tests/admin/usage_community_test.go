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
	"github.com/Southclaws/storyden/app/services/analytics/analytics_watch"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/config"
	"github.com/Southclaws/storyden/internal/ent"
	"github.com/Southclaws/storyden/internal/ent/post"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
)

func TestUsageCommunity(t *testing.T) {
	t.Parallel()

	integration.Test(t, &config.Config{BuildNumber: "812"}, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
		watch *analytics_watch.Service,
		db *ent.Client,
	) {
		lc.Append(fx.StartHook(func() {
			r := require.New(t)

			adminCtx, adminAcc := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			admin := sh.WithSession(adminCtx)
			memberCtx, memberAcc := e2e.WithAccount(root, aw, seed.Account_004_Loki)
			member := sh.WithSession(memberCtx)
			odin, loki := xid.ID(adminAcc.ID), xid.ID(memberAcc.ID)

			now := time.Now()
			category, err := db.Category.Create().SetName("Physikum").SetSlug("physikum-community").Save(root)
			r.NoError(err)
			tag, err := db.Tag.Create().SetName("biochemie-community").Save(root)
			r.NoError(err)
			write := func(title string, author xid.ID, at time.Time, parent *ent.Post) *ent.Post {
				create := db.Post.Create().SetBody("").SetShort("").SetAccountPosts(author).
					SetCreatedAt(at).SetUpdatedAt(at).SetLastReplyAt(at).SetVisibility(post.VisibilityPublished)
				if parent != nil {
					create.SetRootPostID(parent.ID)
				} else {
					create.SetTitle(title).SetSlug(xid.New().String()).SetCategoryID(category.ID).AddTagIDs(tag.ID)
				}
				p, err := create.Save(root)
				r.NoError(err)
				return p
			}
			asked := write("Beantwortet", loki, now.Add(-3*time.Hour), nil)
			write("", odin, now.Add(-1*time.Hour), asked)
			write("Offen", loki, now.Add(-2*time.Hour), nil)

			from := usage_data.Day(now.AddDate(0, 0, -6))
			discussions, err := cl.AdminStatisticsDiscussionsWithResponse(root, &openapi.AdminStatisticsDiscussionsParams{From: &from}, admin)
			r.NoError(err)
			r.Equal(http.StatusOK, discussions.StatusCode(), string(discussions.Body))
			d := discussions.JSON200
			r.Equal(1, d.Answers.Answered)
			r.InDelta(2, *d.Answers.MedianHours, 0.01)
			r.Len(d.Unanswered, d.UnansweredCount)
			titles := []string{}
			for _, row := range d.Unanswered {
				titles = append(titles, row.Title)
			}
			r.Contains(titles, "Offen")
			r.NotContains(titles, "Beantwortet")
			topics := map[string]openapi.StatisticsTopic{}
			for _, row := range append(d.Categories, d.Tags...) {
				if row.Label != nil {
					topics[*row.Label] = row
				}
			}
			for _, name := range []string{"Physikum", "biochemie-community"} {
				r.Equal([]int{2, 1, 2}, []int{topics[name].Threads, topics[name].Replies, topics[name].Authors}, name)
			}

			members, err := cl.AdminStatisticsMembersWithResponse(root, &openapi.AdminStatisticsMembersParams{From: &from}, admin)
			r.NoError(err)
			r.Equal(http.StatusOK, members.StatusCode(), string(members.Body))
			r.GreaterOrEqual(members.JSON200.Path.Wrote, 2)
			r.NotEmpty(members.JSON200.Cohorts)
			r.NotNil(members.JSON200.Missed)

			for range 2 {
				r.NoError(watch.MarkRelease(root, now))
			}
			exams := openapi.StatisticsMarkerInput{Kind: openapi.StatisticsMarkerKindExams, Label: " Physikum ", From: "2026-08-10", To: "2026-08-21"}
			created, err := cl.AdminStatisticsMarkerCreateWithResponse(root, exams, admin)
			r.NoError(err)
			r.Equal(http.StatusOK, created.StatusCode(), string(created.Body))
			r.Equal("Physikum", created.JSON200.Label)
			for _, broken := range []openapi.StatisticsMarkerInput{
				{Kind: openapi.StatisticsMarkerKindRelease, Label: "9", From: "2026-08-10", To: "2026-08-10"},
				{Kind: openapi.StatisticsMarkerKindExams, Label: "x", From: "2026-08-10", To: "2026-08-01"},
				{Kind: openapi.StatisticsMarkerKindExams, Label: "x", From: "gestern", To: "heute"},
			} {
				refused, err := cl.AdminStatisticsMarkerCreateWithResponse(root, broken, admin)
				r.NoError(err)
				r.Equal(http.StatusBadRequest, refused.StatusCode(), string(refused.Body))
			}

			markers, err := cl.AdminStatisticsMarkerListWithResponse(root, admin)
			r.NoError(err)
			releases := 0
			for _, m := range markers.JSON200.Markers {
				if m.Kind == openapi.StatisticsMarkerKindRelease && m.Label == "812" {
					releases++
				}
			}
			r.Equal(1, releases, "one build is one release, however often it starts")

			removed, err := cl.AdminStatisticsMarkerDeleteWithResponse(root, created.JSON200.Id, admin)
			r.NoError(err)
			r.Equal(http.StatusNoContent, removed.StatusCode())

			forbidden, err := cl.AdminStatisticsMembersWithResponse(root, &openapi.AdminStatisticsMembersParams{}, member)
			r.NoError(err)
			r.Equal(http.StatusForbidden, forbidden.StatusCode())
			refused, err := cl.AdminStatisticsMarkerCreateWithResponse(root, exams, member)
			r.NoError(err)
			r.Equal(http.StatusForbidden, refused.StatusCode())
		}))
	}))
}

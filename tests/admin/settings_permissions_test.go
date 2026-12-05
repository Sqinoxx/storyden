package admin_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/rs/xid"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/tests"
)

func TestScopedSettingsPermissions(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
	) {
		lc.Append(fx.StartHook(func() {
			adminCtx, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			admin := sh.WithSession(adminCtx)

			withPermissions := func(t *testing.T, perms ...openapi.Permission) openapi.RequestEditorFn {
				role := tests.AssertRequest(cl.RoleCreateWithResponse(root, openapi.RoleCreateJSONRequestBody{
					Name:        "scoped-" + xid.New().String(),
					Colour:      "blue",
					Permissions: perms,
				}, admin))(t, http.StatusOK).JSON200

				ctx, acc := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
				tests.AssertRequest(cl.AccountAddRoleWithResponse(root, acc.Handle, role.Id, admin))(t, http.StatusOK)
				return sh.WithSession(ctx)
			}

			title := "Changed title"
			enabled := true
			marketPatch := openapi.AdminSettingsUpdateJSONRequestBody{
				Services: &openapi.AdminSettingsServiceProps{
					Market: &openapi.MarketServiceSettings{Enabled: &enabled},
				},
			}
			examPatch := openapi.AdminSettingsUpdateJSONRequestBody{
				Services: &openapi.AdminSettingsServiceProps{
					Exam: &openapi.ExamServiceSettings{Enabled: &enabled},
				},
			}
			motdContent := "<p>Klausurtermine stehen fest</p>"
			motdPatch := openapi.AdminSettingsUpdateJSONRequestBody{
				Motd: &openapi.MessageOfTheDayMutableProps{Content: &motdContent},
			}
			titlePatch := openapi.AdminSettingsUpdateJSONRequestBody{Title: &title}
			mixedPatch := openapi.AdminSettingsUpdateJSONRequestBody{
				Title: &title,
				Services: &openapi.AdminSettingsServiceProps{
					Market: &openapi.MarketServiceSettings{Enabled: &enabled},
				},
			}

			t.Run("member_without_permission", func(t *testing.T) {
				memberCtx, _ := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
				member := sh.WithSession(memberCtx)

				tests.AssertRequest(cl.AdminSettingsGetWithResponse(root, member))(t, http.StatusForbidden)
				tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(root, marketPatch, member))(t, http.StatusForbidden)
			})

			t.Run("market_settings_only", func(t *testing.T) {
				market := withPermissions(t, openapi.MANAGEMARKETSETTINGS)

				tests.AssertRequest(cl.AdminSettingsGetWithResponse(root, market))(t, http.StatusOK)
				tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(root, marketPatch, market))(t, http.StatusOK)
				tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(root, titlePatch, market))(t, http.StatusForbidden)
				tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(root, motdPatch, market))(t, http.StatusForbidden)
				tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(root, examPatch, market))(t, http.StatusForbidden)
				tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(root, mixedPatch, market))(t, http.StatusForbidden)
			})

			t.Run("exam_settings_only", func(t *testing.T) {
				exam := withPermissions(t, openapi.MANAGEEXAMSETTINGS)

				tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(root, examPatch, exam))(t, http.StatusOK)
				tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(root, marketPatch, exam))(t, http.StatusForbidden)
			})

			t.Run("announcements_only", func(t *testing.T) {
				announcer := withPermissions(t, openapi.MANAGEANNOUNCEMENTS)

				tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(root, motdPatch, announcer))(t, http.StatusOK)
				tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(root, openapi.AdminSettingsUpdateJSONRequestBody{
					Motd: &openapi.MessageOfTheDayMutableProps{},
				}, announcer))(t, http.StatusOK)
				tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(root, titlePatch, announcer))(t, http.StatusForbidden)
				tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(root, marketPatch, announcer))(t, http.StatusForbidden)
			})

			t.Run("manage_settings_includes_everything", func(t *testing.T) {
				manager := withPermissions(t, openapi.MANAGESETTINGS)

				tests.AssertRequest(cl.AdminSettingsGetWithResponse(root, manager))(t, http.StatusOK)
				tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(root, mixedPatch, manager))(t, http.StatusOK)
				tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(root, motdPatch, manager))(t, http.StatusOK)
				tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(root, examPatch, manager))(t, http.StatusOK)
			})

			t.Run("manage_settings_does_not_include_admin_views", func(t *testing.T) {
				manager := withPermissions(t, openapi.MANAGESETTINGS)

				tests.AssertRequest(cl.AdminStatisticsWithResponse(root, manager))(t, http.StatusForbidden)
				tests.AssertRequest(cl.AuditEventListWithResponse(root, &openapi.AuditEventListParams{}, manager))(t, http.StatusForbidden)
				tests.AssertRequest(cl.AdminBugReportListWithResponse(root, &openapi.AdminBugReportListParams{}, manager))(t, http.StatusForbidden)
			})

			t.Run("view_statistics_only", func(t *testing.T) {
				viewer := withPermissions(t, openapi.VIEWSTATISTICS)

				tests.AssertRequest(cl.AdminStatisticsWithResponse(root, viewer))(t, http.StatusOK)
				tests.AssertRequest(cl.AdminServerMetricsWithResponse(root, &openapi.AdminServerMetricsParams{}, viewer))(t, http.StatusForbidden)
				tests.AssertRequest(cl.AuditEventListWithResponse(root, &openapi.AuditEventListParams{}, viewer))(t, http.StatusForbidden)
				tests.AssertRequest(cl.AdminBugReportListWithResponse(root, &openapi.AdminBugReportListParams{}, viewer))(t, http.StatusForbidden)
				tests.AssertRequest(cl.AdminSettingsGetWithResponse(root, viewer))(t, http.StatusForbidden)
			})

			t.Run("view_audit_log_only", func(t *testing.T) {
				auditor := withPermissions(t, openapi.VIEWAUDITLOG)

				tests.AssertRequest(cl.AuditEventListWithResponse(root, &openapi.AuditEventListParams{}, auditor))(t, http.StatusOK)
				tests.AssertRequest(cl.AdminStatisticsWithResponse(root, auditor))(t, http.StatusForbidden)
				tests.AssertRequest(cl.AdminBugReportListWithResponse(root, &openapi.AdminBugReportListParams{}, auditor))(t, http.StatusForbidden)
			})

			t.Run("manage_feedback_only", func(t *testing.T) {
				reviewer := withPermissions(t, openapi.MANAGEFEEDBACK)

				memberCtx, _ := e2e.WithAccount(root, aw, seed.Account_004_Loki)
				member := sh.WithSession(memberCtx)
				report := tests.AssertRequest(cl.BugReportCreateWithResponse(root, openapi.BugReportInitialProps{
					Category:    openapi.BugReportCategoryBug,
					Description: "Suche findet nichts",
				}, member))(t, http.StatusOK).JSON200

				tests.AssertRequest(cl.AdminBugReportListWithResponse(root, &openapi.AdminBugReportListParams{}, reviewer))(t, http.StatusOK)
				tests.AssertRequest(cl.AdminBugReportUpdateWithResponse(root, report.Id, openapi.BugReportMutableProps{
					Status: openapi.BugReportStatusResolved,
				}, reviewer))(t, http.StatusOK)
				tests.AssertRequest(cl.AdminBugReportDeleteWithResponse(root, report.Id, reviewer))(t, http.StatusNoContent)
				tests.AssertRequest(cl.AdminStatisticsWithResponse(root, reviewer))(t, http.StatusForbidden)
				tests.AssertRequest(cl.AuditEventListWithResponse(root, &openapi.AuditEventListParams{}, reviewer))(t, http.StatusForbidden)
			})
		}))
	}))
}

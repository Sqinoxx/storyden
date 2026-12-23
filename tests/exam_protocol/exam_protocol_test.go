package exam_protocol_test

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/Southclaws/dt"
	"github.com/Southclaws/opt"
	"github.com/google/uuid"
	"github.com/rs/xid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/access"
	"github.com/Southclaws/storyden/app/resources/access/access_repo"
	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/ent"
	"github.com/Southclaws/storyden/internal/ent/examprotocol"
	"github.com/Southclaws/storyden/internal/ent/examsurveymember"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/tests"
)

var subjects = openapi.ExamSubjectList{
	{Id: "anatomie", Name: "Anatomie"},
	{Id: "physiologie", Name: "Physiologie"},
}

func ptr[T any](v T) *T { return &v }

func fullProtocol(examiner string, revision int) openapi.ExamProtocolSaveProps {
	return openapi.ExamProtocolSaveProps{
		Examiner:     examiner,
		BaseRevision: revision,
		Grade:        ptr(2),
		Answers: openapi.ExamAnswers{
			"question_sharing":    {Values: &[]string{"Nicht weitergegeben"}},
			"examiner_style":      {Values: &[]string{"Hilft schon mal weiter", "unterbricht einen"}},
			"question_difficulty": {Values: &[]string{"Angemessen"}},
			"grading":             {Values: &[]string{"Gerecht"}},
			"atmosphere":          {Values: &[]string{"Angenehm"}, Other: ptr("Er versucht mit Witzen aufzulockern")},
			"examiner_quirks":     {Text: ptr("Fragt gerne klinische Bezüge")},
			"general_advice":      {Text: ptr("Altprotokolle anschauen")},
			"study_tips":          {Text: ptr("Endspurt")},
			"questions":           {Text: ptr("1) Milz\n2) Nervus phrenicus")},
		},
	}
}

func TestExamProtocols(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
		repo *access_repo.Repository,
		db *ent.Client,
	) {
		lc.Append(fx.StartHook(func() {
			r := require.New(t)

			adminCtx, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			managerCtx, manager := e2e.WithAccount(root, aw, seed.Account_007_Freyr)
			memberCtx, member := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
			otherCtx, other := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
			expiredCtx, expired := e2e.WithAccount(root, aw, seed.Account_006_Freyja)
			revokedCtx, revoked := e2e.WithAccount(root, aw, seed.Account_004_Loki)
			outsiderCtx, outsider := e2e.WithAccount(root, aw, seed.Account_009_Hel)
			staffCtx, staff := e2e.WithAccount(root, aw, seed.Account_008_Heimdallr)
			deletedCtx, deleted := e2e.WithAccount(root, aw, seed.Account_003_Baldur)

			admin := sh.WithSession(adminCtx)
			managerSession := sh.WithSession(managerCtx)
			memberSession := sh.WithSession(memberCtx)
			otherSession := sh.WithSession(otherCtx)
			expiredSession := sh.WithSession(expiredCtx)
			revokedSession := sh.WithSession(revokedCtx)
			outsiderSession := sh.WithSession(outsiderCtx)
			staffSession := sh.WithSession(staffCtx)
			deletedSession := sh.WithSession(deletedCtx)

			addRole := func(handle string, perms ...openapi.Permission) {
				role := tests.AssertRequest(cl.RoleCreateWithResponse(root, openapi.RoleCreateJSONRequestBody{
					Name: "role-" + xid.New().String(), Colour: "blue", Permissions: perms,
				}, admin))(t, http.StatusOK).JSON200
				tests.AssertRequest(cl.AccountAddRoleWithResponse(root, handle, role.Id, admin))(t, http.StatusOK)
			}
			addRole(manager.Handle, openapi.MANAGEEXAMPROTOCOLS)
			addRole(staff.Handle, openapi.MANAGEPOSTS)

			z1 := tests.AssertRequest(cl.CategoryCreateWithResponse(root, openapi.CategoryInitialProps{
				Colour: "#fe4efd", Description: "Z1", Name: "Z1 " + uuid.NewString(),
			}, admin))(t, http.StatusOK).JSON200
			protocols := tests.AssertRequest(cl.CategoryCreateWithResponse(root, openapi.CategoryInitialProps{
				Colour: "#fe4efd", Description: "Protokolle", Name: "Protokolle " + uuid.NewString(), Parent: &z1.Id,
			}, admin))(t, http.StatusOK).JSON200
			open := tests.AssertRequest(cl.CategoryCreateWithResponse(root, openapi.CategoryInitialProps{
				Colour: "#fe4efd", Description: "Offen", Name: "Offen " + uuid.NewString(),
			}, admin))(t, http.StatusOK).JSON200

			pass := tests.AssertRequest(cl.AccessPassCreateWithResponse(root, openapi.AccessPassInitialProps{
				Name:        "Z1",
				CategoryIds: &[]openapi.Identifier{z1.Id},
			}, admin))(t, http.StatusOK).JSON200
			passID := access.PassID(openapi.ParseID(pass.Id))

			grant := func(acc *account.Account, status access.GrantStatus, expires opt.Optional[time.Time]) {
				_, err := repo.SetGrant(root, acc.ID, passID, status, access_repo.GrantOptions{ExpiresAt: expires})
				r.NoError(err)
			}
			grant(member, access.GrantStatusActive, opt.NewEmpty[time.Time]())
			grant(other, access.GrantStatusActive, opt.New(time.Now().Add(time.Hour)))
			grant(deleted, access.GrantStatusActive, opt.NewEmpty[time.Time]())
			grant(expired, access.GrantStatusActive, opt.New(time.Now().AddDate(0, -7, 0)))
			grant(revoked, access.GrantStatusRevoked, opt.NewEmpty[time.Time]())

			start := openapi.ExamSurveyInitialProps{
				Title:      "Fragensammlung zum Physikum Herbst 2025",
				Footer:     ptr("FS Zahnmedizin Regensburg 2025"),
				CategoryId: protocols.Id,
				Subjects:   subjects,
			}

			t.Run("start_requires_permission", func(t *testing.T) {
				tests.AssertRequest(cl.ExamSurveyCreateWithResponse(root, start, memberSession))(t, http.StatusForbidden)
				tests.AssertRequest(cl.ExamSurveyCreateWithResponse(root, start, staffSession))(t, http.StatusForbidden)
			})

			t.Run("start_rejects_unrestricted_category", func(t *testing.T) {
				unrestricted := start
				unrestricted.CategoryId = open.Id
				tests.AssertRequest(cl.ExamSurveyCreateWithResponse(root, unrestricted, managerSession))(t, http.StatusBadRequest)
			})

			survey := tests.AssertRequest(cl.ExamSurveyCreateWithResponse(root, start, managerSession))(t, http.StatusOK).JSON200
			sid := survey.Id

			t.Run("start_creates_pinned_thread", func(t *testing.T) {
				r := require.New(t)
				r.NotNil(survey.ThreadSlug)
				r.Equal(openapi.ExamSurveyStatusOpen, survey.Status)
				r.True(survey.Viewer.CanManage)
				r.False(survey.Viewer.Participant)

				th := tests.AssertRequest(cl.ThreadGetWithResponse(root, *survey.ThreadSlug, nil, memberSession))(t, http.StatusOK).JSON200
				r.Equal(start.Title, th.Title)
				r.Equal(1, th.Pinned)
				r.NotNil(th.Category)
				r.Equal(protocols.Id, th.Category.Id)
				r.NotNil(th.Meta)
				r.Equal(sid, (*th.Meta)["exam_survey_id"])
			})

			t.Run("participants_follow_access", func(t *testing.T) {
				r := require.New(t)
				list := tests.AssertRequest(cl.ExamSurveyParticipantListWithResponse(root, sid, managerSession))(t, http.StatusOK).JSON200
				handles := []string{}
				for _, p := range list.Participants {
					handles = append(handles, p.Profile.Handle)
					r.Equal(openapi.ExamParticipantSourceAccess, p.Source)
					r.Equal(2, p.Total)
					r.False(p.Complete)
				}
				r.ElementsMatch([]string{member.Handle, other.Handle, deleted.Handle}, handles)

				tests.AssertRequest(cl.ExamSurveyParticipantListWithResponse(root, sid, memberSession))(t, http.StatusForbidden)
			})

			t.Run("beta_only_for_managers_until_enabled", func(t *testing.T) {
				r := require.New(t)

				info := tests.AssertRequest(cl.GetInfoWithResponse(root))(t, http.StatusOK).JSON200
				r.False(*info.ExamProtocolsEnabled)

				tests.AssertRequest(cl.ExamSurveyGetWithResponse(root, sid, memberSession))(t, http.StatusNotFound)
				tests.AssertRequest(cl.ExamProtocolSaveSelfWithResponse(root, sid, "anatomie", fullProtocol("Koch", 0), memberSession))(t, http.StatusNotFound)
				list := tests.AssertRequest(cl.ExamSurveyListWithResponse(root, memberSession))(t, http.StatusOK).JSON200
				r.Empty(list.Surveys)

				tests.AssertRequest(cl.ExamSurveyGetWithResponse(root, sid, managerSession))(t, http.StatusOK)
				tests.AssertRequest(cl.ExamSurveyGetWithResponse(root, sid, admin))(t, http.StatusOK)
				managed := tests.AssertRequest(cl.ExamSurveyListWithResponse(root, managerSession))(t, http.StatusOK).JSON200
				r.NotEmpty(managed.Surveys)

				tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(root, openapi.AdminSettingsUpdateJSONRequestBody{
					Services: &openapi.AdminSettingsServiceProps{Exam: &openapi.ExamServiceSettings{Enabled: ptr(true)}},
				}, managerSession))(t, http.StatusForbidden)
				tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(root, openapi.AdminSettingsUpdateJSONRequestBody{
					Services: &openapi.AdminSettingsServiceProps{Exam: &openapi.ExamServiceSettings{Enabled: ptr(true)}},
				}, admin))(t, http.StatusOK)

				info = tests.AssertRequest(cl.GetInfoWithResponse(root))(t, http.StatusOK).JSON200
				r.True(*info.ExamProtocolsEnabled)
				list = tests.AssertRequest(cl.ExamSurveyListWithResponse(root, memberSession))(t, http.StatusOK).JSON200
				r.NotEmpty(list.Surveys)
			})

			t.Run("visibility", func(t *testing.T) {
				r := require.New(t)
				got := tests.AssertRequest(cl.ExamSurveyGetWithResponse(root, sid, memberSession))(t, http.StatusOK).JSON200
				r.True(got.Viewer.Participant)
				r.False(got.Viewer.CanManage)
				r.Equal(3, got.Progress.Participants)

				for _, s := range []openapi.RequestEditorFn{outsiderSession, expiredSession, revokedSession, staffSession} {
					tests.AssertRequest(cl.ExamSurveyGetWithResponse(root, sid, s))(t, http.StatusNotFound)
					tests.AssertRequest(cl.ExamProtocolSaveSelfWithResponse(root, sid, "anatomie", fullProtocol("Koch", 0), s))(t, http.StatusNotFound)
					tests.AssertRequest(cl.ExamSurveyExaminerListWithResponse(root, sid, &openapi.ExamSurveyExaminerListParams{SubjectId: "anatomie"}, s))(t, http.StatusNotFound)
				}

				tests.AssertRequest(cl.ExamSurveyGetWithResponse(root, sid))(t, http.StatusUnauthorized)

				mine := tests.AssertRequest(cl.ExamSurveyListWithResponse(root, memberSession))(t, http.StatusOK).JSON200
				r.Len(mine.Surveys, 1)
				none := tests.AssertRequest(cl.ExamSurveyListWithResponse(root, outsiderSession))(t, http.StatusOK).JSON200
				r.Empty(none.Surveys)
			})

			t.Run("first_name", func(t *testing.T) {
				r := require.New(t)

				got := tests.AssertRequest(cl.ExamSurveyGetWithResponse(root, sid, memberSession))(t, http.StatusOK).JSON200
				r.Nil(got.Viewer.FirstName)

				otherExpiry := time.Now().Add(time.Hour)
				_, err := repo.SetGrant(root, other.ID, passID, access.GrantStatusRequested, access_repo.GrantOptions{FirstName: opt.New("Olaf")})
				r.NoError(err)
				grant(other, access.GrantStatusActive, opt.New(otherExpiry))

				fromAccess := tests.AssertRequest(cl.ExamSurveyGetWithResponse(root, sid, otherSession))(t, http.StatusOK).JSON200
				r.NotNil(fromAccess.Viewer.FirstName, "the first name from the access request is reused")
				r.Equal("Olaf", *fromAccess.Viewer.FirstName)

				tests.AssertRequest(cl.ExamSurveyViewerUpdateWithResponse(root, sid, openapi.ExamSurveyViewerMutableProps{FirstName: "   "}, memberSession))(t, http.StatusBadRequest)
				tests.AssertRequest(cl.ExamSurveyViewerUpdateWithResponse(root, sid, openapi.ExamSurveyViewerMutableProps{FirstName: "Anna"}, managerSession))(t, http.StatusForbidden)
				tests.AssertRequest(cl.ExamSurveyViewerUpdateWithResponse(root, sid, openapi.ExamSurveyViewerMutableProps{FirstName: "Hel"}, outsiderSession))(t, http.StatusNotFound)

				set := tests.AssertRequest(cl.ExamSurveyViewerUpdateWithResponse(root, sid, openapi.ExamSurveyViewerMutableProps{FirstName: "  Anna   Lena "}, memberSession))(t, http.StatusOK).JSON200
				r.NotNil(set.Viewer.FirstName)
				r.Equal("Anna Lena", *set.Viewer.FirstName)
				r.True(set.Viewer.Participant)

				list := tests.AssertRequest(cl.ExamSurveyParticipantListWithResponse(root, sid, managerSession))(t, http.StatusOK).JSON200
				for _, p := range list.Participants {
					switch p.Profile.Handle {
					case member.Handle:
						r.NotNil(p.FirstName)
						r.Equal("Anna Lena", *p.FirstName)
					case other.Handle:
						r.NotNil(p.FirstName)
						r.Equal("Olaf", *p.FirstName)
					default:
						r.Nil(p.FirstName)
					}
				}

				detail := tests.AssertRequest(cl.ExamSurveyParticipantGetWithResponse(root, sid, member.Handle, managerSession))(t, http.StatusOK).JSON200
				r.NotNil(detail.FirstName)
				r.Equal("Anna Lena", *detail.FirstName)
			})

			t.Run("save_and_submit", func(t *testing.T) {
				r := require.New(t)

				draft := openapi.ExamProtocolSaveProps{Examiner: "  Koch ", Answers: openapi.ExamAnswers{}, BaseRevision: 0}
				saved := tests.AssertRequest(cl.ExamProtocolSaveSelfWithResponse(root, sid, "anatomie", draft, memberSession))(t, http.StatusOK).JSON200
				r.Equal("Koch", saved.Examiner)
				r.Equal(1, saved.Revision)
				r.Equal(openapi.ExamSubjectStatusDraft, saved.Status)
				r.Contains(saved.Missing, "questions")

				tests.AssertRequest(cl.ExamProtocolSaveSelfWithResponse(root, sid, "anatomie", draft, memberSession))(t, http.StatusConflict)

				bad := fullProtocol("Koch", 1)
				bad.Answers["grading"] = openapi.ExamAnswer{Values: &[]string{"Super"}}
				tests.AssertRequest(cl.ExamProtocolSaveSelfWithResponse(root, sid, "anatomie", bad, memberSession))(t, http.StatusBadRequest)

				tests.AssertRequest(cl.ExamProtocolSaveSelfWithResponse(root, sid, "chemie", fullProtocol("Koch", 0), memberSession))(t, http.StatusBadRequest)

				incomplete := fullProtocol("Koch", 1)
				delete(incomplete.Answers, "study_tips")
				res := tests.AssertRequest(cl.ExamProtocolSubmitSelfWithResponse(root, sid, "anatomie", incomplete, memberSession))(t, http.StatusBadRequest)
				r.Contains(string(res.Body), "Lerntipp")

				submitted := tests.AssertRequest(cl.ExamProtocolSubmitSelfWithResponse(root, sid, "anatomie", fullProtocol("Koch", 1), memberSession))(t, http.StatusOK).JSON200
				r.Equal(openapi.ExamSubjectStatusSubmitted, submitted.Status)
				r.NotNil(submitted.SubmittedAt)
				r.Empty(submitted.Missing)
				r.Equal(2, submitted.Revision)

				edited := fullProtocol("Koch", 2)
				edited.Answers["questions"] = openapi.ExamAnswer{Text: ptr("1) Milz\n2) Pankreas")}
				still := tests.AssertRequest(cl.ExamProtocolSaveSelfWithResponse(root, sid, "anatomie", edited, memberSession))(t, http.StatusOK).JSON200
				r.Equal(openapi.ExamSubjectStatusSubmitted, still.Status)
				r.Equal(submitted.SubmittedAt.Unix(), still.SubmittedAt.Unix())

				cleared := fullProtocol("Koch", 3)
				delete(cleared.Answers, "questions")
				back := tests.AssertRequest(cl.ExamProtocolSaveSelfWithResponse(root, sid, "anatomie", cleared, memberSession))(t, http.StatusOK).JSON200
				r.Equal(openapi.ExamSubjectStatusDraft, back.Status)
				r.Equal([]string{"questions"}, back.Missing)

				final := tests.AssertRequest(cl.ExamProtocolSubmitSelfWithResponse(root, sid, "anatomie", fullProtocol("Koch", 4), memberSession))(t, http.StatusOK).JSON200
				r.Equal(openapi.ExamSubjectStatusSubmitted, final.Status)

				got := tests.AssertRequest(cl.ExamSurveyGetWithResponse(root, sid, memberSession))(t, http.StatusOK).JSON200
				r.Equal(1, got.Viewer.Done)
				r.Equal(2, got.Viewer.Total)
			})

			t.Run("required_fields_are_configurable", func(t *testing.T) {
				r := require.New(t)
				tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(root, openapi.AdminSettingsUpdateJSONRequestBody{
					Services: &openapi.AdminSettingsServiceProps{
						Exam: &openapi.ExamServiceSettings{RequiredFields: &map[string]bool{"study_tips": false}},
					},
				}, admin))(t, http.StatusOK)

				cfg := tests.AssertRequest(cl.ExamProtocolConfigGetWithResponse(root, memberSession))(t, http.StatusOK).JSON200
				for _, f := range cfg.Fields {
					r.Equal(f.Id != "study_tips", f.Required, f.Id)
				}
				r.Len(cfg.Exams, 2)
				r.Equal("physikum", cfg.Exams[0].Id)
				r.Len(cfg.Exams[0].Subjects, 4)
				r.Equal([]string{"mkg", "kfo", "cons", "prothetik"}, dt.Map(cfg.Exams[1].Subjects, func(s openapi.ExamSubject) string { return s.Id }))

				p := fullProtocol("Schweda", 0)
				delete(p.Answers, "study_tips")
				res := tests.AssertRequest(cl.ExamProtocolSubmitSelfWithResponse(root, sid, "physiologie", p, otherSession))(t, http.StatusOK).JSON200
				r.Equal(openapi.ExamSubjectStatusSubmitted, res.Status)

				tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(root, openapi.AdminSettingsUpdateJSONRequestBody{
					Services: &openapi.AdminSettingsServiceProps{
						Exam: &openapi.ExamServiceSettings{RequiredFields: &map[string]bool{"unknown": false}},
					},
				}, admin))(t, http.StatusBadRequest)
			})

			t.Run("exam_types_are_configurable", func(t *testing.T) {
				r := require.New(t)

				update := func(exams openapi.ExamTypeList, session openapi.RequestEditorFn) *openapi.AdminSettingsUpdateResponse {
					res, err := cl.AdminSettingsUpdateWithResponse(root, openapi.AdminSettingsUpdateJSONRequestBody{
						Services: &openapi.AdminSettingsServiceProps{Exam: &openapi.ExamServiceSettings{Exams: &exams}},
					}, session)
					r.NoError(err)
					return res
				}

				z2 := openapi.ExamType{
					Id:            "z2",
					Name:          " Staatsexamen ",
					TitleTemplate: "Fragensammlung Z2 {semester} {jahr}",
					CategoryId:    ptr(z1.Id),
					Subjects:      openapi.ExamSubjectList{{Id: "mkg", Name: "MKG"}, {Id: "kfo", Name: "KFO"}},
				}

				r.Equal(http.StatusForbidden, update(openapi.ExamTypeList{z2}, managerSession).StatusCode())
				r.Equal(http.StatusBadRequest, update(openapi.ExamTypeList{}, admin).StatusCode())
				r.Equal(http.StatusBadRequest, update(openapi.ExamTypeList{z2, z2}, admin).StatusCode())
				r.Equal(http.StatusBadRequest, update(openapi.ExamTypeList{{Id: "x", Name: "X", Subjects: openapi.ExamSubjectList{}}}, admin).StatusCode())
				r.Equal(http.StatusBadRequest, update(openapi.ExamTypeList{{Id: "x", Name: "X", CategoryId: ptr("nope"), Subjects: z2.Subjects}}, admin).StatusCode())

				r.Equal(http.StatusOK, update(openapi.ExamTypeList{z2}, admin).StatusCode())

				cfg := tests.AssertRequest(cl.ExamProtocolConfigGetWithResponse(root, memberSession))(t, http.StatusOK).JSON200
				r.Len(cfg.Exams, 1)
				r.Equal("Staatsexamen", cfg.Exams[0].Name)
				r.Equal(z2.TitleTemplate, cfg.Exams[0].TitleTemplate)
				r.Equal(z1.Id, *cfg.Exams[0].CategoryId)
				r.Len(cfg.Exams[0].Subjects, 2)

				settings := tests.AssertRequest(cl.AdminSettingsGetWithResponse(root, admin))(t, http.StatusOK).JSON200
				r.Len(*settings.Services.Exam.Exams, 1)

				tests.AssertRequest(cl.ExamSurveyGetWithResponse(root, sid, memberSession))(t, http.StatusOK)
			})

			t.Run("own_protocols_only", func(t *testing.T) {
				r := require.New(t)
				mine := tests.AssertRequest(cl.ExamProtocolListSelfWithResponse(root, sid, memberSession))(t, http.StatusOK).JSON200
				r.Len(mine.Protocols, 1)
				r.Equal("anatomie", mine.Protocols[0].SubjectId)
				r.Equal("Koch", mine.Protocols[0].Examiner)

				theirs := tests.AssertRequest(cl.ExamProtocolListSelfWithResponse(root, sid, otherSession))(t, http.StatusOK).JSON200
				r.Len(theirs.Protocols, 1)
				r.Equal("physiologie", theirs.Protocols[0].SubjectId)
			})

			t.Run("examiner_suggestions", func(t *testing.T) {
				r := require.New(t)
				names := tests.AssertRequest(cl.ExamSurveyExaminerListWithResponse(root, sid, &openapi.ExamSurveyExaminerListParams{SubjectId: "anatomie"}, otherSession))(t, http.StatusOK).JSON200
				r.Equal([]string{"Koch"}, names.Examiners)

				filtered := tests.AssertRequest(cl.ExamSurveyExaminerListWithResponse(root, sid, &openapi.ExamSurveyExaminerListParams{SubjectId: "physiologie", Q: ptr("schw")}, memberSession))(t, http.StatusOK).JSON200
				r.Equal([]string{"Schweda"}, filtered.Examiners)
			})

			t.Run("manual_include_and_exclude", func(t *testing.T) {
				r := require.New(t)

				tests.AssertRequest(cl.ExamSurveyParticipantAddWithResponse(root, sid, openapi.ExamParticipantAddProps{Handle: outsider.Handle}, memberSession))(t, http.StatusForbidden)

				added := tests.AssertRequest(cl.ExamSurveyParticipantAddWithResponse(root, sid, openapi.ExamParticipantAddProps{Handle: outsider.Handle}, managerSession))(t, http.StatusOK).JSON200
				r.Equal(openapi.ExamParticipantSourceIncluded, added.Source)

				tests.AssertRequest(cl.ExamSurveyGetWithResponse(root, sid, outsiderSession))(t, http.StatusOK)
				tests.AssertRequest(cl.ExamProtocolSaveSelfWithResponse(root, sid, "anatomie", fullProtocol("Härteis", 0), outsiderSession))(t, http.StatusOK)

				tests.AssertRequest(cl.ExamSurveyParticipantRemoveWithResponse(root, sid, other.Handle, managerSession))(t, http.StatusOK)
				tests.AssertRequest(cl.ExamSurveyGetWithResponse(root, sid, otherSession))(t, http.StatusNotFound)

				list := tests.AssertRequest(cl.ExamSurveyParticipantListWithResponse(root, sid, managerSession))(t, http.StatusOK).JSON200
				r.Len(list.Excluded, 1)
				r.Equal(other.Handle, list.Excluded[0].Handle)
				r.False(slices.ContainsFunc(list.Participants, func(p openapi.ExamParticipant) bool { return p.Profile.Handle == other.Handle }))

				tests.AssertRequest(cl.ExamSurveyParticipantAddWithResponse(root, sid, openapi.ExamParticipantAddProps{Handle: other.Handle}, managerSession))(t, http.StatusOK)
				tests.AssertRequest(cl.ExamSurveyGetWithResponse(root, sid, otherSession))(t, http.StatusOK)
			})

			t.Run("participant_detail_and_exempt", func(t *testing.T) {
				r := require.New(t)

				detail := tests.AssertRequest(cl.ExamSurveyParticipantGetWithResponse(root, sid, member.Handle, managerSession))(t, http.StatusOK).JSON200
				r.Len(detail.Protocols, 1)
				r.Equal("Koch", detail.Protocols[0].Examiner)
				r.Equal(1, detail.Done)
				r.False(detail.Complete)

				tests.AssertRequest(cl.ExamSurveyParticipantUpdateWithResponse(root, sid, member.Handle, openapi.ExamParticipantMutableProps{ExemptSubjects: &[]string{"chemie"}}, managerSession))(t, http.StatusBadRequest)

				updated := tests.AssertRequest(cl.ExamSurveyParticipantUpdateWithResponse(root, sid, member.Handle, openapi.ExamParticipantMutableProps{ExemptSubjects: &[]string{"physiologie"}}, managerSession))(t, http.StatusOK).JSON200
				r.Equal(2, updated.Done)
				r.True(updated.Complete)
				r.Equal(openapi.ExamSubjectStatusExempt, updated.Statuses[1].Status)

				tests.AssertRequest(cl.ExamSurveyParticipantGetWithResponse(root, sid, expired.Handle, managerSession))(t, http.StatusNotFound)
			})

			t.Run("deposit", func(t *testing.T) {
				r := require.New(t)
				paid := tests.AssertRequest(cl.ExamSurveyParticipantUpdateWithResponse(root, sid, member.Handle, openapi.ExamParticipantMutableProps{DepositRefunded: ptr(true)}, managerSession))(t, http.StatusOK).JSON200
				r.NotNil(paid.DepositRefundedAt)
				r.NotNil(paid.DepositRefundedBy)
				r.Equal(manager.Handle, paid.DepositRefundedBy.Handle)

				list := tests.AssertRequest(cl.ExamSurveyParticipantListWithResponse(root, sid, managerSession))(t, http.StatusOK).JSON200
				i := slices.IndexFunc(list.Participants, func(p openapi.ExamParticipant) bool { return p.Profile.Handle == member.Handle })
				r.GreaterOrEqual(i, 0)
				r.NotNil(list.Participants[i].DepositRefundedAt)

				undone := tests.AssertRequest(cl.ExamSurveyParticipantUpdateWithResponse(root, sid, member.Handle, openapi.ExamParticipantMutableProps{DepositRefunded: ptr(false)}, managerSession))(t, http.StatusOK).JSON200
				r.Nil(undone.DepositRefundedAt)
				r.Nil(undone.DepositRefundedBy)

				tests.AssertRequest(cl.ExamSurveyParticipantUpdateWithResponse(root, sid, member.Handle, openapi.ExamParticipantMutableProps{DepositRefunded: ptr(true)}, managerSession))(t, http.StatusOK)
			})

			t.Run("reminder", func(t *testing.T) {
				r := require.New(t)
				res := tests.AssertRequest(cl.ExamSurveyRemindWithResponse(root, sid, managerSession))(t, http.StatusOK).JSON200
				r.Equal(3, res.Sent, "member is complete, other, deleted and outsider are not")

				reminded := func(s openapi.RequestEditorFn) bool {
					n, err := cl.NotificationListWithResponse(root, &openapi.NotificationListParams{}, s)
					if err != nil || n.JSON200 == nil {
						return false
					}
					for _, it := range n.JSON200.Notifications {
						if it.Event == openapi.NotificationEventExamProtocolReminder {
							return true
						}
					}
					return false
				}

				r.Eventually(func() bool { return reminded(otherSession) && reminded(outsiderSession) }, 5*time.Second, 100*time.Millisecond)
				r.False(reminded(memberSession))

				tests.AssertRequest(cl.ExamSurveyRemindWithResponse(root, sid, managerSession))(t, http.StatusConflict)
			})

			t.Run("account_deletion_keeps_protocols", func(t *testing.T) {
				r := require.New(t)
				tests.AssertRequest(cl.ExamProtocolSubmitSelfWithResponse(root, sid, "physiologie", fullProtocol("Ärztin Bauer", 0), deletedSession))(t, http.StatusOK)
				r.NoError(db.Account.DeleteOneID(xid.ID(deleted.ID)).Exec(root))

				n, err := db.ExamProtocol.Query().Count(root)
				r.NoError(err)
				r.Equal(4, n)
			})

			t.Run("export", func(t *testing.T) {
				r := require.New(t)

				tests.AssertRequest(cl.ExamSurveyExportWithResponse(root, sid, memberSession))(t, http.StatusForbidden)

				res := tests.AssertRequest(cl.ExamSurveyExportWithResponse(root, sid, managerSession))(t, http.StatusOK)
				e := res.JSON200
				r.Equal(start.Title, e.Title)
				r.Equal("FS Zahnmedizin Regensburg 2025", e.Footer)
				r.Nil(e.LogoUrl)

				order := []string{}
				for _, p := range e.Protocols {
					order = append(order, p.SubjectId+"/"+p.Fields[0].Value)
				}
				r.Equal([]string{"anatomie/Koch", "physiologie/Ärztin Bauer", "physiologie/Schweda"}, order, "outsider's draft is excluded, examiners sort in German order")

				first := e.Protocols[0]
				r.Equal("Anatomie", first.SubjectName)
				values := map[string]string{}
				for _, f := range first.Fields {
					values[f.Id] = f.Value
				}
				r.Equal("Angenehm, Er versucht mit Witzen aufzulockern", values["atmosphere"])
				r.Equal("unterbricht einen, Hilft schon mal weiter", values["examiner_style"])
				r.Equal("2", values["grade"])

				schweda := e.Protocols[2]
				r.False(slices.ContainsFunc(schweda.Fields, func(f openapi.ExamExportField) bool { return f.Id == "study_tips" }))

				body := string(res.Body)
				for _, acc := range []*account.Account{member, other, deleted, outsider} {
					assert.NotContains(t, body, acc.Handle)
					assert.NotContains(t, body, acc.ID.String())
				}

				var raw map[string]any
				r.NoError(json.Unmarshal(res.Body, &raw))
			})

			t.Run("subjects_in_use_cannot_be_removed", func(t *testing.T) {
				r := require.New(t)
				tests.AssertRequest(cl.ExamSurveyUpdateWithResponse(root, sid, openapi.ExamSurveyMutableProps{
					Subjects: &openapi.ExamSubjectList{{Id: "anatomie", Name: "Anatomie"}},
				}, managerSession))(t, http.StatusBadRequest)

				renamed := tests.AssertRequest(cl.ExamSurveyUpdateWithResponse(root, sid, openapi.ExamSurveyMutableProps{
					Subjects: &openapi.ExamSubjectList{{Id: "physiologie", Name: "Physio"}, {Id: "anatomie", Name: "Anatomie"}, {Id: "biochemie", Name: "Biochemie"}},
				}, managerSession))(t, http.StatusOK).JSON200
				r.Equal("physiologie", renamed.Subjects[0].Id)
				r.Len(renamed.Subjects, 3)

				tests.AssertRequest(cl.ExamSurveyUpdateWithResponse(root, sid, openapi.ExamSurveyMutableProps{Title: ptr("x")}, memberSession))(t, http.StatusForbidden)
			})

			t.Run("close_freezes_participants", func(t *testing.T) {
				r := require.New(t)

				closed := tests.AssertRequest(cl.ExamSurveyUpdateWithResponse(root, sid, openapi.ExamSurveyMutableProps{
					Status: ptr(openapi.ExamSurveyStatusClosed),
				}, managerSession))(t, http.StatusOK).JSON200
				r.Equal(openapi.ExamSurveyStatusClosed, closed.Status)

				tests.AssertRequest(cl.ExamProtocolSaveSelfWithResponse(root, sid, "biochemie", fullProtocol("Griesenbeck", 0), memberSession))(t, http.StatusConflict)

				grant(member, access.GrantStatusRevoked, opt.NewEmpty[time.Time]())
				tests.AssertRequest(cl.ExamSurveyGetWithResponse(root, sid, memberSession))(t, http.StatusOK)

				list := tests.AssertRequest(cl.ExamSurveyParticipantListWithResponse(root, sid, managerSession))(t, http.StatusOK).JSON200
				i := slices.IndexFunc(list.Participants, func(p openapi.ExamParticipant) bool { return p.Profile.Handle == member.Handle })
				r.GreaterOrEqual(i, 0)
				r.Equal(openapi.ExamParticipantSourceFrozen, list.Participants[i].Source)
				r.Nil(list.Participants[i].FirstName)

				tests.AssertRequest(cl.ExamSurveyViewerUpdateWithResponse(root, sid, openapi.ExamSurveyViewerMutableProps{FirstName: "Anna"}, memberSession))(t, http.StatusConflict)

				tests.AssertRequest(cl.ExamSurveyParticipantUpdateWithResponse(root, sid, member.Handle, openapi.ExamParticipantMutableProps{DepositRefunded: ptr(false)}, managerSession))(t, http.StatusOK)
				tests.AssertRequest(cl.ExamSurveyRemindWithResponse(root, sid, managerSession))(t, http.StatusConflict)

				reopened := tests.AssertRequest(cl.ExamSurveyUpdateWithResponse(root, sid, openapi.ExamSurveyMutableProps{
					Status: ptr(openapi.ExamSurveyStatusOpen),
				}, managerSession))(t, http.StatusOK).JSON200
				r.Equal(openapi.ExamSurveyStatusOpen, reopened.Status)

				tests.AssertRequest(cl.ExamSurveyGetWithResponse(root, sid, memberSession))(t, http.StatusNotFound)
				tests.AssertRequest(cl.ExamProtocolSaveSelfWithResponse(root, sid, "biochemie", fullProtocol("Griesenbeck", 0), memberSession))(t, http.StatusNotFound)
				tests.AssertRequest(cl.ExamSurveyGetWithResponse(root, sid, expiredSession))(t, http.StatusNotFound)

				grant(expired, access.GrantStatusActive, opt.New(time.Now().AddDate(0, -5, 0)))
				grace := tests.AssertRequest(cl.ExamSurveyGetWithResponse(root, sid, expiredSession))(t, http.StatusOK).JSON200
				r.True(grace.Viewer.Participant)
				tests.AssertRequest(cl.ExamProtocolSaveSelfWithResponse(root, sid, "anatomie", fullProtocol("Koch", 0), expiredSession))(t, http.StatusOK)

				grant(expired, access.GrantStatusActive, opt.New(time.Now().AddDate(0, -7, 0)))
				tests.AssertRequest(cl.ExamSurveyGetWithResponse(root, sid, expiredSession))(t, http.StatusNotFound)
			})

			t.Run("delete_is_admin_only_and_complete", func(t *testing.T) {
				r := require.New(t)
				surveyID := openapi.ParseID(sid)

				protocolCount := func() int {
					n, err := db.ExamProtocol.Query().Where(examprotocol.SurveyID(surveyID)).Count(root)
					r.NoError(err)
					return n
				}
				memberCount := func() int {
					n, err := db.ExamSurveyMember.Query().Where(examsurveymember.SurveyID(surveyID)).Count(root)
					r.NoError(err)
					return n
				}
				r.Positive(protocolCount())
				r.Positive(memberCount())

				tests.AssertRequest(cl.ExamSurveyDeleteWithResponse(root, sid, memberSession))(t, http.StatusForbidden)
				tests.AssertRequest(cl.ExamSurveyDeleteWithResponse(root, sid, managerSession))(t, http.StatusForbidden)
				tests.AssertRequest(cl.ExamSurveyGetWithResponse(root, sid, managerSession))(t, http.StatusOK)

				tests.AssertRequest(cl.ExamSurveyDeleteWithResponse(root, sid, admin))(t, http.StatusOK)

				tests.AssertRequest(cl.ExamSurveyGetWithResponse(root, sid, admin))(t, http.StatusNotFound)
				tests.AssertRequest(cl.ThreadGetWithResponse(root, *survey.ThreadSlug, nil, admin))(t, http.StatusNotFound)
				r.Zero(protocolCount())
				r.Zero(memberCount())

				list := tests.AssertRequest(cl.ExamSurveyListWithResponse(root, admin))(t, http.StatusOK).JSON200
				r.False(slices.ContainsFunc(list.Surveys, func(s openapi.ExamSurvey) bool { return s.Id == sid }))

				tests.AssertRequest(cl.ExamSurveyDeleteWithResponse(root, sid, admin))(t, http.StatusNotFound)
			})
		}))
	}))
}

package bindings

import (
	"context"

	"github.com/Southclaws/dt"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/opt"

	"github.com/Southclaws/storyden/app/resources/exam_protocol"
	"github.com/Southclaws/storyden/app/resources/settings"
	"github.com/Southclaws/storyden/app/services/exam_survey"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
)

type ExamProtocols struct {
	manager  *exam_survey.Manager
	settings *settings.SettingsRepository
}

func NewExamProtocols(manager *exam_survey.Manager, settings *settings.SettingsRepository) ExamProtocols {
	return ExamProtocols{manager: manager, settings: settings}
}

func examSurveyID(id openapi.Identifier) exam_protocol.SurveyID {
	return exam_protocol.SurveyID(openapi.ParseID(id))
}

func examLogoURL(set *settings.Settings) *string {
	return opt.Map(set.ExamLogoAsset(), func(name string) string { return "/api/assets/" + name }).Ptr()
}

func (h *ExamProtocols) ExamProtocolConfigGet(ctx context.Context, request openapi.ExamProtocolConfigGetRequestObject) (openapi.ExamProtocolConfigGetResponseObject, error) {
	set, err := h.settings.Get(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	fields := dt.Map(exam_protocol.Fields, func(f exam_protocol.Field) openapi.ExamField {
		out := openapi.ExamField{
			Id:       f.ID,
			Label:    f.Label,
			Kind:     openapi.ExamFieldKind(f.Kind),
			Options:  append([]string{}, f.Options...),
			Required: set.ExamFieldRequired(f.ID),
		}
		if f.Hint != "" {
			out.Hint = &f.Hint
		}
		if f.MaxLen > 0 {
			out.MaxLength = &f.MaxLen
		}
		return out
	})

	return openapi.ExamProtocolConfigGet200JSONResponse{
		ExamProtocolConfigOKJSONResponse: openapi.ExamProtocolConfigOKJSONResponse{
			Fields:  fields,
			Exams:   serialiseExamTypes(set.Exams()),
			LogoUrl: examLogoURL(set),
		},
	}, nil
}

func (h *ExamProtocols) ExamSurveyList(ctx context.Context, request openapi.ExamSurveyListRequestObject) (openapi.ExamSurveyListResponseObject, error) {
	list, err := h.manager.List(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.ExamSurveyList200JSONResponse{
		ExamSurveyListOKJSONResponse: openapi.ExamSurveyListOKJSONResponse{
			Surveys: dt.Map(list, serialiseExamSurvey),
		},
	}, nil
}

func (h *ExamProtocols) ExamSurveyCreate(ctx context.Context, request openapi.ExamSurveyCreateRequestObject) (openapi.ExamSurveyCreateResponseObject, error) {
	b := request.Body

	s, err := h.manager.Start(ctx, exam_survey.StartParams{
		Title:      b.Title,
		Footer:     opt.NewPtr(b.Footer).OrZero(),
		CategoryID: openapi.ParseID(b.CategoryId),
		Subjects:   deserialiseSurveySubjects(b.Subjects),
	})
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.ExamSurveyCreate200JSONResponse{
		ExamSurveyGetOKJSONResponse: openapi.ExamSurveyGetOKJSONResponse(serialiseExamSurvey(s)),
	}, nil
}

func (h *ExamProtocols) ExamSurveyGet(ctx context.Context, request openapi.ExamSurveyGetRequestObject) (openapi.ExamSurveyGetResponseObject, error) {
	s, err := h.manager.Get(ctx, examSurveyID(request.ExamSurveyId))
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.ExamSurveyGet200JSONResponse{
		ExamSurveyGetOKJSONResponse: openapi.ExamSurveyGetOKJSONResponse(serialiseExamSurvey(s)),
	}, nil
}

func (h *ExamProtocols) ExamSurveyUpdate(ctx context.Context, request openapi.ExamSurveyUpdateRequestObject) (openapi.ExamSurveyUpdateResponseObject, error) {
	b := request.Body

	params := exam_survey.UpdateParams{
		Title:  opt.NewPtr(b.Title),
		Footer: opt.NewPtr(b.Footer),
		Closed: opt.Map(opt.NewPtr(b.Status), func(s openapi.ExamSurveyStatus) bool { return s == openapi.ExamSurveyStatusClosed }),
	}
	if b.Subjects != nil {
		params.Subjects = opt.New(deserialiseSurveySubjects(*b.Subjects))
	}

	s, err := h.manager.Update(ctx, examSurveyID(request.ExamSurveyId), params)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.ExamSurveyUpdate200JSONResponse{
		ExamSurveyGetOKJSONResponse: openapi.ExamSurveyGetOKJSONResponse(serialiseExamSurvey(s)),
	}, nil
}

func (h *ExamProtocols) ExamSurveyDelete(ctx context.Context, request openapi.ExamSurveyDeleteRequestObject) (openapi.ExamSurveyDeleteResponseObject, error) {
	if err := h.manager.Delete(ctx, examSurveyID(request.ExamSurveyId)); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.ExamSurveyDelete200Response{}, nil
}

func (h *ExamProtocols) ExamSurveyViewerUpdate(ctx context.Context, request openapi.ExamSurveyViewerUpdateRequestObject) (openapi.ExamSurveyViewerUpdateResponseObject, error) {
	s, err := h.manager.SetFirstName(ctx, examSurveyID(request.ExamSurveyId), request.Body.FirstName)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.ExamSurveyViewerUpdate200JSONResponse{
		ExamSurveyGetOKJSONResponse: openapi.ExamSurveyGetOKJSONResponse(serialiseExamSurvey(s)),
	}, nil
}

func (h *ExamProtocols) ExamProtocolListSelf(ctx context.Context, request openapi.ExamProtocolListSelfRequestObject) (openapi.ExamProtocolListSelfResponseObject, error) {
	list, err := h.manager.ListOwn(ctx, examSurveyID(request.ExamSurveyId))
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.ExamProtocolListSelf200JSONResponse{
		ExamProtocolListOKJSONResponse: openapi.ExamProtocolListOKJSONResponse{
			Protocols: dt.Map(list, serialiseExamProtocol),
		},
	}, nil
}

func (h *ExamProtocols) ExamProtocolSaveSelf(ctx context.Context, request openapi.ExamProtocolSaveSelfRequestObject) (openapi.ExamProtocolSaveSelfResponseObject, error) {
	p, err := h.manager.Save(ctx, examSurveyID(request.ExamSurveyId), request.ExamSubjectId, deserialiseExamContent(*request.Body), request.Body.BaseRevision, false)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.ExamProtocolSaveSelf200JSONResponse{
		ExamProtocolGetOKJSONResponse: openapi.ExamProtocolGetOKJSONResponse(serialiseExamProtocol(p)),
	}, nil
}

func (h *ExamProtocols) ExamProtocolSubmitSelf(ctx context.Context, request openapi.ExamProtocolSubmitSelfRequestObject) (openapi.ExamProtocolSubmitSelfResponseObject, error) {
	p, err := h.manager.Save(ctx, examSurveyID(request.ExamSurveyId), request.ExamSubjectId, deserialiseExamContent(*request.Body), request.Body.BaseRevision, true)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.ExamProtocolSubmitSelf200JSONResponse{
		ExamProtocolGetOKJSONResponse: openapi.ExamProtocolGetOKJSONResponse(serialiseExamProtocol(p)),
	}, nil
}

func (h *ExamProtocols) ExamSurveyExaminerList(ctx context.Context, request openapi.ExamSurveyExaminerListRequestObject) (openapi.ExamSurveyExaminerListResponseObject, error) {
	names, err := h.manager.ExaminerSuggestions(ctx, examSurveyID(request.ExamSurveyId), request.Params.SubjectId, opt.NewPtr(request.Params.Q).OrZero())
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.ExamSurveyExaminerList200JSONResponse{
		ExamExaminerListOKJSONResponse: openapi.ExamExaminerListOKJSONResponse{Examiners: names},
	}, nil
}

func (h *ExamProtocols) ExamSurveyParticipantList(ctx context.Context, request openapi.ExamSurveyParticipantListRequestObject) (openapi.ExamSurveyParticipantListResponseObject, error) {
	list, err := h.manager.Participants(ctx, examSurveyID(request.ExamSurveyId))
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.ExamSurveyParticipantList200JSONResponse{
		ExamParticipantListOKJSONResponse: openapi.ExamParticipantListOKJSONResponse{
			Participants: dt.Map(list.Participants, serialiseExamParticipant),
			Excluded:     dt.Map(list.Excluded, serialiseProfileReference),
		},
	}, nil
}

func (h *ExamProtocols) ExamSurveyParticipantAdd(ctx context.Context, request openapi.ExamSurveyParticipantAddRequestObject) (openapi.ExamSurveyParticipantAddResponseObject, error) {
	p, err := h.manager.Include(ctx, examSurveyID(request.ExamSurveyId), request.Body.Handle)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.ExamSurveyParticipantAdd200JSONResponse{
		ExamParticipantGetOKJSONResponse: openapi.ExamParticipantGetOKJSONResponse(serialiseExamParticipantDetail(p)),
	}, nil
}

func (h *ExamProtocols) ExamSurveyParticipantGet(ctx context.Context, request openapi.ExamSurveyParticipantGetRequestObject) (openapi.ExamSurveyParticipantGetResponseObject, error) {
	p, err := h.manager.Participant(ctx, examSurveyID(request.ExamSurveyId), request.AccountHandle)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.ExamSurveyParticipantGet200JSONResponse{
		ExamParticipantGetOKJSONResponse: openapi.ExamParticipantGetOKJSONResponse(serialiseExamParticipantDetail(p)),
	}, nil
}

func (h *ExamProtocols) ExamSurveyParticipantUpdate(ctx context.Context, request openapi.ExamSurveyParticipantUpdateRequestObject) (openapi.ExamSurveyParticipantUpdateResponseObject, error) {
	p, err := h.manager.UpdateMember(ctx, examSurveyID(request.ExamSurveyId), request.AccountHandle, exam_survey.MemberParams{
		ExemptSubjects:  opt.NewPtr(request.Body.ExemptSubjects),
		DepositRefunded: opt.NewPtr(request.Body.DepositRefunded),
	})
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.ExamSurveyParticipantUpdate200JSONResponse{
		ExamParticipantGetOKJSONResponse: openapi.ExamParticipantGetOKJSONResponse(serialiseExamParticipantDetail(p)),
	}, nil
}

func (h *ExamProtocols) ExamSurveyParticipantRemove(ctx context.Context, request openapi.ExamSurveyParticipantRemoveRequestObject) (openapi.ExamSurveyParticipantRemoveResponseObject, error) {
	if err := h.manager.Exclude(ctx, examSurveyID(request.ExamSurveyId), request.AccountHandle); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.ExamSurveyParticipantRemove200Response{}, nil
}

func (h *ExamProtocols) ExamSurveyRemind(ctx context.Context, request openapi.ExamSurveyRemindRequestObject) (openapi.ExamSurveyRemindResponseObject, error) {
	sent, err := h.manager.Remind(ctx, examSurveyID(request.ExamSurveyId))
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.ExamSurveyRemind200JSONResponse{
		ExamReminderOKJSONResponse: openapi.ExamReminderOKJSONResponse{Sent: sent},
	}, nil
}

func (h *ExamProtocols) ExamSurveyExport(ctx context.Context, request openapi.ExamSurveyExportRequestObject) (openapi.ExamSurveyExportResponseObject, error) {
	e, err := h.manager.Export(ctx, examSurveyID(request.ExamSurveyId))
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.ExamSurveyExport200JSONResponse{
		ExamExportOKJSONResponse: openapi.ExamExportOKJSONResponse{
			Title:       e.Title,
			Footer:      e.Footer,
			LogoUrl:     opt.Map(e.LogoAsset, func(name string) string { return "/api/assets/" + name }).Ptr(),
			GeneratedAt: e.GeneratedAt,
			Protocols: dt.Map(e.Protocols, func(p exam_survey.ExportProtocol) openapi.ExamExportProtocol {
				return openapi.ExamExportProtocol{
					SubjectId:   p.SubjectID,
					SubjectName: p.SubjectName,
					Fields: dt.Map(p.Fields, func(f exam_survey.ExportField) openapi.ExamExportField {
						out := openapi.ExamExportField{Id: f.ID, Label: f.Label, Value: f.Value}
						if f.Hint != "" {
							out.Hint = &f.Hint
						}
						return out
					}),
				}
			}),
		},
	}, nil
}

func deserialiseSurveySubjects(in openapi.ExamSubjectList) []exam_protocol.Subject {
	return dt.Map(in, func(s openapi.ExamSubject) exam_protocol.Subject {
		return exam_protocol.Subject{ID: s.Id, Name: s.Name}
	})
}

func serialiseSurveySubjects(in []exam_protocol.Subject) openapi.ExamSubjectList {
	return dt.Map(in, func(s exam_protocol.Subject) openapi.ExamSubject {
		return openapi.ExamSubject{Id: s.ID, Name: s.Name}
	})
}

func serialiseSubjectStatuses(subjects []exam_protocol.Subject, c exam_protocol.Completion) openapi.ExamSubjectStatusList {
	return dt.Map(subjects, func(s exam_protocol.Subject) openapi.ExamSubjectStatusEntry {
		status, ok := c.Statuses[s.ID]
		if !ok {
			status = exam_protocol.SubjectStatusOpen
		}
		return openapi.ExamSubjectStatusEntry{SubjectId: s.ID, Status: openapi.ExamSubjectStatus(status.String())}
	})
}

func serialiseExamSurvey(s *exam_survey.SurveyView) openapi.ExamSurvey {
	status := openapi.ExamSurveyStatusOpen
	if s.IsClosed() {
		status = openapi.ExamSurveyStatusClosed
	}

	out := openapi.ExamSurvey{
		Id:             s.ID.String(),
		CreatedAt:      s.CreatedAt,
		Title:          s.Title,
		Footer:         s.Footer,
		Subjects:       serialiseSurveySubjects(s.Subjects),
		CategoryId:     s.CategoryID.String(),
		ThreadSlug:     s.ThreadSlug.Ptr(),
		Status:         status,
		ClosedAt:       s.ClosedAt.Ptr(),
		LastRemindedAt: s.LastRemindedAt.Ptr(),
		Progress: openapi.ExamSurveyProgress{
			Complete:     s.Progress.Complete,
			Participants: s.Progress.Participants,
		},
		Viewer: openapi.ExamSurveyViewer{
			Participant: s.Viewer.Participant,
			CanManage:   s.Viewer.CanManage,
			Statuses:    serialiseSubjectStatuses(s.Subjects, s.Viewer.Completion),
			Done:        s.Viewer.Completion.Done,
			Total:       s.Viewer.Completion.Total,
			FirstName:   s.Viewer.FirstName.Ptr(),
		},
	}
	if s.CategoryName != "" {
		out.CategoryName = &s.CategoryName
	}
	return out
}

func deserialiseExamContent(in openapi.ExamProtocolSaveProps) exam_protocol.Content {
	answers := map[string]exam_protocol.Answer{}
	for k, a := range in.Answers {
		answers[k] = exam_protocol.Answer{
			Values: opt.NewPtr(a.Values).OrZero(),
			Other:  opt.NewPtr(a.Other).OrZero(),
			Text:   opt.NewPtr(a.Text).OrZero(),
		}
	}

	return exam_protocol.Content{
		Examiner: in.Examiner,
		Answers:  answers,
		Grade:    opt.NewPtr(in.Grade),
	}
}

func serialiseExamProtocol(p *exam_survey.ProtocolView) openapi.ExamProtocol {
	answers := openapi.ExamAnswers{}
	for k, a := range p.Content.Answers {
		out := openapi.ExamAnswer{}
		if len(a.Values) > 0 {
			v := append([]string{}, a.Values...)
			out.Values = &v
		}
		if a.Other != "" {
			o := a.Other
			out.Other = &o
		}
		if a.Text != "" {
			t := a.Text
			out.Text = &t
		}
		answers[k] = out
	}

	return openapi.ExamProtocol{
		SubjectId:   p.SubjectID,
		Examiner:    p.Content.Examiner,
		Answers:     answers,
		Grade:       p.Content.Grade.Ptr(),
		Status:      openapi.ExamSubjectStatus(p.Status().String()),
		SubmittedAt: p.SubmittedAt.Ptr(),
		Revision:    p.Revision,
		UpdatedAt:   p.UpdatedAt,
		Missing:     p.Missing,
	}
}

func serialiseExamParticipant(p *exam_survey.Participant) openapi.ExamParticipant {
	return openapi.ExamParticipant{
		Profile:           serialiseProfileReference(p.Profile),
		Source:            openapi.ExamParticipantSource(p.Source.String()),
		Statuses:          serialiseSubjectStatuses(p.Subjects, p.Completion),
		Done:              p.Completion.Done,
		Total:             p.Completion.Total,
		Complete:          p.Completion.Complete(),
		ExemptSubjects:    p.ExemptSubjects,
		DepositRefundedAt: p.DepositRefundedAt.Ptr(),
		DepositRefundedBy: opt.Map(p.DepositRefundedBy, serialiseProfileReference).Ptr(),
		FirstName:         p.FirstName.Ptr(),
	}
}

func serialiseExamParticipantDetail(p *exam_survey.Participant) openapi.ExamParticipantDetail {
	base := serialiseExamParticipant(p)
	return openapi.ExamParticipantDetail{
		Profile:           base.Profile,
		Source:            base.Source,
		Statuses:          base.Statuses,
		Done:              base.Done,
		Total:             base.Total,
		Complete:          base.Complete,
		ExemptSubjects:    base.ExemptSubjects,
		DepositRefundedAt: base.DepositRefundedAt,
		DepositRefundedBy: base.DepositRefundedBy,
		FirstName:         base.FirstName,
		Protocols:         dt.Map(p.Protocols, serialiseExamProtocol),
	}
}

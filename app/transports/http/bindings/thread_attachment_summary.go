package bindings

import (
	"context"
	"net/http"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"

	"github.com/Southclaws/storyden/app/resources/asset"
	"github.com/Southclaws/storyden/app/resources/settings"
	"github.com/Southclaws/storyden/app/services/pdf_summary"
	"github.com/Southclaws/storyden/app/services/summary_stream"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
)

func (i *Threads) requirePDFSummary(ctx context.Context) error {
	enabled, err := i.aiEnabled(ctx, (*settings.Settings).AIPDFSummaryEnabled)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	if !enabled {
		return fault.Wrap(errAIFeatureDisabled, fctx.With(ctx))
	}
	return nil
}

func (i *Threads) ThreadAttachmentSummaryGet(ctx context.Context, request openapi.ThreadAttachmentSummaryGetRequestObject) (openapi.ThreadAttachmentSummaryGetResponseObject, error) {
	if err := i.requirePDFSummary(ctx); err != nil {
		return nil, err
	}

	postID, err := i.thread_mark_svc.Lookup(ctx, string(request.ThreadMark))
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	res, err := i.pdfSummary.Get(ctx, postID, asset.AssetID(openapi.ParseID(request.AssetId)))
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := openapi.AttachmentSummary{
		Status:  openapi.AttachmentSummaryStatus(res.Status),
		Preview: res.Preview,
	}
	if res.Status == pdf_summary.StatusReady {
		out.Summary = &res.Summary
		q := openapi.AttachmentSummaryQuality(res.Quality)
		out.Quality = &q
	}

	return openapi.ThreadAttachmentSummaryGet200JSONResponse{
		ThreadAttachmentSummaryGetOKJSONResponse: openapi.ThreadAttachmentSummaryGetOKJSONResponse(out),
	}, nil
}

func (i *Threads) ThreadSummaryStream(ctx context.Context, request openapi.ThreadSummaryStreamRequestObject) (openapi.ThreadSummaryStreamResponseObject, error) {
	enabled, err := i.aiEnabled(ctx, (*settings.Settings).AIThreadSummaryEnabled)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	if !enabled {
		return nil, fault.Wrap(errAIFeatureDisabled, fctx.With(ctx))
	}

	postID, err := i.thread_mark_svc.Lookup(ctx, string(request.ThreadMark))
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	events, includesAttachments, err := i.summariser.Stream(ctx, postID)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return summaryStream{
		ctx:    ctx,
		events: events,
		done:   map[string]any{"includes_attachments": includesAttachments},
	}, nil
}

type summaryStream struct {
	ctx    context.Context
	events summary_stream.Stream
	done   map[string]any
}

func (s summaryStream) VisitThreadSummaryStreamResponse(w http.ResponseWriter) error {
	return s.write(w)
}

func (s summaryStream) write(w http.ResponseWriter) error {
	out := newEventWriter(s.ctx, w)

	for ev := range s.events {
		switch {
		case ev.Done && ev.Err != nil:
			out.send("error", map[string]string{"message": "summary failed"})
			return nil
		case ev.Done:
			payload := map[string]any{"summary": ev.HTML}
			for k, v := range s.done {
				payload[k] = v
			}
			out.send("done", payload)
			return nil
		default:
			if !out.send("", map[string]string{"t": ev.Text}) {
				return nil
			}
		}
	}
	return nil
}

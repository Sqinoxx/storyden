package asset_writer

import (
	"context"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/rs/xid"

	ent_asset "github.com/Southclaws/storyden/internal/ent/asset"
)

func (w *Writer) SetSummary(ctx context.Context, id xid.ID, html, hash, version string) error {
	err := w.db.Asset.UpdateOneID(id).
		SetAiSummary(html).
		SetAiSummaryHash(hash).
		SetAiSummaryVersion(version).
		SetAiSummaryQuality(ent_asset.AiSummaryQualityFull).
		SetAiSummaryStatus(ent_asset.AiSummaryStatusDone).
		Exec(ctx)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	return nil
}

func (w *Writer) SetSummaryStatus(ctx context.Context, id xid.ID, status ent_asset.AiSummaryStatus) error {
	if err := w.db.Asset.UpdateOneID(id).SetAiSummaryStatus(status).Exec(ctx); err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	return nil
}

func (w *Writer) SetPageCount(ctx context.Context, id xid.ID, pages int) error {
	if err := w.db.Asset.UpdateOneID(id).SetPageCount(pages).Exec(ctx); err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	return nil
}

// QueueOutdatedPDFSummaries queues every PDF whose summary was never made or
// was made by an older version of the summariser, including failed ones.
func (w *Writer) QueueOutdatedPDFSummaries(ctx context.Context, version string) (int, error) {
	n, err := w.db.Asset.Update().
		Where(
			ent_asset.AiSummaryStatusIn(ent_asset.AiSummaryStatusNone, ent_asset.AiSummaryStatusDone, ent_asset.AiSummaryStatusFailed),
			ent_asset.Or(ent_asset.AiSummaryVersionIsNil(), ent_asset.AiSummaryVersionNEQ(version)),
			ent_asset.MimeTypeEQ("application/pdf"),
			ent_asset.OcrStatusEQ(ent_asset.OcrStatusCompleted),
		).
		SetAiSummaryStatus(ent_asset.AiSummaryStatusQueued).
		Save(ctx)
	if err != nil {
		return 0, fault.Wrap(err, fctx.With(ctx))
	}
	return n, nil
}

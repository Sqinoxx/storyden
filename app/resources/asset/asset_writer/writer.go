package asset_writer

import (
	"context"
	"time"
	"unicode/utf8"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/ftag"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/asset"
	"github.com/Southclaws/storyden/internal/ent"
	ent_asset "github.com/Southclaws/storyden/internal/ent/asset"
	ent_category "github.com/Southclaws/storyden/internal/ent/category"
	ent_collection "github.com/Southclaws/storyden/internal/ent/collection"
	ent_link "github.com/Southclaws/storyden/internal/ent/link"
	ent_node "github.com/Southclaws/storyden/internal/ent/node"
	"github.com/Southclaws/storyden/internal/infrastructure/db/softdelete"
	"github.com/Southclaws/storyden/internal/mime"
)

type Writer struct {
	db *ent.Client
}

func New(db *ent.Client) *Writer {
	return &Writer{db}
}

func (w *Writer) Add(ctx context.Context,
	accountID xid.ID,
	filename asset.Filename,
	size int,
	mt mime.Type,
	contentHash string,
) (*asset.Asset, error) {
	r, err := w.db.Asset.
		Create().
		SetID(filename.GetID()).
		SetFilename(filename.String()).
		SetSize(size).
		SetMimeType(mt.String()).
		SetContentHash(contentHash).
		SetAccountID(xid.ID(accountID)).
		Save(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.Internal))
	}

	return asset.Map(r), nil
}

func (w *Writer) AddVersion(ctx context.Context,
	accountID xid.ID,
	filename asset.Filename,
	size int,
	mt mime.Type,
	contentHash string,
	parent asset.AssetID,
) (*asset.Asset, error) {
	r, err := w.db.Asset.
		Create().
		SetID(filename.GetID()).
		SetParentAssetID(parent).
		SetFilename(filename.String()).
		SetSize(size).
		SetMimeType(mt.String()).
		SetContentHash(contentHash).
		SetAccountID(xid.ID(accountID)).
		Save(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	// The row we just wrote is already complete; only the parent edge is
	// missing. Loading that directly avoids re-reading the new row via an
	// eager-loading query that would round-trip twice more.
	p, err := w.db.Asset.Get(ctx, parent)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	r.Edges.Parent = p

	return asset.Map(r), nil
}

func (w *Writer) SetContentHash(ctx context.Context, id xid.ID, hash string) error {
	if err := w.db.Asset.UpdateOneID(id).SetContentHash(hash).Exec(ctx); err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	return nil
}

func (w *Writer) Remove(ctx context.Context, accountID xid.ID, id asset.Filename) error {
	q := w.db.Asset.
		Delete().Where(
		ent_asset.Filename(id.String()),
	)

	if _, err := q.Exec(ctx); err != nil {
		return fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.Internal))
	}

	return nil
}

func (w *Writer) DeleteUnreferenced(ctx context.Context, ids ...asset.AssetID) ([]*asset.Asset, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	rows, err := w.db.Asset.Query().
		Where(
			ent_asset.IDIn(ids...),
			ent_asset.Not(ent_asset.HasPosts()),
			ent_asset.Not(ent_asset.HasNodes()),
			ent_asset.Not(ent_asset.HasLinks()),
			ent_asset.Not(ent_asset.HasListings()),
			ent_asset.Not(ent_asset.HasAssets()),
			ent_asset.Not(ent_asset.HasEvent()),
			ent_asset.Not(ent_asset.HasBugReports()),
		).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	deleted := make([]*asset.Asset, 0, len(rows))
	for _, row := range rows {
		used, err := w.usedElsewhere(ctx, row.ID)
		if err != nil {
			return deleted, fault.Wrap(err, fctx.With(ctx))
		}
		if used {
			continue
		}

		if err := w.db.Asset.DeleteOneID(row.ID).Exec(ctx); err != nil {
			return deleted, fault.Wrap(err, fctx.With(ctx))
		}
		deleted = append(deleted, asset.Map(row))
	}

	return deleted, nil
}

func (w *Writer) usedElsewhere(ctx context.Context, id xid.ID) (bool, error) {
	checks := []func() (bool, error){
		func() (bool, error) {
			return w.db.Node.Query().Where(ent_node.PrimaryAssetID(id)).Exist(softdelete.Include(ctx))
		},
		func() (bool, error) {
			return w.db.Link.Query().Where(ent_link.Or(ent_link.PrimaryAssetID(id), ent_link.FaviconAssetID(id))).Exist(ctx)
		},
		func() (bool, error) {
			return w.db.Category.Query().Where(ent_category.CoverImageAssetID(id)).Exist(ctx)
		},
		func() (bool, error) {
			return w.db.Collection.Query().Where(ent_collection.CoverAssetID(id)).Exist(ctx)
		},
	}

	for _, check := range checks {
		used, err := check()
		if err != nil {
			return false, err
		}
		if used {
			return true, nil
		}
	}

	return false, nil
}

func (w *Writer) UpdateOCRCompleted(ctx context.Context, id xid.ID, text string) (*asset.Asset, error) {
	r, err := w.db.Asset.
		UpdateOneID(id).
		SetOcrStatus(ent_asset.OcrStatusCompleted).
		SetOcrText(text).
		SetOcrProcessedAt(time.Now()).
		ClearOcrError().
		Save(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return asset.Map(r), nil
}

func (w *Writer) UpdateOCRFailed(ctx context.Context, id xid.ID, ocrErr string) (*asset.Asset, error) {
	r, err := w.db.Asset.
		UpdateOneID(id).
		SetOcrStatus(ent_asset.OcrStatusFailed).
		SetOcrError(ocrErr).
		SetOcrProcessedAt(time.Now()).
		Save(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return asset.Map(r), nil
}

func (w *Writer) UpdateOCRStatus(ctx context.Context, id xid.ID, status ent_asset.OcrStatus) (*asset.Asset, error) {
	r, err := w.db.Asset.
		UpdateOneID(id).
		SetOcrStatus(status).
		Save(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return asset.Map(r), nil
}

// UpdateOCRProcessing marks an asset as currently being processed. Setting
// ocr_processed_at here (not only on completion) is what allows
// asset_querier.GetPendingOCR to reclaim assets stuck in this state after a
// crash mid-run.
func (w *Writer) UpdateOCRProcessing(ctx context.Context, id xid.ID) (*asset.Asset, error) {
	r, err := w.db.Asset.
		UpdateOneID(id).
		SetOcrStatus(ent_asset.OcrStatusProcessing).
		SetOcrProcessedAt(time.Now()).
		ClearOcrError().
		Save(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return asset.Map(r), nil
}

// InterruptedOCRReason marks an asset whose previous extraction never
// finished, so a second interruption can be told apart from the first.
const InterruptedOCRReason = "previous text extraction was interrupted"

// UpdateOCRResumed marks an asset as processing again after an attempt that
// died mid-extraction, typically because the extraction took the process
// down with it.
func (w *Writer) UpdateOCRResumed(ctx context.Context, id xid.ID) (*asset.Asset, error) {
	r, err := w.db.Asset.
		UpdateOneID(id).
		SetOcrStatus(ent_asset.OcrStatusProcessing).
		SetOcrProcessedAt(time.Now()).
		SetOcrError(InterruptedOCRReason).
		Save(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return asset.Map(r), nil
}

// UpdateOCRSkipped marks an asset as permanently skipped for a known reason
// (unsupported type, oversized, engine unavailable) as distinct from a
// transient failure. Skipped assets are not retried automatically.
func (w *Writer) UpdateOCRSkipped(ctx context.Context, id xid.ID, reason string) (*asset.Asset, error) {
	r, err := w.db.Asset.
		UpdateOneID(id).
		SetOcrStatus(ent_asset.OcrStatusSkipped).
		SetOcrError(reason).
		SetOcrProcessedAt(time.Now()).
		Save(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return asset.Map(r), nil
}

// ResetOCRSkippedUnsupported returns assets that were skipped only because
// their type was not supported at the time to pending, for the types that
// isSupported now accepts. Returns the IDs that were reset.
func (w *Writer) ResetOCRSkippedUnsupported(ctx context.Context, isSupported func(mime string) bool) ([]xid.ID, error) {
	candidates, err := w.db.Asset.Query().
		Where(
			ent_asset.OcrStatusEQ(ent_asset.OcrStatusSkipped),
			ent_asset.OcrErrorHasPrefix(UnsupportedMIMEReasonPrefix),
		).
		Select(ent_asset.FieldID, ent_asset.FieldMimeType).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	var ids []xid.ID
	for _, a := range candidates {
		if isSupported(a.MimeType) {
			ids = append(ids, a.ID)
		}
	}

	if len(ids) == 0 {
		return nil, nil
	}

	_, err = w.db.Asset.Update().
		Where(ent_asset.IDIn(ids...)).
		SetOcrStatus(ent_asset.OcrStatusPending).
		ClearOcrError().
		ClearOcrProcessedAt().
		Save(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return ids, nil
}

// RequeuePDFsWithoutPageBreaks returns completed PDFs whose extracted text
// predates page breaks to pending, keeping the old text searchable until the
// new extraction replaces it. Text cut off at maxTextLen before its first
// page break is left alone, as extracting it again would not add one.
func (w *Writer) RequeuePDFsWithoutPageBreaks(ctx context.Context, pageBreak string, maxTextLen int) ([]xid.ID, error) {
	candidates, err := w.db.Asset.Query().
		Where(
			ent_asset.MimeTypeEQ("application/pdf"),
			ent_asset.OcrStatusEQ(ent_asset.OcrStatusCompleted),
			ent_asset.OcrTextNotNil(),
			ent_asset.OcrTextNEQ(""),
			ent_asset.Not(ent_asset.OcrTextContains(pageBreak)),
		).
		Select(ent_asset.FieldID, ent_asset.FieldOcrText).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	var ids []xid.ID
	for _, a := range candidates {
		if maxTextLen > 0 && len(*a.OcrText) >= maxTextLen-utf8.UTFMax {
			continue
		}
		ids = append(ids, a.ID)
	}

	if len(ids) == 0 {
		return nil, nil
	}

	_, err = w.db.Asset.Update().
		Where(ent_asset.IDIn(ids...)).
		SetOcrStatus(ent_asset.OcrStatusPending).
		ClearOcrProcessedAt().
		Save(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return ids, nil
}

// UnsupportedMIMEReasonPrefix starts the skip reason recorded for a type the
// extractor could not handle.
const UnsupportedMIMEReasonPrefix = "unsupported mime type"

// ResetOCRForReindex resets a bounded batch of previously-processed
// (completed/failed/skipped) assets back to pending, clearing prior results,
// so they are picked up by the backfill/processor again. Returns the IDs
// that were reset.
func (w *Writer) ResetOCRForReindex(ctx context.Context, limit int) ([]xid.ID, error) {
	ids, err := w.db.Asset.Query().
		Where(ent_asset.OcrStatusIn(
			ent_asset.OcrStatusCompleted,
			ent_asset.OcrStatusFailed,
			ent_asset.OcrStatusSkipped,
		)).
		Order(ent.Asc(ent_asset.FieldID)).
		Limit(limit).
		IDs(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if len(ids) == 0 {
		return nil, nil
	}

	_, err = w.db.Asset.Update().
		Where(ent_asset.IDIn(ids...)).
		SetOcrStatus(ent_asset.OcrStatusPending).
		ClearOcrError().
		ClearOcrText().
		ClearOcrProcessedAt().
		Save(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return ids, nil
}

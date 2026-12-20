package ocr

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/rs/xid"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/asset"
	"github.com/Southclaws/storyden/app/resources/asset/asset_querier"
	"github.com/Southclaws/storyden/app/resources/asset/asset_writer"
	"github.com/Southclaws/storyden/app/resources/message"
	"github.com/Southclaws/storyden/app/resources/settings"
	"github.com/Southclaws/storyden/internal/config"
	ent_asset "github.com/Southclaws/storyden/internal/ent/asset"
	"github.com/Southclaws/storyden/internal/infrastructure/object"
	infra_ocr "github.com/Southclaws/storyden/internal/infrastructure/ocr"
	"github.com/Southclaws/storyden/internal/infrastructure/pubsub"
)

// Build wires up the OCR processor. The fx.Invoke forces the processor to
// be instantiated (and its background subscription/backfill started) on
// boot regardless of what else happens to depend on it — without this, the
// processor previously only existed by accident of bindings.Admin injecting
// it.
func Build() fx.Option {
	return fx.Options(
		fx.Provide(NewProcessor),
		fx.Invoke(func(*Processor) {}),
	)
}

type Processor struct {
	logger       *slog.Logger
	cfg          config.Config
	ocrClient    infra_ocr.Client
	assetQuerier *asset_querier.Querier
	assetWriter  *asset_writer.Writer
	settings     *settings.SettingsRepository
	objects      object.Storer
	bus          *pubsub.Bus
	// sem bounds concurrent extraction work (tesseract/rasterisation are
	// CPU-bound external processes) to one at a time across both the live
	// bus handler and the backfill loop.
	sem chan struct{}

	mu            sync.Mutex
	current       xid.ID
	cancelCurrent context.CancelCauseFunc
}

func NewProcessor(
	ctx context.Context,
	lc fx.Lifecycle,
	cfg config.Config,
	logger *slog.Logger,
	assetQuerier *asset_querier.Querier,
	assetWriter *asset_writer.Writer,
	settingsRepo *settings.SettingsRepository,
	objects object.Storer,
	bus *pubsub.Bus,
) *Processor {
	ocrClient := infra_ocr.New(cfg, logger)

	proc := &Processor{
		logger:       logger,
		cfg:          cfg,
		ocrClient:    ocrClient,
		assetQuerier: assetQuerier,
		assetWriter:  assetWriter,
		settings:     settingsRepo,
		objects:      objects,
		bus:          bus,
		sem:          make(chan struct{}, 1),
	}

	backfillCtx, cancelBackfill := context.WithCancel(ctx)

	lc.Append(fx.StartHook(func(hctx context.Context) error {
		if bus == nil {
			return nil
		}

		_, err := pubsub.SubscribeCommand(ctx, bus, "ocr.process_asset", func(ctx context.Context, cmd *message.CommandProcessAssetOCR) error {
			return proc.ProcessAsset(ctx, cmd.ID)
		})
		if err != nil {
			logger.Error("failed to subscribe to ocr.process_asset command", slog.String("error", err.Error()))
			return err
		}

		if cfg.OCREnabled && cfg.OCRBackfillEnabled {
			go proc.runBackfill(backfillCtx)
		}

		return nil
	}))

	lc.Append(fx.StopHook(func() error {
		cancelBackfill()
		return nil
	}))

	return proc
}

// runBackfill processes assets left in a pending/stuck state (typically from
// before this instance started, or from a crash) in bounded batches until
// none remain, then periodically re-checks in case new assets slip through.
func (p *Processor) runBackfill(ctx context.Context) {
	p.retryNewlySupported(ctx)
	p.requeueWithoutPageBreaks(ctx)
	p.processPendingBatches(ctx)

	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			p.processPendingBatches(ctx)
		}
	}
}

// retryNewlySupported picks up files uploaded before their type could be
// read, such as Word documents from before text extraction covered them.
func (p *Processor) retryNewlySupported(ctx context.Context) {
	ids, err := p.assetWriter.ResetOCRSkippedUnsupported(ctx, IsSupportedMIME)
	if err != nil {
		p.logger.Error("failed to requeue assets of newly supported types", slog.String("error", err.Error()))
		return
	}
	if len(ids) > 0 {
		p.logger.Info("requeued assets of newly supported types for text extraction", slog.Int("count", len(ids)))
	}
}

// requeueWithoutPageBreaks extracts PDFs again whose text was stored before
// page breaks were kept, so search can tell on which page a match is.
func (p *Processor) requeueWithoutPageBreaks(ctx context.Context) {
	ids, err := p.assetWriter.RequeuePDFsWithoutPageBreaks(ctx, infra_ocr.PageBreak, p.cfg.OCRMaxTextLength)
	if err != nil {
		p.logger.Error("failed to requeue pdfs without page breaks", slog.String("error", err.Error()))
		return
	}
	if len(ids) > 0 {
		p.logger.Info("requeued pdfs without page breaks for text extraction", slog.Int("count", len(ids)))
	}
}

func (p *Processor) processPendingBatches(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}

		n, err := p.processPendingBatch(ctx)
		if err != nil {
			p.logger.Error("OCR backfill batch failed", slog.String("error", err.Error()))
			return
		}
		if n == 0 {
			return
		}
	}
}

func (p *Processor) processPendingBatch(ctx context.Context) (int, error) {
	pending, err := p.assetQuerier.GetPendingOCR(ctx, p.cfg.OCRBackfillBatchSize, p.stuckTimeout(ctx))
	if err != nil {
		return 0, fault.Wrap(err, fctx.With(ctx))
	}

	for _, id := range pending {
		if ctx.Err() != nil {
			return 0, nil
		}
		if err := p.ProcessAsset(ctx, xid.ID(id)); err != nil {
			p.logger.Warn("OCR backfill failed to process asset", slog.String("id", id.String()), slog.String("error", err.Error()))
		}
	}

	return len(pending), nil
}

// ProcessAllPending processes up to limit pending/stuck assets, returning
// how many were processed. Used by the admin reindex endpoint.
func (p *Processor) ProcessAllPending(ctx context.Context, limit int) (int, error) {
	pending, err := p.assetQuerier.GetPendingOCR(ctx, limit, p.stuckTimeout(ctx))
	if err != nil {
		p.logger.Error("failed to query pending OCR assets for batch processing", slog.String("error", err.Error()))
		return 0, err
	}

	processed := 0
	for _, id := range pending {
		if err := p.ProcessAsset(ctx, xid.ID(id)); err == nil {
			processed++
		}
	}

	return processed, nil
}

func (p *Processor) ProcessAsset(ctx context.Context, id xid.ID) error {
	if !p.cfg.OCREnabled {
		p.logger.Debug("OCR processing skipped because OCR is disabled", slog.String("id", id.String()))
		return nil
	}

	select {
	case p.sem <- struct{}{}:
		defer func() { <-p.sem }()
	case <-ctx.Done():
		return ctx.Err()
	}

	a, err := p.assetQuerier.GetByID(ctx, id)
	if err != nil {
		p.logger.Error("failed to get asset for OCR processing", slog.String("id", id.String()), slog.String("error", err.Error()))
		return fault.Wrap(err, fctx.With(ctx))
	}

	if a.OCRStatus == string(ent_asset.OcrStatusSkipped) {
		return nil
	}

	resumed := a.OCRStatus == string(ent_asset.OcrStatusProcessing)
	if resumed && a.OCRError.OrZero() == asset_writer.InterruptedOCRReason {
		p.logger.Warn("text extraction was interrupted twice, skipping asset so it cannot crash the server again", slog.String("id", id.String()))
		_, err := p.assetWriter.UpdateOCRSkipped(ctx, id, abandonedAfterInterruptionsReason)
		return err
	}

	procCtx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	p.setCurrent(id, cancel)
	defer p.setCurrent(xid.NilID(), nil)

	mimeStr := a.MIME.String()
	if !p.isSupportedMIME(mimeStr) {
		p.logger.Debug("skipping unsupported asset type for OCR", slog.String("id", id.String()), slog.String("mime", mimeStr))
		_, err := p.assetWriter.UpdateOCRSkipped(ctx, id, fmt.Sprintf("%s: %s", asset_writer.UnsupportedMIMEReasonPrefix, mimeStr))
		return err
	}

	maxMB := p.maxFileSizeMB(ctx)
	maxBytes := int64(maxMB) * 1024 * 1024
	if maxBytes > 0 && int64(a.Size) > maxBytes {
		p.logger.Warn("skipping OCR processing because file exceeds size limit", slog.String("id", id.String()), slog.Int("size", a.Size))
		_, err := p.assetWriter.UpdateOCRSkipped(ctx, id, fmt.Sprintf("file exceeds max size of %d MB", maxMB))
		return err
	}

	path := asset.BuildAssetPath(a.Name)

	exists, err := p.objects.Exists(ctx, path)
	if err != nil {
		p.logger.Error("failed to check asset existence for OCR", slog.String("id", id.String()), slog.String("error", err.Error()))
		_, _ = p.assetWriter.UpdateOCRFailed(ctx, id, fmt.Sprintf("existence check failed: %v", err))
		return fault.Wrap(err, fctx.With(ctx))
	}
	if !exists {
		p.logger.Warn("skipping OCR processing because asset file does not exist on disk", slog.String("id", id.String()), slog.String("path", path))
		_, err := p.assetWriter.UpdateOCRSkipped(ctx, id, "asset file not found on disk")
		return err
	}

	rc, _, err := p.objects.Read(ctx, path)
	if err != nil {
		p.logger.Error("failed to read asset object for OCR", slog.String("id", id.String()), slog.String("error", err.Error()))
		_, _ = p.assetWriter.UpdateOCRFailed(ctx, id, fmt.Sprintf("read object failed: %v", err))
		return fault.Wrap(err, fctx.With(ctx))
	}
	if closer, ok := rc.(io.Closer); ok {
		defer closer.Close()
	}

	var reader io.Reader = rc
	if maxBytes > 0 {
		reader = io.LimitReader(rc, maxBytes+1)
	}

	data, err := io.ReadAll(reader)
	if err != nil {
		_, _ = p.assetWriter.UpdateOCRFailed(ctx, id, fmt.Sprintf("read object failed: %v", err))
		return fault.Wrap(err, fctx.With(ctx))
	}
	if len(data) == 0 {
		_, err := p.assetWriter.UpdateOCRSkipped(ctx, id, "asset file is empty")
		return err
	}

	p.logger.Info("starting text extraction for asset", slog.String("id", id.String()), slog.String("filename", a.Name.String()))
	if resumed {
		_, _ = p.assetWriter.UpdateOCRResumed(ctx, id)
	} else {
		_, _ = p.assetWriter.UpdateOCRProcessing(ctx, id)
	}

	timeout := p.timeout(ctx)
	result, err := p.extractText(procCtx, data, mimeStr, timeout)
	if err != nil {
		return p.handleExtractionError(ctx, id, err, timeout)
	}

	text := sanitiseText(result.Text, p.cfg.OCRMaxTextLength)

	p.logger.Info("text extraction completed successfully",
		slog.String("id", id.String()),
		slog.Int("text_length", len(text)),
		slog.String("engine", result.Engine),
	)

	_, err = p.assetWriter.UpdateOCRCompleted(ctx, id, text)
	if err != nil {
		_, _ = p.assetWriter.UpdateOCRFailed(ctx, id, fmt.Sprintf("storing extracted text failed: %v", err))
		return fault.Wrap(err, fctx.With(ctx))
	}

	if p.bus != nil {
		p.bus.Publish(ctx, &message.EventAssetOCRCompleted{AssetID: id})
	}

	return nil
}

func (p *Processor) maxFileSizeMB(ctx context.Context) int {
	if p.settings == nil {
		return p.cfg.OCRMaxFileSizeMB
	}
	s, err := p.settings.Get(ctx)
	if err != nil {
		return p.cfg.OCRMaxFileSizeMB
	}
	if v, ok := s.Services.OrZero().Assets.OrZero().OCRMaxFileSizeMB.Get(); ok && v > 0 {
		return v
	}
	return p.cfg.OCRMaxFileSizeMB
}

func (p *Processor) timeout(ctx context.Context) time.Duration {
	if p.settings == nil {
		return p.cfg.OCRTimeout
	}
	s, err := p.settings.Get(ctx)
	if err != nil {
		return p.cfg.OCRTimeout
	}
	if v, ok := s.Services.OrZero().Assets.OrZero().OCRTimeout.Get(); ok && v > 0 {
		return v
	}
	return p.cfg.OCRTimeout
}

// stuckTimeout must outlast the extraction timeout, otherwise an asset that
// is legitimately still being extracted would be picked up again as stuck.
func (p *Processor) stuckTimeout(ctx context.Context) time.Duration {
	return max(p.cfg.OCRStuckTimeout, p.timeout(ctx)+time.Minute)
}

func (p *Processor) setCurrent(id xid.ID, cancel context.CancelCauseFunc) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.current = id
	p.cancelCurrent = cancel
}

const (
	skippedByAdminReason              = "skipped by administrator"
	abandonedAfterInterruptionsReason = "text extraction was interrupted twice (the server crashed or restarted during extraction)"
)

// SkipAsset stops text extraction for an asset: a running extraction is
// cancelled and anything not yet completed is marked skipped so it isn't
// retried.
func (p *Processor) SkipAsset(ctx context.Context, id xid.ID) (string, error) {
	p.mu.Lock()
	if p.current == id && p.cancelCurrent != nil {
		p.cancelCurrent(errOCRCancelled)
		p.mu.Unlock()
		return string(ent_asset.OcrStatusSkipped), nil
	}
	p.mu.Unlock()

	a, err := p.assetQuerier.GetByID(ctx, id)
	if err != nil {
		return "", fault.Wrap(err, fctx.With(ctx))
	}

	switch a.OCRStatus {
	case string(ent_asset.OcrStatusCompleted), string(ent_asset.OcrStatusSkipped):
		return a.OCRStatus, nil
	}

	if _, err := p.assetWriter.UpdateOCRSkipped(ctx, id, skippedByAdminReason); err != nil {
		return "", fault.Wrap(err, fctx.With(ctx))
	}
	return string(ent_asset.OcrStatusSkipped), nil
}

// sanitiseText makes extracted text storable: Postgres rejects NUL bytes and
// invalid UTF-8 in text columns, and PDF text layers regularly contain both.
func sanitiseText(text string, maxLen int) string {
	text = strings.ReplaceAll(text, "\x00", "")
	if maxLen > 0 && len(text) > maxLen {
		text = text[:maxLen]
	}
	return strings.ToValidUTF8(text, "")
}

// errOCRTimeout marks an extraction that ran past the configured deadline.
// It's distinct from a generic failure because retrying it would just hang
// again for the same duration - a single pathological file (e.g. a huge or
// adversarially crafted PDF) would otherwise tie up the single-slot OCR
// worker on every backfill pass, starving every other pending asset.
var errOCRTimeout = errors.New("ocr extraction timed out")

var errOCRCancelled = errors.New("ocr extraction cancelled by administrator")

// extractText bounds a single extraction attempt so that one slow or stuck
// engine invocation can't hold the processor's single concurrency slot (and
// therefore every other pending asset) forever.
func (p *Processor) extractText(ctx context.Context, data []byte, mimeStr string, timeout time.Duration) (infra_ocr.Result, error) {
	extractCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	result, err := p.ocrClient.ExtractText(extractCtx, data, mimeStr)
	if errors.Is(context.Cause(ctx), errOCRCancelled) {
		return infra_ocr.Result{}, errOCRCancelled
	}
	if err != nil && errors.Is(extractCtx.Err(), context.DeadlineExceeded) {
		return infra_ocr.Result{}, errOCRTimeout
	}

	return result, err
}

// handleExtractionError maps typed extraction errors onto the right terminal
// status: a missing engine binary or an unsupported/textless document is a
// permanent, expected condition (skipped, not retried), while anything else
// is a transient failure (failed, retried by the backfill).
func (p *Processor) handleExtractionError(ctx context.Context, id xid.ID, err error, timeout time.Duration) error {
	switch {
	case errors.Is(err, errOCRCancelled):
		p.logger.Info("OCR extraction cancelled by administrator", slog.String("id", id.String()))
		_, werr := p.assetWriter.UpdateOCRSkipped(ctx, id, skippedByAdminReason)
		return werr

	case errors.Is(err, errOCRTimeout):
		p.logger.Warn("OCR extraction timed out, skipping asset",
			slog.String("id", id.String()),
			slog.Duration("timeout", timeout),
		)
		_, werr := p.assetWriter.UpdateOCRSkipped(ctx, id, fmt.Sprintf("text extraction exceeded the %s timeout", timeout))
		return werr

	case errors.Is(err, infra_ocr.ErrEngineUnavailable):
		p.logger.Warn("OCR engine unavailable, skipping asset", slog.String("id", id.String()))
		_, werr := p.assetWriter.UpdateOCRSkipped(ctx, id, "ocr engine unavailable")
		return werr

	case errors.Is(err, infra_ocr.ErrUnsupportedMIME):
		_, werr := p.assetWriter.UpdateOCRSkipped(ctx, id, asset_writer.UnsupportedMIMEReasonPrefix)
		return werr

	case errors.Is(err, infra_ocr.ErrNoText):
		_, werr := p.assetWriter.UpdateOCRSkipped(ctx, id, "document contains no extractable text")
		return werr

	case errors.Is(err, infra_ocr.ErrNoTextLayer):
		_, werr := p.assetWriter.UpdateOCRSkipped(ctx, id, "pdf has no usable text layer and no rasteriser available")
		return werr

	default:
		p.logger.Error("text extraction failed for asset", slog.String("id", id.String()), slog.String("error", err.Error()))
		_, _ = p.assetWriter.UpdateOCRFailed(ctx, id, err.Error())
		return fault.Wrap(err, fctx.With(ctx))
	}
}

// supportedOCRMIMETypes whitelists the exact formats Tesseract can handle.
// Asset filenames are slugified on upload (BuildAssetPath strips extensions
// entirely, e.g. "photo.png" -> "photo-png"), so filtering by filename
// extension isn't viable here — the MIME type, sniffed from file content on
// upload (see asset_upload.Uploader), is the only reliable signal. This is
// deliberately narrower than a generic "image/*" prefix match: that would
// still let image/svg+xml through, and Tesseract/Leptonica can't rasterise
// vector formats ("Leptonica Error in pixRead: image file not found").
var supportedOCRMIMETypes = map[string]bool{
	"image/png":       true,
	"image/jpeg":      true,
	"application/pdf": true,
}

// IsSupportedMIME reports whether an asset of this content type is worth
// enqueueing for text extraction at all. Upload sites use it to avoid
// dispatching commands that this package would immediately mark as skipped.
func IsSupportedMIME(m string) bool {
	return supportedOCRMIMETypes[infra_ocr.BaseMIME(m)] || infra_ocr.IsDocumentMIME(m)
}

func (p *Processor) isSupportedMIME(m string) bool {
	return IsSupportedMIME(m)
}

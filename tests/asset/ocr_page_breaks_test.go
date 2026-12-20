package asset_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/rs/xid"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	"github.com/Southclaws/storyden/app/resources/asset/asset_querier"
	"github.com/Southclaws/storyden/app/resources/asset/asset_writer"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/services/ocr"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/config"
	infra_ocr "github.com/Southclaws/storyden/internal/infrastructure/ocr"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/tests"
)

func TestOCR_RequeuesPDFsExtractedWithoutPageBreaks(t *testing.T) {
	cfg := &config.Config{
		OCREnabled:         true,
		OCRProvider:        "textlayer",
		OCRBackfillEnabled: false,
		OCRTimeout:         60 * time.Second,
	}

	integration.Test(t, cfg, e2e.Setup(), fx.Invoke(func(
		root context.Context,
		lc fx.Lifecycle,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
		aq *asset_querier.Querier,
		writer *asset_writer.Writer,
		proc *ocr.Processor,
	) {
		lc.Append(fx.StartHook(func() {
			r := require.New(t)

			memberCtx, _ := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
			session := sh.WithSession(memberCtx)

			upload := func(text string) xid.ID {
				a := uploadTestAsset(t, root, cl, session, "application/pdf", tests.BuildTestPDF(text))
				id, err := xid.FromString(a.Id)
				r.NoError(err)
				r.NoError(proc.ProcessAsset(root, id))
				return id
			}

			legacy := upload("Speicheltest Ernaehrungslenkung")
			current := upload("Kariesrisiko Anamnese")
			truncated := upload("Fluoridierung Prophylaxe")

			got, err := aq.GetByID(root, current)
			r.NoError(err)
			r.Contains(got.OCRText.OrZero(), infra_ocr.PageBreak)

			_, err = writer.UpdateOCRCompleted(root, legacy, "Speicheltest Ernaehrungslenkung")
			r.NoError(err)
			_, err = writer.UpdateOCRCompleted(root, truncated, strings.Repeat("x", 64))
			r.NoError(err)

			ids, err := writer.RequeuePDFsWithoutPageBreaks(root, infra_ocr.PageBreak, 64)
			r.NoError(err)
			r.Contains(ids, legacy)
			r.NotContains(ids, current)
			r.NotContains(ids, truncated)

			got, err = aq.GetByID(root, legacy)
			r.NoError(err)
			r.Equal("pending", got.OCRStatus)
			r.Equal("Speicheltest Ernaehrungslenkung", got.OCRText.OrZero(), "old text stays searchable until extracted again")

			r.NoError(proc.ProcessAsset(root, legacy))

			got, err = aq.GetByID(root, legacy)
			r.NoError(err)
			r.Equal("completed", got.OCRStatus)
			r.Contains(got.OCRText.OrZero(), infra_ocr.PageBreak)

			ids, err = writer.RequeuePDFsWithoutPageBreaks(root, infra_ocr.PageBreak, 64)
			r.NoError(err)
			r.NotContains(ids, legacy)
		}))
	}))
}

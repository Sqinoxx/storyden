package asset

import (
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/services/asset/asset_download"
	"github.com/Southclaws/storyden/app/services/asset/asset_hash"
	"github.com/Southclaws/storyden/app/services/asset/asset_import"
	"github.com/Southclaws/storyden/app/services/asset/asset_link"
	"github.com/Southclaws/storyden/app/services/asset/asset_preview"
	"github.com/Southclaws/storyden/app/services/asset/asset_thumbnail"
	"github.com/Southclaws/storyden/app/services/asset/asset_upload"
)

func Build() fx.Option {
	return fx.Options(
		fx.Provide(
			asset_upload.New,
			asset_download.New,
			asset_link.New,
			asset_import.New,
			asset_preview.New,
			asset_preview.NewSofficeConverter,
			asset_thumbnail.New,
		),
		asset_hash.Build(),
	)
}

package bindings

import (
	"bytes"
	"context"
	"encoding/json"
	"html/template"
	"net/url"

	"github.com/Southclaws/fault"

	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/config"
)

type Spec struct {
	address url.URL
	spec    map[string]any
}

func NewSpec(cfg config.Config) (Spec, error) {
	spec, err := openapi.GetSwagger()
	if err != nil {
		return Spec{}, fault.Wrap(err)
	}

	spec.Servers[0].URL = cfg.PublicAPIAddress.JoinPath("/api").String()

	raw, err := json.Marshal(spec)
	if err != nil {
		return Spec{}, fault.Wrap(err)
	}

	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return Spec{}, fault.Wrap(err)
	}

	return Spec{
		address: cfg.PublicAPIAddress,
		spec:    doc,
	}, nil
}

func (v *Spec) GetSpec(context.Context, openapi.GetSpecRequestObject) (openapi.GetSpecResponseObject, error) {
	return openapi.GetSpec200ApplicationVndOaiOpenapiPlusJSONVersion310Response(v.spec), nil
}

var docsTemplate = template.Must(template.New("docs").Parse(`<!doctype html>
<html>
  <head>
    <title>Storyden API documentation</title>
    <meta charset="utf-8" />
    <meta
      name="viewport"
      content="width=device-width, initial-scale=1" />
  </head>
  <body>
    <script
      id="api-reference"
      data-url={{ .SchemaURL }}
	></script>
    <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>
  </body>
</html>`))

func (v *Spec) GetDocs(ctx context.Context, request openapi.GetDocsRequestObject) (openapi.GetDocsResponseObject, error) {
	schemaURL := v.address.JoinPath("/api/openapi.json")

	b := bytes.NewBuffer(nil)

	docsTemplate.Execute(b, map[string]string{
		"SchemaURL": schemaURL.String(),
	})

	return openapi.GetDocs200TexthtmlResponse{
		Body:          b,
		ContentLength: int64(b.Len()),
	}, nil
}

package ai

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/fmsg"
	"github.com/invopop/jsonschema"
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/packages/param"
	"github.com/openai/openai-go/shared"
)

// ErrInvalidAnswer means the model answered, but not with JSON matching the
// schema. Small local models do this now and then, so callers may retry.
var ErrInvalidAnswer = errors.New("language model answer does not match the schema")

func PromptObject[T any](ctx context.Context, prompter Prompter, description, input string, schema T, opts ...Option) (*T, error) {
	serialisedSchema, err := schemaFromObjectInstance(schema)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	var result T
	if err := PromptSchema(ctx, prompter, description, input, serialisedSchema, &result, opts...); err != nil {
		return nil, err
	}

	return &result, nil
}

// PromptSchema is PromptObject for schemas built at runtime, such as one that
// constrains a field to an enum of values loaded from the database.
func PromptSchema(ctx context.Context, prompter Prompter, description, input string, schema any, out any, opts ...Option) (err error) {
	if q, ok := prompter.(*Queue); ok {
		o := applyOptions(opts)
		start := q.now()
		defer func() { q.report(o.Feature, start, err) }()

		jctx, release, err := q.acquire(ctx, o.Priority)
		if err != nil {
			return err
		}
		defer release()
		start = q.now()
		if err := promptSchema(jctx, q.inner, description, input, schema, out, opts); err != nil {
			return preempted(jctx, err)
		}
		return nil
	}
	return promptSchema(ctx, prompter, description, input, schema, out, opts)
}

func promptSchema(ctx context.Context, prompter Prompter, description, input string, schema any, out any, opts []Option) error {
	s, ok := prompter.(*OpenAI)
	if !ok {
		return fault.New("structured prompt only supported with OpenAI prompter")
	}

	params := s.params(input, opts)
	if applyOptions(opts).Temperature == nil {
		params.Temperature = param.NewOpt(0.0)
	}
	params.ResponseFormat = openai.ChatCompletionNewParamsResponseFormatUnion{
		OfJSONSchema: &shared.ResponseFormatJSONSchemaParam{
			JSONSchema: shared.ResponseFormatJSONSchemaJSONSchemaParam{
				Name:        "json_schema",
				Strict:      param.NewOpt(true),
				Description: param.NewOpt(description),
				Schema:      schema,
			},
		},
	}

	res, err := s.client.Chat.Completions.New(ctx, params)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	if len(res.Choices) == 0 {
		return fault.Wrap(ErrInvalidAnswer, fctx.With(ctx), fmsg.With("result choices are empty"))
	}

	choice := res.Choices[0]

	if choice.Message.JSON.Content.Raw() == "" {
		return fault.Wrap(ErrInvalidAnswer, fctx.With(ctx), fmsg.With("result json is empty"))
	}

	if !choice.Message.JSON.Content.Valid() {
		return fault.Wrap(ErrInvalidAnswer, fctx.With(ctx), fmsg.With("result is not valid JSON"))
	}

	if err := json.Unmarshal([]byte(choice.Message.Content), out); err != nil {
		return fault.Wrap(ErrInvalidAnswer, fctx.With(ctx), fmsg.With(err.Error()))
	}

	return nil
}

func schemaFromObjectInstance[T any](instance T) (any, error) {
	r := jsonschema.Reflector{
		Anonymous:                 true,
		ExpandedStruct:            true,
		AllowAdditionalProperties: false,
		DoNotReference:            true,
	}

	schema := r.Reflect(instance)

	return schema, nil
}

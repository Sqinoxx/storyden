package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/rs/xid"
)

type Asset struct {
	ent.Schema
}

func (Asset) Mixin() []ent.Mixin {
	return []ent.Mixin{Identifier{}, CreatedAt{}, UpdatedAt{}}
}

func (Asset) Fields() []ent.Field {
	return []ent.Field{
		field.String("filename"),

		field.Int("size").
			Annotations(entsql.Default("0")),

		field.String("mime_type").
			Annotations(entsql.Default("application/octet-stream")),

		field.JSON("metadata", map[string]any{}).Optional(),

		field.String("content_hash").Optional().Nillable(),

		field.Text("ocr_text").Optional().Nillable(),
		field.Enum("ocr_status").Values("pending", "processing", "completed", "failed", "skipped").Default("pending"),
		field.String("ocr_error").Optional().Nillable(),
		field.Time("ocr_processed_at").Optional().Nillable(),

		field.Text("ai_summary").Optional().Nillable(),
		field.String("ai_summary_hash").Optional().Nillable(),
		field.Enum("ai_summary_quality").Values("quick", "full").Optional().Nillable(),
		field.Enum("ai_summary_status").Values("none", "queued", "done", "failed", "skipped").Default("none"),
		field.String("ai_summary_version").Optional().Nillable(),
		field.Int("page_count").Optional().Nillable(),

		// Edges
		field.String("account_id").GoType(xid.ID{}),
		field.String("parent_asset_id").GoType(xid.ID{}).Optional().Nillable(),
	}
}

func (Asset) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("filename"),
		index.Fields("ocr_status"),
		index.Fields("ai_summary_status"),
		index.Fields("content_hash"),
	}
}

func (Asset) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("posts", Post.Type).
			Ref("assets"),

		edge.From("nodes", Node.Type).
			Ref("assets"),

		edge.From("links", Link.Type).
			Ref("assets"),

		edge.From("listings", Listing.Type).
			Ref("assets"),

		edge.From("owner", Account.Type).
			Field("account_id").
			Ref("assets").
			Unique().
			Required(),

		edge.To("assets", Asset.Type).
			From("parent").
			Unique().
			Field("parent_asset_id"),

		edge.To("event", Event.Type),

		edge.To("bug_reports", BugReport.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

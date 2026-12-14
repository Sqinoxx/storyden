package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type ServerError struct {
	ent.Schema
}

func (ServerError) Mixin() []ent.Mixin {
	return []ent.Mixin{Identifier{}, CreatedAt{}, UpdatedAt{}}
}

func (ServerError) Fields() []ent.Field {
	return []ent.Field{
		field.String("fingerprint").Unique().Immutable(),
		field.String("method"),
		field.Text("route"),
		field.Int("status"),
		field.Text("message"),
		field.Bool("panic").Default(false),
		field.Int("count").Default(1),
		field.Time("first_seen_at").Default(time.Now).Immutable(),
		field.Time("last_seen_at").Default(time.Now),
		field.String("last_trace_id").Optional().Nillable(),
		field.Time("resolved_at").Optional().Nillable(),
	}
}

func (ServerError) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("last_seen_at"),
		index.Fields("resolved_at"),
	}
}

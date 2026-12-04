package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/rs/xid"
)

type PushSubscription struct {
	ent.Schema
}

func (PushSubscription) Mixin() []ent.Mixin {
	return []ent.Mixin{Identifier{}, CreatedAt{}, UpdatedAt{}}
}

func (PushSubscription) Fields() []ent.Field {
	return []ent.Field{
		field.String("account_id").
			GoType(xid.ID{}).
			NotEmpty(),

		field.Text("endpoint").
			Unique().
			NotEmpty().
			Sensitive(),

		field.String("p256dh").
			NotEmpty().
			Sensitive(),

		field.String("auth").
			NotEmpty().
			Sensitive(),

		field.String("user_agent").
			Optional(),

		field.Time("last_used_at").
			Optional().
			Nillable(),
	}
}

func (PushSubscription) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("account", Account.Type).
			Ref("push_subscriptions").
			Field("account_id").
			Required().
			Unique(),
	}
}

func (PushSubscription) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("account_id"),
	}
}

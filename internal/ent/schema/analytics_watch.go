package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/rs/xid"
)

// AnalyticsView is a named selection of filters on the statistics page.
type AnalyticsView struct {
	ent.Schema
}

func (AnalyticsView) Mixin() []ent.Mixin {
	return []ent.Mixin{Identifier{}, CreatedAt{}}
}

func (AnalyticsView) Fields() []ent.Field {
	return []ent.Field{
		field.String("account_id").GoType(xid.ID{}).Immutable(),
		field.String("name"),
		field.String("query"),
		field.Bool("shared").Default(false),
	}
}

func (AnalyticsView) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("account", Account.Type).
			Ref("analytics_views").
			Field("account_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (AnalyticsView) Indexes() []ent.Index {
	return []ent.Index{index.Fields("account_id")}
}

// AnalyticsGoal is a figure the community wants to reach in every period.
type AnalyticsGoal struct {
	ent.Schema
}

func (AnalyticsGoal) Mixin() []ent.Mixin {
	return []ent.Mixin{Identifier{}, CreatedAt{}}
}

func (AnalyticsGoal) Fields() []ent.Field {
	return []ent.Field{
		field.String("measure").MaxLen(40),
		field.String("period").MaxLen(20),
		field.Float("target"),
		field.String("reached_period").Default(""),
	}
}

// AnalyticsAlert watches one figure. While triggered_at is set the condition
// holds and nobody is told again.
type AnalyticsAlert struct {
	ent.Schema
}

func (AnalyticsAlert) Mixin() []ent.Mixin {
	return []ent.Mixin{Identifier{}, CreatedAt{}}
}

func (AnalyticsAlert) Fields() []ent.Field {
	return []ent.Field{
		field.String("measure").MaxLen(40),
		field.String("condition").MaxLen(20),
		field.Float("threshold"),
		field.String("window").MaxLen(20),
		field.Bool("enabled").Default(true),
		field.Time("triggered_at").Optional().Nillable(),
		field.Time("last_triggered_at").Optional().Nillable(),
		field.Time("checked_at").Optional().Nillable(),
		field.Float("value").Optional().Nillable(),
		field.Float("base").Optional().Nillable(),
	}
}

// AnalyticsSubscription is what one member wants to be told about.
type AnalyticsSubscription struct {
	ent.Schema
}

func (AnalyticsSubscription) Mixin() []ent.Mixin {
	return []ent.Mixin{Identifier{}, CreatedAt{}}
}

func (AnalyticsSubscription) Fields() []ent.Field {
	return []ent.Field{
		field.String("account_id").GoType(xid.ID{}).Unique().Immutable(),
		field.Bool("report_email").Default(false),
		field.Bool("report_notice").Default(false),
		field.Bool("alert_email").Default(false),
		field.Bool("alert_notice").Default(false),
		field.String("report_week").Default(""),
	}
}

func (AnalyticsSubscription) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("account", Account.Type).
			Ref("analytics_subscription").
			Field("account_id").
			Unique().
			Required().
			Immutable(),
	}
}

// AnalyticsMarker explains a stretch of days in the charts, such as an exam
// phase or a release.
type AnalyticsMarker struct {
	ent.Schema
}

func (AnalyticsMarker) Mixin() []ent.Mixin {
	return []ent.Mixin{Identifier{}, CreatedAt{}}
}

func (AnalyticsMarker) Fields() []ent.Field {
	return []ent.Field{
		field.String("kind").MaxLen(20),
		field.String("label"),
		field.String("from_day").MaxLen(10),
		field.String("to_day").MaxLen(10),
	}
}

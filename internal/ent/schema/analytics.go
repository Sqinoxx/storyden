package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/rs/xid"
)

// AnalyticsEvent is one raw usage event. It deliberately has no account and is
// only precise to the hour, so nobody can look up who read or searched what.
type AnalyticsEvent struct {
	ent.Schema
}

func (AnalyticsEvent) Mixin() []ent.Mixin {
	return []ent.Mixin{Identifier{}}
}

func (AnalyticsEvent) Fields() []ent.Field {
	return []ent.Field{
		field.String("day").MaxLen(10).Immutable(),
		field.Int("hour").Immutable(),
		field.String("kind").MaxLen(40).Immutable(),
		field.String("route").Default("").Immutable(),
		field.String("previous_route").Default("").Immutable(),
		field.String("target_kind").Default("").Immutable(),
		field.String("target_key").Default("").Immutable(),
		field.String("label").Default("").Immutable(),
		field.String("referrer").Default("").Immutable(),
		field.String("device").Default("").Immutable(),
		field.String("audience").Default("").Immutable(),
		field.Int("semester").Optional().Nillable().Immutable(),
		field.Bool("entry").Default(false).Immutable(),
		field.Bool("first_today").Default(false).Immutable(),
		field.Int64("value").Default(0).Immutable(),
	}
}

func (AnalyticsEvent) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("kind", "day"),
		index.Fields("day"),
		index.Fields("target_kind", "target_key"),
	}
}

// AnalyticsCounter is a daily sum without any reference to a person. It is kept
// after the raw events it was built from are gone.
type AnalyticsCounter struct {
	ent.Schema
}

func (AnalyticsCounter) Mixin() []ent.Mixin {
	return []ent.Mixin{Identifier{}}
}

func (AnalyticsCounter) Fields() []ent.Field {
	return []ent.Field{
		field.String("day").MaxLen(10).Immutable(),
		field.String("metric").MaxLen(40).Immutable(),
		field.String("dimension").Default("").Immutable(),
		field.String("key").Default("").Immutable(),
		field.Int64("count").Default(0),
		field.Int64("sum").Default(0),
	}
}

func (AnalyticsCounter) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("day", "metric", "dimension", "key").
			Unique().
			StorageKey("unique_analytics_counter"),
		index.Fields("metric", "dimension", "day"),
	}
}

// AccountActivity is one row per member and day on which they were here.
type AccountActivity struct {
	ent.Schema
}

func (AccountActivity) Mixin() []ent.Mixin {
	return []ent.Mixin{Identifier{}}
}

func (AccountActivity) Fields() []ent.Field {
	return []ent.Field{
		field.String("account_id").GoType(xid.ID{}).Immutable(),
		field.String("day").MaxLen(10).Immutable(),
		field.Time("first_seen_at"),
		field.Time("last_seen_at"),
		field.Int("active_seconds").Default(0),
		field.Int("page_views").Default(0),
		field.Int("visits").Default(0),
		field.JSON("clients", []string{}).Optional(),
	}
}

func (AccountActivity) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("account", Account.Type).
			Ref("activity").
			Field("account_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (AccountActivity) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("account_id", "day").
			Unique().
			StorageKey("unique_account_activity"),
		index.Fields("day"),
	}
}

// ServerMetricHour keeps the server load beyond a restart.
type ServerMetricHour struct {
	ent.Schema
}

func (ServerMetricHour) Mixin() []ent.Mixin {
	return []ent.Mixin{Identifier{}}
}

func (ServerMetricHour) Fields() []ent.Field {
	return []ent.Field{
		field.Time("hour").Unique().Immutable(),
		field.Int("samples").Default(0),
		field.Float("cpu_avg").Default(0),
		field.Float("cpu_max").Default(0),
		field.Float("mem_avg").Default(0),
		field.Float("mem_max").Default(0),
		field.Int("temperature_samples").Default(0),
		field.Float("temperature_avg").Default(0),
		field.Float("temperature_max").Default(0),
		field.Int64("disk_used_bytes").Default(0),
		field.Int64("disk_total_bytes").Default(0),
		field.Int64("db_size_bytes").Default(0),
		field.Int64("net_in_bytes").Default(0),
		field.Int64("net_out_bytes").Default(0),
		field.Int64("disk_read_bytes").Default(0),
		field.Int64("disk_write_bytes").Default(0),
		field.Int64("requests").Default(0),
		field.Int64("errors").Default(0),
		field.Float("latency_avg_ms").Default(0),
		field.Float("latency_p95_max_ms").Default(0),
		field.Time("updated_at").Default(time.Now),
	}
}

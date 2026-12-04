package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/rs/xid"
)

type ExamSubject struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ExamAnswer struct {
	Values []string `json:"values,omitempty"`
	Other  string   `json:"other,omitempty"`
	Text   string   `json:"text,omitempty"`
}

type ExamSurvey struct {
	ent.Schema
}

func (ExamSurvey) Mixin() []ent.Mixin {
	return []ent.Mixin{Identifier{}, CreatedAt{}, UpdatedAt{}}
}

func (ExamSurvey) Fields() []ent.Field {
	return []ent.Field{
		field.String("title").NotEmpty(),
		field.String("footer").Default(""),
		field.JSON("subjects", []ExamSubject{}),
		field.String("category_id").GoType(xid.ID{}),
		field.String("thread_id").GoType(xid.ID{}).Optional().Nillable(),
		field.String("created_by").GoType(xid.ID{}),
		field.Time("closed_at").Optional().Nillable(),
		field.String("closed_by").GoType(xid.ID{}).Optional().Nillable(),
		field.Time("last_reminded_at").Optional().Nillable(),
	}
}

func (ExamSurvey) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("thread", Post.Type).
			Ref("exam_survey").
			Field("thread_id").
			Unique(),

		edge.To("protocols", ExamProtocol.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),

		edge.To("members", ExamSurveyMember.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (ExamSurvey) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("category_id"),
		index.Fields("thread_id"),
	}
}

type ExamProtocol struct {
	ent.Schema
}

func (ExamProtocol) Mixin() []ent.Mixin {
	return []ent.Mixin{Identifier{}, CreatedAt{}, UpdatedAt{}}
}

func (ExamProtocol) Fields() []ent.Field {
	return []ent.Field{
		field.String("survey_id").GoType(xid.ID{}),
		field.String("account_id").GoType(xid.ID{}).Optional().Nillable(),
		field.String("subject_id").NotEmpty(),
		field.String("examiner").Default(""),
		field.JSON("answers", map[string]ExamAnswer{}).Optional(),
		field.Int("grade").Optional().Nillable(),
		field.Time("submitted_at").Optional().Nillable(),
		field.Int("revision").Default(0),
	}
}

func (ExamProtocol) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("survey", ExamSurvey.Type).
			Ref("protocols").
			Field("survey_id").
			Unique().
			Required(),

		edge.From("author", Account.Type).
			Ref("exam_protocols").
			Field("account_id").
			Unique(),
	}
}

func (ExamProtocol) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("survey_id", "account_id", "subject_id").
			Unique().
			StorageKey("unique_exam_protocol"),
		index.Fields("subject_id", "examiner"),
	}
}

type ExamSurveyMember struct {
	ent.Schema
}

func (ExamSurveyMember) Mixin() []ent.Mixin {
	return []ent.Mixin{Identifier{}, CreatedAt{}, UpdatedAt{}}
}

func (ExamSurveyMember) Fields() []ent.Field {
	return []ent.Field{
		field.String("survey_id").GoType(xid.ID{}),
		field.String("account_id").GoType(xid.ID{}),
		field.Enum("inclusion").Values("auto", "included", "excluded").Default("auto"),
		field.Bool("frozen").Default(false),
		field.JSON("exempt_subjects", []string{}).Optional(),
		field.Time("deposit_refunded_at").Optional().Nillable(),
		field.String("deposit_refunded_by").GoType(xid.ID{}).Optional().Nillable(),
		field.String("first_name").Optional().Nillable(),
	}
}

func (ExamSurveyMember) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("survey", ExamSurvey.Type).
			Ref("members").
			Field("survey_id").
			Unique().
			Required(),

		edge.From("account", Account.Type).
			Ref("exam_survey_memberships").
			Field("account_id").
			Unique().
			Required(),
	}
}

func (ExamSurveyMember) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("survey_id", "account_id").
			Unique().
			StorageKey("unique_exam_survey_member"),
	}
}

package schema

import (
	"nova-api/app/schema/mixin"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type User struct {
	ent.Schema
}

func (User) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "message_logs"},
	}
}

func (User) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
	}
}

func (User) Fields() []ent.Field {
	fields := []ent.Field{
		field.Int64("id").
			Positive().
			Unique().
			Comment("主键"),

		field.String("name").
			MaxLen(50).
			Default("").
			Comment("用户名"),

		field.String("mobile").
			MaxLen(20).
			Default("").
			Comment("手机号"),

		field.String("avatar").
			MaxLen(255).
			Default("").
			Comment("头像"),

		field.String("openid").
			Unique().
			MaxLen(32).
			Comment("OpenID"),

		field.String("unionid").
			MaxLen(32).
			Default("").
			Comment("UnionID"),

		field.Int8("gender").
			Default(3).
			Comment("性别"),

		field.Int8("status").
			Default(1).
			Comment("状态"),
	}

	return append(fields, mixin.TimeFields()...)
}

func (User) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("mobile"),
	}
}

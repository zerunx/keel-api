package schema

import (
	"nova-api/app/schema/mixin"
	"nova-api/internal/utils"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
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
		mixin.SoftDelete{},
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

		field.Time("created_at").
			GoType(utils.DateTime{}).
			Default(utils.Now).
			SchemaType(map[string]string{
				dialect.Postgres: "timestamp(0) without time zone",
			}).
			Comment("创建时间"),

		field.Time("updated_at").
			GoType(utils.DateTime{}).
			Default(utils.Now).
			UpdateDefault(utils.Now).
			SchemaType(map[string]string{
				dialect.Postgres: "timestamp(0) without time zone",
			}).
			Comment("更新时间"),

		field.Time("deleted_at").
			Optional().
			Nillable().
			GoType(utils.DateTime{}).
			SchemaType(map[string]string{
				dialect.Postgres: "timestamp(0) without time zone",
			}).
			Comment("删除时间"),
	}

	return fields
}

func (User) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("mobile"),
	}
}

package schema

import (
	"nova-api/app/schema/mixin"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type MessageLog struct {
	ent.Schema
}

func (MessageLog) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "message_logs"},
	}
}

func (MessageLog) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
	}
}

func (MessageLog) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Positive().
			Unique().
			Comment("主键"),

		field.Int64("user_id").
			Default(0).
			Comment("用户ID"),

		field.String("openid").
			MaxLen(32).
			Default("").
			Comment("OpenID"),

		field.String("template_id").
			MaxLen(64).
			Default("").
			Comment("模板ID"),

		field.String("page").
			MaxLen(128).
			Default("").
			Comment("跳转页面"),

		field.Int8("message_type").
			Default(1).
			Comment("消息类型，1：喝水提醒"),

		field.Int8("status").
			Default(1).
			Comment("状态，1：成功，2：失败"),

		field.Int("err_code").
			Default(0).
			Comment("微信错误码"),

		field.String("err_msg").
			MaxLen(255).
			Default("").
			Comment("微信错误信息"),
	}
}

func (MessageLog) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "created_at"),
		index.Fields("openid", "created_at"),
		index.Fields("message_type", "status"),
	}
}

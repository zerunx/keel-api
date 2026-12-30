package mixin

import (
	"fmt"
	"slices"

	"keel-api/internal/utils"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/field"
)

type TimeField string

const (
	CreatedAt TimeField = "created_at"
	UpdatedAt TimeField = "updated_at"
	DeletedAt TimeField = "deleted_at"
)

var allTimeFields = []TimeField{CreatedAt, UpdatedAt, DeletedAt}

// return mixin.WithTimestamps(fields, mixin.CreatedAt) // created_at only
func WithTimestamps(fields []ent.Field, selected ...TimeField) []ent.Field {
	if len(selected) == 0 {
		selected = allTimeFields
	}
	for _, s := range selected {
		if !slices.Contains(allTimeFields, s) {
			panic(fmt.Sprintf("unknown time field: %q", s))
		}
	}

	ts := map[string]string{dialect.Postgres: "timestamp(0) without time zone"}

	for _, f := range allTimeFields {
		if !slices.Contains(selected, f) {
			continue
		}
		switch f {
		case CreatedAt:
			fields = append(fields, field.Time("created_at").
				GoType(utils.DateTime{}).
				Default(utils.Now).
				SchemaType(ts).
				Comment(""))
		case UpdatedAt:
			fields = append(fields, field.Time("updated_at").
				GoType(utils.DateTime{}).
				Default(utils.Now).
				UpdateDefault(utils.Now).
				SchemaType(ts).
				Comment(""))
		case DeletedAt:
			fields = append(fields, field.Time("deleted_at").
				Optional().
				Nillable().
				GoType(utils.DateTime{}).
				SchemaType(ts).
				Comment(""))
		}
	}
	return fields
}

package schema

import (
	"time"

	"ai-chat/internal/idgen"
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type Product struct {
	ent.Schema
}

func (Product) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").
			DefaultFunc(func() string {
				return idgen.NewUUID()
			}).
			Unique().
			Immutable().
			Comment("UUID v7 主键"),
		field.String("name").
			NotEmpty().
			MaxLen(200).
			Comment("产品名称"),
		field.String("description").
			Optional().
			MaxLen(1000).
			Comment("产品描述"),
		field.Float("price").
			Positive().
			Comment("产品价格"),
		field.Int("stock").
			NonNegative().
			Default(0).
			Comment("库存数量"),
		field.Time("created_at").
			Default(time.Now).
			Comment("创建时间"),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now).
			Comment("更新时间"),
		field.Time("deleted_at").
			Optional().
			Nillable().
			Comment("软删除时间"),
	}
}

func (Product) Edges() []ent.Edge {
	return nil
}

func (Product) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("name").
			Annotations(entsql.IndexWhere("deleted_at IS NULL")),
		index.Fields("id"),
	}
}

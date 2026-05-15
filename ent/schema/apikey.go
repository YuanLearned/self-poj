package schema

import (
	"time"

	"ai-chat/internal/idgen"
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type APIKey struct {
	ent.Schema
}

func (APIKey) Fields() []ent.Field {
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
			MaxLen(100).
			Comment("API密钥名称"),
		field.String("provider").
			NotEmpty().
			MaxLen(50).
			Comment("服务提供商，如：deepseek, openai"),
		field.String("api_key").
			NotEmpty().
			MaxLen(500).
			Sensitive().
			Comment("API密钥"),
		field.String("base_url").
			Optional().
			MaxLen(500).
			Comment("API基础URL"),
		field.Bool("enabled").
			Default(true).
			Comment("是否启用"),
		field.JSON("config", map[string]interface{}{}).
			Optional().
			Comment("额外配置"),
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

func (APIKey) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("models", Model.Type),
	}
}

func (APIKey) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("provider", "enabled").
			Annotations(entsql.IndexWhere("deleted_at IS NULL")),
		index.Fields("id"),
	}
}

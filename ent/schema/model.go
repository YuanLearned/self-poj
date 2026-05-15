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

type Model struct {
	ent.Schema
}

func (Model) Fields() []ent.Field {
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
			Comment("模型名称，如：deepseek-v4-pro"),
		field.String("display_name").
			NotEmpty().
			MaxLen(200).
			Comment("显示名称"),
		field.String("description").
			Optional().
			MaxLen(1000).
			Comment("模型描述"),
		field.String("provider").
			NotEmpty().
			MaxLen(50).
			Comment("服务提供商，如：deepseek"),
		field.String("model_type").
			NotEmpty().
			MaxLen(50).
			Default("chat").
			Comment("模型类型，如：chat, reasoner"),
		field.Float("price_input").
			Min(0).
			Default(0).
			Comment("输入价格（每千token）"),
		field.Float("price_output").
			Min(0).
			Default(0).
			Comment("输出价格（每千token）"),
		field.Int("max_tokens").
			Positive().
			Optional().
			Comment("最大token数"),
		field.Int("context_window").
			Positive().
			Optional().
			Comment("上下文窗口大小"),
		field.JSON("capabilities", []string{}).
			Optional().
			Comment("模型能力列表"),
		field.JSON("default_params", map[string]interface{}{}).
			Optional().
			Comment("默认参数配置"),
		field.Bool("enabled").
			Default(true).
			Comment("是否启用"),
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

func (Model) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("api_key", APIKey.Type).
			Ref("models").
			Unique(),
		edge.To("conversations", Conversation.Type),
	}
}

func (Model) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("name").
			Annotations(entsql.IndexWhere("deleted_at IS NULL")),
		index.Fields("provider", "enabled").
			Annotations(entsql.IndexWhere("deleted_at IS NULL")),
		index.Fields("id"),
	}
}

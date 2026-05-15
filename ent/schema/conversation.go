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

type Conversation struct {
	ent.Schema
}

func (Conversation) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").
			DefaultFunc(func() string {
				return idgen.NewUUID()
			}).
			Unique().
			Immutable().
			Comment("UUID v7 主键"),
		field.String("title").
			NotEmpty().
			MaxLen(500).
			Comment("对话标题"),
		field.String("user_id").
			NotEmpty().
			Comment("用户ID"),
		field.Text("system_prompt").
			Optional().
			Comment("系统提示词配置"),
		field.JSON("params", map[string]interface{}{}).
			Optional().
			Comment("对话参数配置"),
		field.Int("message_count").
			NonNegative().
			Default(0).
			Comment("消息数量"),
		field.Int("input_tokens").
			NonNegative().
			Default(0).
			Comment("输入token总数"),
		field.Int("output_tokens").
			NonNegative().
			Default(0).
			Comment("输出token总数"),
		field.Float("total_cost").
			Min(0).
			Default(0).
			Comment("总费用"),
		field.String("status").
			NotEmpty().
			MaxLen(50).
			Default("active").
			Comment("状态：active, archived"),
		field.Time("last_message_at").
			Optional().
			Comment("最后消息时间"),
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

func (Conversation) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("model", Model.Type).
			Ref("conversations").
			Unique(),
		edge.To("messages", Message.Type),
	}
}

func (Conversation) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "status").
			Annotations(entsql.IndexWhere("deleted_at IS NULL")),
		index.Fields("user_id", "created_at").
			Annotations(entsql.IndexWhere("deleted_at IS NULL")),
		index.Fields("id"),
	}
}

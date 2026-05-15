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

type Message struct {
	ent.Schema
}

func (Message) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").
			DefaultFunc(func() string {
				return idgen.NewUUID()
			}).
			Unique().
			Immutable().
			Comment("UUID v7 主键"),
		field.String("role").
			NotEmpty().
			MaxLen(50).
			Comment("角色：system, user, assistant, tool"),
		field.String("content").
			NotEmpty().
			Comment("消息内容"),
		field.String("content_type").
			NotEmpty().
			MaxLen(50).
			Default("text").
			Comment("内容类型：text, image, audio"),
		field.JSON("meta", map[string]interface{}{}).
			Optional().
			Comment("元数据，如：思考内容、工具调用等"),
		field.Int("sequence").
			NonNegative().
			Comment("消息序号"),
		field.Int("input_tokens").
			NonNegative().
			Default(0).
			Comment("输入token数"),
		field.Int("output_tokens").
			NonNegative().
			Default(0).
			Comment("输出token数"),
		field.Float("cost").
			Min(0).
			Default(0).
			Comment("费用"),
		field.String("status").
			NotEmpty().
			MaxLen(50).
			Default("success").
			Comment("状态：pending, success, error"),
		field.JSON("error_info", map[string]interface{}{}).
			Optional().
			Comment("错误信息"),
		field.String("finish_reason").
			Optional().
			MaxLen(50).
			Comment("结束原因：stop, length, content_filter"),
		field.Time("created_at").
			Default(time.Now).
			Comment("创建时间"),
		field.Time("deleted_at").
			Optional().
			Nillable().
			Comment("软删除时间"),
	}
}

func (Message) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("conversation", Conversation.Type).
			Ref("messages").
			Unique(),
	}
}

func (Message) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("id"),
		index.Fields("conversation_id", "sequence").
			Annotations(entsql.IndexWhere("deleted_at IS NULL")),
	}
}

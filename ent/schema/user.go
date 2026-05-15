package schema

import (
	"time"

	"ai-chat/internal/idgen"
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type User struct {
	ent.Schema
}

func (User) Fields() []ent.Field {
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
			Comment("用户名"),
		field.String("email").
			NotEmpty().
			MaxLen(255).
			Comment("邮箱"),
		field.String("password").
			NotEmpty().
			MaxLen(255).
			Sensitive().
			Comment("密码"),
		field.Int("age").
			Optional().
			NonNegative().
			Comment("年龄"),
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

func (User) Edges() []ent.Edge {
	return nil
}

func (User) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("email").
			Annotations(entsql.IndexWhere("deleted_at IS NULL")),
		index.Fields("id"),
	}
}

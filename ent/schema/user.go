package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"gin-demo/internal/idgen"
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
			Unique().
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
	}
}

func (User) Edges() []ent.Edge {
	return nil
}

func (User) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("email"),
		index.Fields("id"),
	}
}

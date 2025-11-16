package schema

import (
	"time"
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// User holds the schema definition for the User entity.
type User struct {
	ent.Schema
}

// Fields of the User.
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.String("username").
				Unique().
				NotEmpty(),
		field.String("password_hash").
				NotEmpty(),
		field.String("email").
				Optional().
				Nillable(),
		field.String("phone").
				Optional().
				Nillable(),
		field.Time("created_at").
				Default(time.Now).
				Immutable(),//创建后不可修改
		field.Time("update_time").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}
// Edges of the User.
func (User) Edges() []ent.Edge {
	return nil
}

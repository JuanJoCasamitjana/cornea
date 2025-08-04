package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Register holds the schema definition for the Register entity.
type Register struct {
	ent.Schema
}

// Fields of the Register.
func (Register) Fields() []ent.Field {
	return []ent.Field{
		field.String("name"),
		field.String("hash"),
		field.String("type"),
		field.Int("created_at").
			Immutable().
			DefaultFunc(func() int {
				return int(time.Now().Unix())
			}),
		field.Int("updated_at").
			DefaultFunc(func() int {
				return int(time.Now().Unix())
			}),
	}
}

// Edges of the Register.
func (Register) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("fields", RegisterField.Type),
		edge.From("file", File.Type).
			Ref("registers").
			Unique(),
	}
}

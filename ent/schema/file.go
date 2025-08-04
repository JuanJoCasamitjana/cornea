package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// File holds the schema definition for the File entity.
type File struct {
	ent.Schema
}

// Fields of the File.
func (File) Fields() []ent.Field {
	return []ent.Field{
		field.String("name"),
		field.String("hash"),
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

// Edges of the File.
func (File) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("registers", Register.Type),
	}
}

package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Field holds the schema definition for the Field entity.
type RegisterField struct {
	ent.Schema
}

// Fields of the Field.
func (RegisterField) Fields() []ent.Field {
	return []ent.Field{
		field.String("name"),
		field.String("type"),
		field.String("value"),
	}
}

// Edges of the Field.
func (RegisterField) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("register", Register.Type).
			Ref("fields").
			Unique(),
	}
}

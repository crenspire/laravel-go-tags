// Package migrations creates the tables that store tags and the models
// they're attached to.
package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// For returns the package's migrations, with the taggable_id column of the
// taggables table created as keyType ("int", "uuid", or "string").
func For(keyType string) []db.Migration {
	return []db.Migration{
		{Name: "2026_12_15_000001_create_tag_tables", Run: createTagTables(keyType)},
	}
}

func createTagTables(keyType string) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		err := schema.Create(ctx, "tags", func(table *schema.Blueprint) {
			table.ID()
			table.String("name")
			table.String("slug")
			table.String("type").Nullable()
			table.BigInteger("order_column").Default(0)
			table.Timestamps()
			table.Unique("name", "type")
			table.Index("slug")
			table.Index("type", "order_column")
		})
		if err != nil {
			return err
		}

		return schema.Create(ctx, "taggables", func(table *schema.Blueprint) {
			table.ForeignID("tag_id").Constrained().CascadeOnDelete()
			table.String("taggable_type")
			switch keyType {
			case "uuid":
				table.UUID("taggable_id")
			case "string":
				table.String("taggable_id")
			default:
				table.BigInteger("taggable_id")
			}
			table.Unique("tag_id", "taggable_type", "taggable_id")
			table.Index("taggable_id", "taggable_type")
		})
	}
}

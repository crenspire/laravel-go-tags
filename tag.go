package tags

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"
)

// Tag is a named tag, optionally of a type such as color, stored in the
// tags table.
type Tag struct {
	ID int64 `json:"id"`
	// Name is the tag as people write it, such as "Laravel Go".
	Name string `json:"name"`
	// Slug is the name as a URL slug, such as laravel-go.
	Slug string `json:"slug"`
	// Type groups tags, such as color or size, or is nil for a plain tag.
	Type *string `json:"type"`
	// OrderColumn sorts tags; new tags go last within their type.
	OrderColumn int64     `json:"order_column"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName returns tags.
func (Tag) TableName() string { return "tags" }

// Creating fills a new tag's slug from its name, and puts it after the
// other tags of its type.
func (t *Tag) Creating(ctx context.Context) error {
	if t.Slug == "" {
		t.Slug = str.Slug(t.Name)
	}
	if t.OrderColumn != 0 {
		return nil
	}
	last, err := model.Query[Tag]().WhereEq("type", t.Type).Max[*int64](ctx, "order_column")
	if err != nil {
		return err
	}
	if last != nil {
		t.OrderColumn = *last + 1
	} else {
		t.OrderColumn = 1
	}

	return nil
}

// TypeName returns the tag's type, or "" for a plain tag.
func (t Tag) TypeName() string {
	if t.Type == nil {
		return ""
	}

	return *t.Type
}

// typeValue returns the value of the type column for typ: nil for "".
func typeValue(typ string) *string {
	if typ == "" {
		return nil
	}

	return &typ
}

// FindOrCreate returns the tag named name, of type typ ("" for a plain tag),
// creating it when it doesn't exist:
//
//	tag, err := tags.FindOrCreate(ctx, "red", "color")
func FindOrCreate(ctx context.Context, name string, typ ...string) (Tag, error) {
	tag, _, err := model.FirstOrCreate[Tag](ctx,
		db.Values{"name": name, "type": typeValue(first(typ))},
		db.Values{},
	)

	return tag, err
}

// FindOrCreateMany returns the tags named names, of type typ, in the order
// of names, creating the ones that don't exist. Blank and repeated names are
// skipped.
func FindOrCreateMany(ctx context.Context, names []string, typ ...string) ([]Tag, error) {
	names = clean(names)
	found := make([]Tag, 0, len(names))
	for _, name := range names {
		tag, err := FindOrCreate(ctx, name, typ...)
		if err != nil {
			return nil, err
		}
		found = append(found, tag)
	}

	return found, nil
}

// Find returns the tag named name, of type typ ("" for a plain tag). It
// returns *db.NotFoundError, a 404, when there is none.
func Find(ctx context.Context, name string, typ ...string) (Tag, error) {
	return model.Query[Tag]().WhereEq("name", name).WhereEq("type", typeValue(first(typ))).First(ctx)
}

// FindBySlug returns the tag whose slug is slug, of type typ ("" for a plain
// tag). It returns *db.NotFoundError, a 404, when there is none.
func FindBySlug(ctx context.Context, slug string, typ ...string) (Tag, error) {
	return model.Query[Tag]().WhereEq("slug", slug).WhereEq("type", typeValue(first(typ))).
		OrderBy("order_column").First(ctx)
}

// All returns every tag, of every type, in order.
func All(ctx context.Context) ([]Tag, error) {
	return model.Query[Tag]().Scope(Ordered).Get(ctx)
}

// AllOfType returns the tags of type typ ("" for plain tags), in order.
func AllOfType(ctx context.Context, typ string) ([]Tag, error) {
	return model.Query[Tag]().Scope(OfType(typ)).Scope(Ordered).Get(ctx)
}

// Types returns the distinct types that tags have, sorted, leaving out plain
// tags.
func Types(ctx context.Context) ([]string, error) {
	return db.Table("tags").WhereNotNull("type").Distinct().OrderBy("type").Pluck[string](ctx, "type")
}

// Delete deletes the tags named names, of type typ, and detaches them from
// every model.
func Delete(ctx context.Context, names []string, typ ...string) (int64, error) {
	return model.Query[Tag]().WhereIn("name", clean(names)).WhereEq("type", typeValue(first(typ))).Delete(ctx)
}

// Ordered is a query scope that sorts tags by type, then order_column:
//
//	colors, err := model.Query[tags.Tag]().Scope(tags.OfType("color")).Scope(tags.Ordered).Get(ctx)
func Ordered(q *model.Builder[Tag]) *model.Builder[Tag] {
	return q.OrderBy("type").OrderBy("order_column").OrderBy("id")
}

// OfType is a query scope that keeps the tags of type typ ("" for plain
// tags).
func OfType(typ string) func(q *model.Builder[Tag]) *model.Builder[Tag] {
	return func(q *model.Builder[Tag]) *model.Builder[Tag] {
		return q.WhereEq("type", typeValue(typ))
	}
}

// Containing is a query scope that keeps the tags whose name contains text,
// ignoring case, for autocompletion.
func Containing(text string) func(q *model.Builder[Tag]) *model.Builder[Tag] {
	return func(q *model.Builder[Tag]) *model.Builder[Tag] {
		return q.WhereLike("name", "%"+text+"%", false)
	}
}

// SetOrder makes ids the order of their tags: the first gets order_column
// 1, the second 2, and so on. Other tags keep their order.
func SetOrder(ctx context.Context, ids ...int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		for i, id := range ids {
			if _, err := model.Query[Tag]().WhereEq("id", id).Update(ctx, db.Values{"order_column": i + 1}); err != nil {
				return err
			}
		}

		return nil
	})
}

// Swap exchanges the order of two tags.
func Swap(ctx context.Context, a, b *Tag) error {
	aOrder, bOrder := a.OrderColumn, b.OrderColumn

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, a, db.Values{"order_column": bOrder}); err != nil {
			return err
		}

		return model.Update(ctx, b, db.Values{"order_column": aOrder})
	})
}

func first(values []string) string {
	if len(values) == 0 {
		return ""
	}

	return values[0]
}

// clean returns names without blanks and repeats, in order.
func clean(names []string) []string {
	seen := make(map[string]bool, len(names))
	kept := make([]string, 0, len(names))
	for _, name := range names {
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		kept = append(kept, name)
	}

	return kept
}

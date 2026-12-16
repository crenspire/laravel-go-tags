package tags

import (
	"context"
	"reflect"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// taggable is the polymorphic reference to a tagged model: its morph name
// and primary key.
type taggable struct {
	typ string
	key any
}

func taggableOf[M any](m *M) taggable {
	return taggable{typ: model.MorphName[M](), key: model.Keys([]M{*m})[0]}
}

// links returns the query of m's rows in the taggables table.
func (t taggable) links() *db.Query {
	return db.Table("taggables").WhereEq("taggable_type", t.typ).WhereEq("taggable_id", t.key)
}

// Attach attaches the plain tags named names to m, creating the ones that
// don't exist. Tags m already has are left as they are:
//
//	err := tags.Attach(r, &post, "go", "laravel")
func Attach[M any](ctx context.Context, m *M, names ...string) error {
	return AttachOfType(ctx, m, "", names...)
}

// AttachOfType attaches the tags named names, of type typ, to m, creating
// the ones that don't exist:
//
//	err := tags.AttachOfType(r, &product, "color", "red", "blue")
func AttachOfType[M any](ctx context.Context, m *M, typ string, names ...string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		found, err := FindOrCreateMany(ctx, names, typ)
		if err != nil {
			return err
		}

		return attach(ctx, taggableOf(m), found)
	})
}

// AttachTags attaches tags you already have to m.
func AttachTags[M any](ctx context.Context, m *M, tags ...Tag) error {
	return attach(ctx, taggableOf(m), tags)
}

// Detach detaches the plain tags named names from m. The tags themselves
// stay, since other models may have them.
func Detach[M any](ctx context.Context, m *M, names ...string) error {
	return DetachOfType(ctx, m, "", names...)
}

// DetachOfType detaches the tags named names, of type typ, from m.
func DetachOfType[M any](ctx context.Context, m *M, typ string, names ...string) error {
	_, err := taggableOf(m).links().
		WhereIn("tag_id", model.Query[Tag]().WhereIn("name", clean(names)).WhereEq("type", typeValue(typ)).Select("id")).
		Delete(ctx)

	return err
}

// DetachTags detaches tags you already have from m.
func DetachTags[M any](ctx context.Context, m *M, tags ...Tag) error {
	_, err := taggableOf(m).links().WhereIn("tag_id", ids(tags)).Delete(ctx)

	return err
}

// DetachAll detaches every tag from m. The taggables table can't hold a
// foreign key to every model type, so call it when you delete a tagged
// model, for example from its Deleting hook:
//
//	func (p *Post) Deleting(ctx context.Context) error {
//		return tags.DetachAll(ctx, p)
//	}
func DetachAll[M any](ctx context.Context, m *M) error {
	_, err := taggableOf(m).links().Delete(ctx)

	return err
}

// Sync makes the plain tags named names the only tags m has, of any type.
// Calling it with no names detaches every tag.
func Sync[M any](ctx context.Context, m *M, names ...string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		found, err := FindOrCreateMany(ctx, names)
		if err != nil {
			return err
		}
		t := taggableOf(m)
		if _, err := t.links().WhereNotIn("tag_id", ids(found)).Delete(ctx); err != nil {
			return err
		}

		return attach(ctx, t, found)
	})
}

// SyncOfType makes the tags named names the only tags of type typ that m
// has. Tags of other types stay attached:
//
//	err := tags.SyncOfType(r, &product, "color", form.Colors...)
func SyncOfType[M any](ctx context.Context, m *M, typ string, names ...string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		found, err := FindOrCreateMany(ctx, names, typ)
		if err != nil {
			return err
		}
		t := taggableOf(m)
		ofType := model.Query[Tag]().WhereEq("type", typeValue(typ)).Select("id")
		if _, err := t.links().WhereIn("tag_id", ofType).WhereNotIn("tag_id", ids(found)).Delete(ctx); err != nil {
			return err
		}

		return attach(ctx, t, found)
	})
}

// TagsOf returns m's tags, of every type, in order.
func TagsOf[M any](ctx context.Context, m *M) ([]Tag, error) {
	return model.Query[Tag]().WhereIn("id", taggableOf(m).links().Select("tag_id")).Scope(Ordered).Get(ctx)
}

// TagsOfType returns m's tags of type typ ("" for plain tags), in order.
func TagsOfType[M any](ctx context.Context, m *M, typ string) ([]Tag, error) {
	return model.Query[Tag]().
		WhereIn("id", taggableOf(m).links().Select("tag_id")).
		Scope(OfType(typ)).
		Scope(Ordered).
		Get(ctx)
}

// Names returns the names of m's tags of type typ ("" or omitted for plain
// tags), in order.
func Names[M any](ctx context.Context, m *M, typ ...string) ([]string, error) {
	tags, err := TagsOfType(ctx, m, first(typ))
	if err != nil {
		return nil, err
	}
	names := make([]string, len(tags))
	for i, tag := range tags {
		names[i] = tag.Name
	}

	return names, nil
}

// HasTag reports whether m has the tag named name, of type typ ("" or
// omitted for a plain tag).
func HasTag[M any](ctx context.Context, m *M, name string, typ ...string) (bool, error) {
	return taggableOf(m).links().
		WhereIn("tag_id", model.Query[Tag]().WhereEq("name", name).WhereEq("type", typeValue(first(typ))).Select("id")).
		Exists(ctx)
}

func attach(ctx context.Context, t taggable, tags []Tag) error {
	if len(tags) == 0 {
		return nil
	}
	rows := make([]db.Values, len(tags))
	for i, tag := range tags {
		rows[i] = db.Values{"tag_id": tag.ID, "taggable_type": t.typ, "taggable_id": t.key}
	}
	_, err := db.Table("taggables").InsertOrIgnore(ctx, rows...)

	return err
}

func ids(tags []Tag) []int64 {
	keys := make([]int64, 0, len(tags))
	for _, tag := range tags {
		if !slices.Contains(keys, tag.ID) {
			keys = append(keys, tag.ID)
		}
	}

	return keys
}

// keyColumn returns the column of M's primary key.
func keyColumn[M any]() string {
	t := reflect.TypeFor[M]()
	key, err := model.KeyField(t)
	if err != nil {
		return "id"
	}
	for _, f := range db.Fields(t) {
		if slices.Equal(f.Index, key.Index) {
			return f.Column
		}
	}

	return "id"
}

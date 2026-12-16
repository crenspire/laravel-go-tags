package tags

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// WithAnyTags is a query scope that keeps the models with at least one of
// the plain tags named names:
//
//	posts, err := model.Query[models.Post]().Scope(tags.WithAnyTags[models.Post]("go", "rust")).Get(r)
//
// The scopes match on the model's primary key column.
func WithAnyTags[M any](names ...string) func(q *model.Builder[M]) *model.Builder[M] {
	return WithAnyTagsOfType[M]("", names...)
}

// WithAnyTagsOfType is WithAnyTags for the tags of type typ.
func WithAnyTagsOfType[M any](typ string, names ...string) func(q *model.Builder[M]) *model.Builder[M] {
	return func(q *model.Builder[M]) *model.Builder[M] {
		return q.WhereIn(keyColumn[M](), tagged[M](typ, clean(names)...))
	}
}

// WithAllTags is a query scope that keeps the models with every one of the
// plain tags named names. With no names it keeps every model.
func WithAllTags[M any](names ...string) func(q *model.Builder[M]) *model.Builder[M] {
	return WithAllTagsOfType[M]("", names...)
}

// WithAllTagsOfType is WithAllTags for the tags of type typ.
func WithAllTagsOfType[M any](typ string, names ...string) func(q *model.Builder[M]) *model.Builder[M] {
	return func(q *model.Builder[M]) *model.Builder[M] {
		for _, name := range clean(names) {
			q = q.WhereIn(keyColumn[M](), tagged[M](typ, name))
		}

		return q
	}
}

// WithoutTags is a query scope that keeps the models with none of the plain
// tags named names.
func WithoutTags[M any](names ...string) func(q *model.Builder[M]) *model.Builder[M] {
	return WithoutTagsOfType[M]("", names...)
}

// WithoutTagsOfType is WithoutTags for the tags of type typ.
func WithoutTagsOfType[M any](typ string, names ...string) func(q *model.Builder[M]) *model.Builder[M] {
	return func(q *model.Builder[M]) *model.Builder[M] {
		return q.WhereNotIn(keyColumn[M](), tagged[M](typ, clean(names)...))
	}
}

// WithTagsOfType is a query scope that keeps the models with at least one
// tag of any of types, whatever its name:
//
//	colored, err := model.Query[models.Product]().Scope(tags.WithTagsOfType[models.Product]("color")).Get(r)
func WithTagsOfType[M any](types ...string) func(q *model.Builder[M]) *model.Builder[M] {
	return func(q *model.Builder[M]) *model.Builder[M] {
		ofTypes := model.Query[Tag]().WhereIn("type", types).Select("id")
		links := db.Table("taggables").
			WhereEq("taggable_type", model.MorphName[M]()).
			WhereIn("tag_id", ofTypes).
			Select("taggable_id")

		return q.WhereIn(keyColumn[M](), links)
	}
}

// tagged returns the keys of the M models that have a tag of type typ named
// one of names.
func tagged[M any](typ string, names ...string) *db.Query {
	return db.Table("taggables").
		Join("tags", "tags.id", "=", "taggables.tag_id").
		WhereEq("taggables.taggable_type", model.MorphName[M]()).
		WhereEq("tags.type", typeValue(typ)).
		WhereIn("tags.name", names).
		Select("taggables.taggable_id")
}

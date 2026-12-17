# Tags

<!-- crenspire:header -->
[![Go Reference](https://pkg.go.dev/badge/github.com/crenspire/laravel-go-tags.svg)](https://pkg.go.dev/github.com/crenspire/laravel-go-tags) ![Laravel Go 0.4](https://img.shields.io/badge/Laravel%20Go-0.4-ff2d20) ![Go 1.27+](https://img.shields.io/badge/go-1.27%2B-00add8) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Also available for Laravel Rust: [crenspire/laravel-rust-tags](https://github.com/crenspire/laravel-rust-tags).

<!-- crenspire:docs -->
**Documentation:** [crenspire.github.io/laravel-go-tags](https://crenspire.github.io/laravel-go-tags/)

Tags for any [Laravel Go](https://laravel.com/go) model, in the spirit of `spatie/laravel-tags`.

> [!NOTE]
> Laravel Go is in beta (0.x). This package targets `go.laravel.com` v0.4 and may need changes when the framework releases breaking changes.

- [Installation](#installation)
- [Configuration](#configuration)
- [Tagging models](#tagging-models)
- [Tag types](#tag-types)
- [Reading tags](#reading-tags)
- [Query scopes](#query-scopes)
- [Loading tags with a relationship](#loading-tags-with-a-relationship)
- [Working with tags](#working-with-tags)
- [Deleting tagged models](#deleting-tagged-models)
- [Testing](#testing)
- [Roadmap](#roadmap)

## Installation

```shell
go get github.com/crenspire/laravel-go-tags
```

List the package in `bootstrap/app.go`:

```go
import "github.com/crenspire/laravel-go-tags"

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{tags.New()},
		// ...
	}
}
```

Then run your migrations. The package adds two tables:

- `tags`: `id`, `name`, `slug`, `type` (nullable), `order_column`, and timestamps, unique on `name` and `type`.
- `taggables`: `tag_id`, `taggable_type`, and `taggable_id`, the polymorphic join table.

```shell
laravel migrate
```

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `TAGS_KEY_TYPE` | `int` | Column type of `taggables.taggable_id`: `int`, `uuid`, or `string`. Set it before the first `migrate`. |

```go
tags.New(func(cfg *tags.Config) {
	cfg.KeyType = tags.KeyUUID
})
```

PostgreSQL won't compare a `bigint` with a `varchar`, so pick the type of your tagged models' IDs.

## Tagging models

Any model with an `ID` can be tagged; there's nothing to add to it. Tags are found by name, and the ones that don't exist yet are created:

```go
err := tags.Attach(r, &post, "go", "laravel")

err = tags.Detach(r, &post, "laravel")

// Make these the post's only tags.
err = tags.Sync(r, &post, form.Tags...)

// Tags you already have.
err = tags.AttachTags(r, &post, tag)
err = tags.DetachTags(r, &post, tag)
```

Attaching a tag twice keeps one link. Blank and repeated names are skipped. A tagged model's polymorphic type is its `model.MorphName`, so a post's tags never show up under the video with the same ID.

## Tag types

A tag may have a type that groups it, such as `color` or `size`. A typed tag is a different tag from the plain tag with the same name:

```go
err := tags.AttachOfType(r, &product, "color", "red", "blue")
err = tags.DetachOfType(r, &product, "color", "blue")

// Replaces the product's colors and leaves its other tags alone.
err = tags.SyncOfType(r, &product, "color", form.Colors...)

types, err := tags.Types(r) // ["color", "size"]
```

## Reading tags

```go
all, err := tags.TagsOf(r, &post)             // []tags.Tag of every type
colors, err := tags.TagsOfType(r, &product, "color")
names, err := tags.Names(r, &post)            // plain tags' names
names, err = tags.Names(r, &product, "color")

has, err := tags.HasTag(r, &post, "go")
has, err = tags.HasTag(r, &product, "red", "color")
```

Tags come back in their order (see [ordering](#working-with-tags)).

## Query scopes

```go
posts, err := model.Query[models.Post]().Scope(tags.WithAnyTags[models.Post]("go", "rust")).Get(r)
posts, err = model.Query[models.Post]().Scope(tags.WithAllTags[models.Post]("go", "rust")).Get(r)
posts, err = model.Query[models.Post]().Scope(tags.WithoutTags[models.Post]("draft")).Get(r)

red, err := model.Query[models.Product]().Scope(tags.WithAnyTagsOfType[models.Product]("color", "red")).Get(r)
colored, err := model.Query[models.Product]().Scope(tags.WithTagsOfType[models.Product]("color")).Get(r)
```

`WithAllTagsOfType` and `WithoutTagsOfType` work the same way. The scopes compare the model's primary key with `taggables.taggable_id`.

## Loading tags with a relationship

To eager load tags, declare the framework's `morph_to_many` relationship on the model with `tags.Tag` as its element type:

```go
type Post struct {
	model.Model

	ID    int64  `json:"id"`
	Title string `json:"title"`

	Tags []tags.Tag `json:"tags,omitzero" model:"morph_to_many,name=taggable"`
}
```

```go
posts, err := model.Query[models.Post]().With("tags").Get(r)
```

The relationship reads the same `taggables` table, so you may also use `Has("tags")`, `WithCount("tags")`, and the framework's `model.Sync(r, &post, "tags", ids)` with tag IDs.

## Working with tags

```go
tag, err := tags.FindOrCreate(r, "red", "color")
found, err := tags.FindOrCreateMany(r, []string{"s", "m", "l"}, "size")
tag, err = tags.Find(r, "red", "color")        // *db.NotFoundError (404) when missing
tag, err = tags.FindBySlug(r, "laravel-go")

all, err := tags.All(r)
sizes, err := tags.AllOfType(r, "size")
matches, err := model.Query[tags.Tag]().Scope(tags.Containing(q)).Scope(tags.Ordered).Limit(10).Get(r)

deleted, err := tags.Delete(r, []string{"obsolete"})
```

A new tag gets a slug from its name and goes last among the tags of its type (`order_column`). To reorder them, for example after a drag and drop:

```go
err := tags.SetOrder(r, form.TagIDs...)   // first ID gets 1, then 2, ...
err = tags.Swap(r, &first, &second)
```

## Deleting tagged models

The `taggables` table can't hold a foreign key to every model type, so detach a model's tags when you delete it, for example from its `Deleting` hook:

```go
func (p *Post) Deleting(ctx context.Context) error {
	return tags.DetachAll(ctx, p)
}
```

Deleting a tag removes its links automatically (`tag_id` cascades).

## Testing

```shell
go test ./...
```

The tests use an in-memory SQLite database, so they need no services.

## Roadmap

- Translatable tag names (a JSON `name` per locale), together with `crenspire/translatable`
- A `tags:clean` command that deletes tags no model uses
- Counting how many models use each tag

## More packages

This package is one of crenspire's community packages for Laravel Go. See them all at [github.com/crenspire](https://github.com/crenspire).

## License

MIT

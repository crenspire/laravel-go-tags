package tags_test

import (
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/model"

	"github.com/crenspire/laravel-go-tags"
)

func TestAttachingCreatesMissingTagsInOrder(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	post := create(t, ctx, Post{Title: "Hello"})

	must(t, tags.Attach(ctx, &post, "go", "laravel", "go", ""))
	must(t, tags.Attach(ctx, &post, "laravel", "web"))

	got, err := tags.Names(ctx, &post)
	names(t, got, err, "go", "laravel", "web")
	client.AssertDatabaseCount("tags", 3)
	client.AssertDatabaseCount("taggables", 3)
	client.AssertDatabaseHas("tags", db.Values{"name": "laravel", "slug": "laravel", "order_column": 2})
}

func TestTypesKeepTagsApart(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	post := create(t, ctx, Post{Title: "Hello"})

	must(t, tags.Attach(ctx, &post, "red"))
	must(t, tags.AttachOfType(ctx, &post, "color", "red", "blue"))

	got, err := tags.Names(ctx, &post)
	names(t, got, err, "red")
	got, err = tags.Names(ctx, &post, "color")
	names(t, got, err, "red", "blue")

	types, err := tags.Types(ctx)
	names(t, types, err, "color")

	red, err := tags.Find(ctx, "red", "color")
	must(t, err)
	if red.TypeName() != "color" || red.OrderColumn != 1 {
		t.Fatalf("got %+v", red)
	}

	has, err := tags.HasTag(ctx, &post, "blue", "color")
	must(t, err)
	if !has {
		t.Fatal("the post should have the blue color tag")
	}
	has, err = tags.HasTag(ctx, &post, "blue")
	must(t, err)
	if has {
		t.Fatal("the post shouldn't have a plain blue tag")
	}
}

func TestDetachingAndSyncing(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	post := create(t, ctx, Post{Title: "Hello"})
	must(t, tags.Attach(ctx, &post, "a", "b", "c"))
	must(t, tags.AttachOfType(ctx, &post, "color", "red", "blue"))

	must(t, tags.Detach(ctx, &post, "b"))
	got, err := tags.Names(ctx, &post)
	names(t, got, err, "a", "c")
	client.AssertDatabaseHas("tags", db.Values{"name": "b"})

	must(t, tags.SyncOfType(ctx, &post, "color", "green", "red"))
	got, err = tags.Names(ctx, &post, "color")
	names(t, got, err, "red", "green")
	has, err := tags.HasTag(ctx, &post, "blue", "color")
	must(t, err)
	if has {
		t.Fatal("syncing colors should detach blue")
	}
	got, err = tags.Names(ctx, &post)
	names(t, got, err, "a", "c")

	must(t, tags.Sync(ctx, &post, "z"))
	all, err := tags.TagsOf(ctx, &post)
	must(t, err)
	if len(all) != 1 || all[0].Name != "z" {
		t.Fatalf("got %+v, want only z", all)
	}

	must(t, tags.DetachAll(ctx, &post))
	client.AssertDatabaseCount("taggables", 0)
}

func TestTagsOfOneModelTypeDontLeakIntoAnother(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	post := create(t, ctx, Post{Title: "Same ID"})
	video := create(t, ctx, Video{ID: post.ID, Title: "Same ID"})

	must(t, tags.Attach(ctx, &post, "go"))

	got, err := tags.Names(ctx, &video)
	names(t, got, err)
	videos, err := model.Query[Video]().Scope(tags.WithAnyTags[Video]("go")).Get(ctx)
	ids(t, videos, err)
}

func TestQueryScopes(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	goOnly := create(t, ctx, Post{Title: "Go"})
	both := create(t, ctx, Post{Title: "Both"})
	none := create(t, ctx, Post{Title: "None"})
	colored := create(t, ctx, Post{Title: "Colored"})
	must(t, tags.Attach(ctx, &goOnly, "go"))
	must(t, tags.Attach(ctx, &both, "go", "rust"))
	must(t, tags.AttachOfType(ctx, &colored, "color", "go"))

	posts, err := model.Query[Post]().Scope(tags.WithAnyTags[Post]("go", "rust")).Get(ctx)
	ids(t, posts, err, goOnly.ID, both.ID)

	posts, err = model.Query[Post]().Scope(tags.WithAllTags[Post]("go", "rust")).Get(ctx)
	ids(t, posts, err, both.ID)

	posts, err = model.Query[Post]().Scope(tags.WithoutTags[Post]("rust")).Get(ctx)
	ids(t, posts, err, goOnly.ID, none.ID, colored.ID)

	posts, err = model.Query[Post]().Scope(tags.WithAnyTagsOfType[Post]("color", "go")).Get(ctx)
	ids(t, posts, err, colored.ID)

	posts, err = model.Query[Post]().Scope(tags.WithTagsOfType[Post]("color")).Get(ctx)
	ids(t, posts, err, colored.ID)
}

func TestTheRelationshipLoadsTags(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	post := create(t, ctx, Post{Title: "Hello"})
	must(t, tags.Attach(ctx, &post, "go", "laravel"))

	loaded, err := model.Query[Post]().With("tags").Find(ctx, post.ID)
	must(t, err)
	if len(loaded.Tags) != 2 {
		t.Fatalf("got %d tags, want 2", len(loaded.Tags))
	}
}

func TestOrderingTags(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	found, err := tags.FindOrCreateMany(ctx, []string{"small", "medium", "large"}, "size")
	must(t, err)

	must(t, tags.SetOrder(ctx, found[2].ID, found[0].ID, found[1].ID))
	sizes, err := tags.AllOfType(ctx, "size")
	must(t, err)
	got := make([]string, len(sizes))
	for i, size := range sizes {
		got[i] = size.Name
	}
	names(t, got, nil, "large", "small", "medium")

	must(t, tags.Swap(ctx, &sizes[0], &sizes[1]))
	sizes, err = tags.AllOfType(ctx, "size")
	must(t, err)
	if sizes[0].Name != "small" || sizes[1].Name != "large" {
		t.Fatalf("got %v and %v first", sizes[0].Name, sizes[1].Name)
	}

	matching, err := model.Query[tags.Tag]().Scope(tags.Containing("MED")).Get(ctx)
	must(t, err)
	if len(matching) != 1 || matching[0].Name != "medium" {
		t.Fatalf("got %+v", matching)
	}
}

func TestRegisterRejectsAnUnknownKeyType(t *testing.T) {
	_, err := laravel.New(laravel.Options{
		Drivers: []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{tags.New(func(cfg *tags.Config) {
			cfg.KeyType = "bigint"
		})},
	})
	if err == nil || !strings.Contains(err.Error(), "TAGS_KEY_TYPE") {
		t.Fatalf("got %v, want an error about TAGS_KEY_TYPE", err)
	}
}

package tags_test

import (
	"context"
	"slices"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"github.com/crenspire/laravel-go-tags"
)

// Post is a tagged test model that also declares the morph_to_many
// relationship, so tags load with With("tags").
type Post struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`

	Tags []tags.Tag `json:"tags,omitzero" model:"morph_to_many,name=taggable"`
}

// Video is another tagged test model, to check that tags of one model type
// never leak into another's.
type Video struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

func createTables(ctx context.Context) error {
	for _, table := range []string{"posts", "videos"} {
		err := schema.Create(ctx, table, func(table *schema.Blueprint) {
			table.ID()
			table.String("title")
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func newApp(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{tags.New()},
		Migrations: []db.Migration{
			{Name: "0001_01_01_000000_create_test_tables", Run: createTables},
		},
	}, with...)
}

func create[M any](t testing.TB, ctx context.Context, m M) M {
	t.Helper()

	if err := model.Create(ctx, &m); err != nil {
		t.Fatal(err)
	}

	return m
}

func must(t testing.TB, err error) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
}

func names(t testing.TB, got []string, err error, want ...string) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func ids[M any](t testing.TB, got []M, err error, want ...int64) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
	keys := make([]int64, len(got))
	for i, key := range model.Keys(got) {
		keys[i] = key.(int64)
	}
	slices.Sort(keys)
	slices.Sort(want)
	if !slices.Equal(keys, want) {
		t.Fatalf("got models %v, want %v", keys, want)
	}
}

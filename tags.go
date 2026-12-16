// Package tags adds tags to any Laravel Go model, in the spirit of
// spatie/laravel-tags.
//
// Tags live in one tags table and are attached to models through the
// polymorphic taggables table, so posts, videos, and products can share
// them. A tag may have a type, which groups tags such as colors or sizes:
//
//	tags.Attach(ctx, &post, "go", "laravel")
//	tags.AttachOfType(ctx, &product, "color", "red", "blue")
//
//	names, err := tags.Names(ctx, &post)
//	posts, err := model.Query[models.Post]().Scope(tags.WithAnyTags[models.Post]("go")).Get(ctx)
//
// Install it by listing it in laravel.Options.Packages:
//
//	Packages: []laravel.Package{tags.New()},
package tags

import (
	"context"
	"fmt"
	"slices"

	laravel "go.laravel.com"

	"github.com/crenspire/laravel-go-tags/migrations"
)

// Key types for the taggable_id column of the taggables table. Pick the one
// that matches the primary keys of the models you tag.
const (
	// KeyInt stores model keys in a big integer column, for int64 IDs.
	KeyInt = "int"
	// KeyUUID stores model keys in a UUID column, for uuid.UUID IDs.
	KeyUUID = "uuid"
	// KeyString stores model keys in a string column, for ULIDs and other
	// string IDs.
	KeyString = "string"
)

// Config is the package's settings.
type Config struct {
	// KeyType is the column type of taggable_id in the taggables table:
	// KeyInt, KeyUUID, or KeyString. TAGS_KEY_TYPE sets it, and it is KeyInt
	// unless set. Changing it after the migrations have run needs a
	// migration of your own.
	KeyType string
}

// Tags is the package. Install it with laravel.Options.Packages.
type Tags struct {
	configure []func(cfg *Config)
	cfg       Config
}

// New returns the package. Each configure function changes the settings that
// the package read from the environment:
//
//	tags.New(func(cfg *tags.Config) {
//		cfg.KeyType = tags.KeyUUID
//	})
func New(configure ...func(cfg *Config)) *Tags {
	return &Tags{configure: configure}
}

// Register installs the package in an application.
func (p *Tags) Register(app *laravel.Registrar) error {
	cfg := Config{
		KeyType: app.Env().String("TAGS_KEY_TYPE", KeyInt),
	}
	for _, change := range p.configure {
		change(&cfg)
	}

	if !slices.Contains([]string{KeyInt, KeyUUID, KeyString}, cfg.KeyType) {
		return fmt.Errorf(
			"tags: the key type %q isn't one of int, uuid, or string: set TAGS_KEY_TYPE to the type of your tagged models' IDs",
			cfg.KeyType,
		)
	}
	p.cfg = cfg

	app.Services(p)
	app.Migrations(migrations.For(cfg.KeyType)...)

	return nil
}

// Config returns the settings the package registered with.
func (p *Tags) Config() Config {
	return p.cfg
}

// From returns the Tags that ctx's application installed. It panics if the
// application didn't list the package in laravel.Options.Packages.
func From(ctx context.Context) *Tags {
	return laravel.ServicesOf[*Tags](ctx)
}

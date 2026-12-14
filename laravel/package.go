// Package laravel installs PHP's cache block directives in Laravel for Go.
package laravel

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/bowerbird-si/goblade-cache"
	bladeapp "github.com/bowerbird-si/goblade/laravel"
	framework "go.laravel.com"
	frameworkcache "go.laravel.com/cache"
	"go.laravel.com/date"
)

const (
	enabledEnv = "BLADE_CACHE_DIRECTIVE_ENABLED"
	ttlEnv     = "BLADE_CACHE_DIRECTIVE_TTL"
)

// BladeOption attaches PHP's @cache and @endcache to an existing Blade
// installation. Pass its validated result to bladeapp.Package.
func BladeOption(cfg cache.Config) (bladeapp.Option, error) {
	if cfg.Now == nil {
		cfg.Now = date.Now
	}
	opt, err := cache.Option(appStore{}, cfg)
	if err != nil {
		return nil, err
	}
	return bladeapp.WithExtensions(opt), nil
}

// Package installs Blade with PHP's cache directive pair. Pass nil to read
// BLADE_CACHE_DIRECTIVE_ENABLED and BLADE_CACHE_DIRECTIVE_TTL at startup, as
// in Package(nil, bladeapp.WithFS(views)). A nonnil cfg supplies all settings.
func Package(cfg *cache.Config, opts ...bladeapp.Option) framework.Package {
	p := registration{opts: slices.Clone(opts)}
	if cfg != nil {
		p.config, p.explicit = *cfg, true
	}
	return p
}

type registration struct {
	config   cache.Config
	explicit bool
	opts     []bladeapp.Option
}

func (p registration) Register(app *framework.Registrar) error {
	cfg := p.config
	if !p.explicit {
		cfg = cache.DefaultConfig()
		cfg.Enabled = app.Env().Bool(enabledEnv, cfg.Enabled)
		if raw, ok := app.Env().Lookup(ttlEnv); ok {
			seconds, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || seconds < 0 || seconds > int64(cache.MaxTTL/time.Second) {
				return fmt.Errorf("%w: %s: %w", cache.ErrConfig, ttlEnv, cache.ErrTTL)
			}
			cfg.DefaultTTL = time.Duration(seconds) * time.Second
		}
	}
	opt, err := BladeOption(cfg)
	if err != nil {
		return err
	}
	return bladeapp.Package(append(slices.Clone(p.opts), opt)...).Register(app)
}

type appStore struct{}

func (appStore) Get(ctx context.Context, key string) (string, bool, error) {
	repo, err := repository(ctx)
	if err != nil {
		return "", false, err
	}
	html, found, err := repo.Get[*string](ctx, key)
	if err != nil || !found || html == nil {
		return "", false, err
	}
	return *html, true, nil
}

func (appStore) Put(ctx context.Context, key, html string, ttl time.Duration) error {
	repo, err := repository(ctx)
	if err != nil {
		return err
	}
	if ttl > 0 && !utf8.ValidString(html) {
		return fmt.Errorf("cache entry is not valid UTF-8")
	}
	return repo.Put(ctx, key, html, ttl)
}

func repository(ctx context.Context) (repo *frameworkcache.Cache, err error) {
	// From panics outside an application scope. Limit recovery to that lookup.
	defer func() {
		if recover() != nil {
			err = fmt.Errorf("cache needs a Laravel application context")
		}
	}()
	return frameworkcache.From(ctx), nil
}

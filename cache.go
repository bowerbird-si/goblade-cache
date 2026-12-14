package cache

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"time"

	"github.com/bowerbird-si/goblade"
)

const (
	// MaxTTL is the maximum lifetime this port accepts for PHP's Cache::put.
	MaxTTL = 100 * 365 * 24 * time.Hour
	// DefaultMaxEntryBytes is the default size limit on a captured PHP-style cache chunk.
	DefaultMaxEntryBytes = 1 << 20
)

var (
	// ErrArguments identifies an invalid @cache argument count or a named argument.
	ErrArguments = errors.New("cache: expected a key and an optional positional TTL")
	// ErrKey identifies a @cache key that is neither a string nor an integer.
	ErrKey = errors.New("cache: expected a string or integer key")
	// ErrTTL identifies a TTL that PHP can coerce or that exceeds the port's range.
	ErrTTL = errors.New("cache: expected seconds or a date with a TTL of at most 100 years")
	// ErrStore identifies a failure in the counterpart to PHP's Cache::get or Cache::put.
	ErrStore = errors.New("cache: store operation failed")
	// ErrBudget identifies a stored or rendered chunk exceeding the byte limit.
	ErrBudget = errors.New("cache: chunk exceeds the output budget")
	// ErrConfig identifies invalid cache directive settings.
	ErrConfig = errors.New("cache: invalid configuration")
)

// Store is the subset of PHP's cache repository used by @cache. Methods must
// be safe for concurrent calls. A miss returns ("", false, nil); an empty
// chunk can be a hit. Put with zero TTL removes the key.
type Store interface {
	Get(ctx context.Context, key string) (html string, found bool, err error)
	Put(ctx context.Context, key, html string, ttl time.Duration) error
}

// Config holds the equivalents of PHP's blade-cache-directive settings and
// the port's limits. Start with DefaultConfig, then override fields as needed.
type Config struct {
	// Prefix namespaces every key via StorageKey. An empty prefix uses the store's key as supplied.
	Prefix string
	// DefaultTTL applies when the template omits the TTL. It must be whole seconds.
	DefaultTTL time.Duration
	// Enabled controls reads. False still renders each body and writes completed chunks.
	Enabled bool
	// MaxEntryBytes caps HTML on reads and writes. Zero uses DefaultMaxEntryBytes.
	MaxEntryBytes int
	// Now is sampled when converting a date on a miss. Nil uses the render's
	// application clock in the Laravel adapter, or time.Now in standalone GoBlade.
	Now func(context.Context) time.Time
}

// DefaultConfig returns PHP's one-hour TTL and enables reads. It also
// reserves the "blade:chunk:" prefix and applies DefaultMaxEntryBytes.
func DefaultConfig() Config {
	return Config{Prefix: "blade:chunk:", DefaultTTL: time.Hour, Enabled: true}
}

// StorageKey combines a non-empty namespace prefix with key using a length
// delimiter so distinct prefixes cannot collide on a shared store. An empty
// prefix returns key verbatim.
func StorageKey(prefix, key string) string {
	if prefix == "" {
		return key
	}
	return strconv.Itoa(len(prefix)) + ":" + prefix + ":" + key
}

func isNilStore(store Store) bool {
	if store == nil {
		return true
	}
	v := reflect.ValueOf(store)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return v.IsNil()
	}
	return false
}

// Option validates cfg and returns the GoBlade equivalent of registering
// PHP's BladeCacheDirectiveServiceProvider. Pass the result to goblade.New.
func Option(store Store, cfg Config) (goblade.Option, error) {
	if cfg.DefaultTTL < 0 || cfg.DefaultTTL > MaxTTL || cfg.DefaultTTL%time.Second != 0 {
		return nil, fmt.Errorf("%w: default TTL: %w", ErrConfig, ErrTTL)
	}
	if cfg.MaxEntryBytes < 0 {
		return nil, fmt.Errorf("%w: MaxEntryBytes must be nonnegative", ErrConfig)
	}
	if isNilStore(store) {
		return nil, fmt.Errorf("%w: %w: missing store", ErrConfig, ErrStore)
	}
	if cfg.MaxEntryBytes == 0 {
		cfg.MaxEntryBytes = DefaultMaxEntryBytes
	}
	if cfg.Now == nil {
		cfg.Now = func(context.Context) time.Time { return time.Now() }
	}

	d := directive{store: store, config: cfg}
	return goblade.WithLazyBlockDirective("cache", "endcache", d.render), nil
}

type directive struct {
	store  Store
	config Config
}

func (d directive) render(ctx *goblade.DirectiveContext, body goblade.RenderBody) (goblade.HTML, error) {
	var zero goblade.HTML
	if len(ctx.Args) < 1 || len(ctx.Args) > 2 || ctx.Args[0].Label != "" ||
		(len(ctx.Args) == 2 && ctx.Args[1].Label != "") {
		return zero, ErrArguments
	}
	key, err := cacheKey(ctx.Args[0].Value)
	if err != nil {
		return zero, err
	}
	if err := ctx.ChargeWork(len(key)); err != nil {
		return zero, err
	}
	key = StorageKey(d.config.Prefix, key)
	if d.config.Enabled {
		html, found, err := d.store.Get(ctx.Context, key)
		if err != nil {
			return zero, fmt.Errorf("%w: read: %w", ErrStore, err)
		}
		if found {
			if len(html) > d.config.MaxEntryBytes || len(html) > ctx.RemainingOutput() {
				return zero, ErrBudget
			}
			return goblade.TrustedHTML(html), nil
		}
	}

	html, err := body()
	if err != nil {
		return zero, err
	}
	if len(html.String()) > d.config.MaxEntryBytes {
		return zero, ErrBudget
	}
	ttl := d.config.DefaultTTL
	if len(ctx.Args) == 2 {
		if v := reflect.ValueOf(ctx.Args[1].Value); v.IsValid() && v.Kind() == reflect.String {
			if err := ctx.ChargeWork(v.Len()); err != nil {
				return zero, err
			}
		}
		ttl, err = resolveTTL(ctx.Args[1].Value, func() time.Time { return d.config.Now(ctx.Context) })
		if err != nil {
			return zero, err
		}
	}
	if err := ctx.Context.Err(); err != nil {
		return zero, err
	}
	if err := d.store.Put(ctx.Context, key, html.String(), ttl); err != nil {
		return zero, fmt.Errorf("%w: write: %w", ErrStore, err)
	}
	return html, nil
}

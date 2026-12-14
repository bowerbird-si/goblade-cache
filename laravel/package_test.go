package laravel_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/bowerbird-si/goblade-cache"
	fragment "github.com/bowerbird-si/goblade-cache/laravel"
	blade "github.com/bowerbird-si/goblade/laravel"
	framework "go.laravel.com"
	frameworkcache "go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
)

var views = fstest.MapFS{
	"view.blade.html": {Data: []byte("@cache('news')<b>{{ title }}</b>@endcache")},
	"date.blade.html": {Data: []byte("@cache('date', until)<b>{{ title }}</b>@endcache")},
	"zero.blade.html": {Data: []byte("@cache('news', 0)<b>{{ title }}</b>@endcache")},
}

func assertView(t *testing.T, ctx context.Context, view, title, want string, data map[string]any) {
	t.Helper()
	if data == nil {
		data = map[string]any{}
	}
	data["title"] = title
	if got, err := blade.Render(ctx, view, data); got != want || err != nil {
		t.Fatalf("%s rendered %q, %v; want %q", view, got, err, want)
	}
}

func TestLaravelPackage(t *testing.T) {
	client := laraveltest.New(t, framework.Options{
		Packages: []framework.Package{fragment.Package(nil, blade.WithFS(views))},
	}, laraveltest.Env(map[string]string{
		"APP_DEBUG": "false", "CACHE_STORE": "memory", "CACHE_PREFIX": "test:",
		"BLADE_CACHE_DIRECTIVE_TTL": "3",
	}))
	base := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	ctx := client.TravelTo(base).Context()
	assertView(t, ctx, "view", "first", "<b>first</b>", nil)
	assertView(t, ctx, "view", "second", "<b>first</b>", nil)
	key := cache.StorageKey(cache.DefaultConfig().Prefix, "news")
	if got, found, err := frameworkcache.Get[string](ctx, key); err != nil || !found || got != "<b>first</b>" {
		t.Fatalf("default store returned %q, %t, %v", got, found, err)
	}
	if raw, err := frameworkcache.From(ctx).Store().Get(ctx, "test:"+key); err != nil || raw == nil {
		t.Fatalf("missing backend-prefixed entry: %q, %v", raw, err)
	}
	ctx = client.TravelTo(base.Add(3 * time.Second)).Context()
	assertView(t, ctx, "view", "second", "<b>second</b>", nil)

	deadline := base.Add(4*time.Second + time.Millisecond)
	assertView(t, ctx, "date", "first", "<b>first</b>", map[string]any{"until": deadline})
	ctx = client.TravelTo(base.Add(4 * time.Second)).Context()
	assertView(t, ctx, "date", "second", "<b>first</b>", map[string]any{"until": deadline})
	ctx = client.TravelTo(base.Add(5 * time.Second)).Context()
	assertView(t, ctx, "date", "second", "<b>second</b>", map[string]any{"until": deadline})
}

func TestLaravelBladeOptionAndForeignValues(t *testing.T) {
	opt, err := fragment.BladeOption(cache.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	client := laraveltest.New(t, framework.Options{
		Packages: []framework.Package{blade.Package(blade.WithFS(views), opt)},
	}, laraveltest.Env(map[string]string{"APP_DEBUG": "false"}))
	ctx := client.Context()
	key := cache.StorageKey(cache.DefaultConfig().Prefix, "news")
	for _, value := range []any{42, true, []string{"wrong"}, map[string]string{"html": "<i>wrong</i>"}} {
		if err := frameworkcache.Put(ctx, key, value, time.Minute); err != nil {
			t.Fatal(err)
		}
		if got, err := blade.Render(ctx, "view", nil); got != "" || !errors.Is(err, cache.ErrStore) {
			t.Errorf("foreign value %v rendered %q, %v", value, got, err)
		}
	}
	if err := frameworkcache.Put(ctx, key, nil, time.Minute); err != nil {
		t.Fatal(err)
	}
	assertView(t, ctx, "view", "fresh", "<b>fresh</b>", nil)
}

func TestLaravelEnvironment(t *testing.T) {
	client := laraveltest.New(t, framework.Options{
		Packages: []framework.Package{fragment.Package(nil, blade.WithFS(views))},
	}, laraveltest.Env(map[string]string{"APP_DEBUG": "false", "BLADE_CACHE_DIRECTIVE_ENABLED": "off"}))
	ctx := client.Context()
	assertView(t, ctx, "view", "first", "<b>first</b>", nil)
	assertView(t, ctx, "view", "second", "<b>second</b>", nil)
	assertView(t, ctx, "zero", "forget", "<b>forget</b>", nil)
	if _, found, err := frameworkcache.Get[string](ctx, cache.StorageKey(cache.DefaultConfig().Prefix, "news")); err != nil || found {
		t.Fatalf("zero TTL left an entry: %t, %v", found, err)
	}
	for _, ttl := range []string{"-1", "4000000000", "999999999999999999999", "1 hour", "1.5"} {
		app, err := framework.New(framework.Options{
			Env:      config.NewEnv(map[string]string{"APP_ENV": "testing", "BLADE_CACHE_DIRECTIVE_TTL": ttl}),
			Packages: []framework.Package{fragment.Package(nil)},
		})
		if app != nil {
			_ = app.Close()
		}
		if !errors.Is(err, cache.ErrConfig) || !errors.Is(err, cache.ErrTTL) {
			t.Errorf("invalid default %q returned %v", ttl, err)
		}
	}
}

type failingStore struct {
	frameworkcache.Store
	cause error
}

func (s failingStore) Put(context.Context, string, []byte, time.Duration) error { return s.cause }

type registerStore struct{ store frameworkcache.Store }

func (p registerStore) Register(r *framework.Registrar) error {
	r.CacheStore("failing", p.store)
	return nil
}

func TestLaravelStoreFailure(t *testing.T) {
	cause := errors.New("backend write failed")
	client := laraveltest.New(t, framework.Options{
		Packages: []framework.Package{
			registerStore{failingStore{Store: frameworkcache.NewMemoryStore(), cause: cause}},
			fragment.Package(nil, blade.WithFS(views)),
		},
	}, laraveltest.Env(map[string]string{"APP_DEBUG": "false", "CACHE_STORE": "failing"}))
	got, err := blade.Render(client.Context(), "view", map[string]any{"title": "first"})
	if got != "" || !errors.Is(err, cache.ErrStore) || !errors.Is(err, cause) {
		t.Fatalf("got %q, %v; want store error", got, err)
	}
}

func TestLaravelMailChannels(t *testing.T) {
	mailViews := fstest.MapFS{
		"receipt.blade.html": {Data: []byte("@cache('receipt')<b>{{ body() }}</b>@endcache")},
	}
	client := laraveltest.New(t, framework.Options{
		Packages: []framework.Package{fragment.Package(nil, blade.WithFS(mailViews))},
	}, laraveltest.Env(map[string]string{"APP_DEBUG": "false"}))
	var calls int
	result, err := blade.RenderMail(client.Context(), mail.Message{}, "receipt", map[string]any{
		"body": func() string { calls++; return "receipt" },
	})
	if err != nil || calls != 1 || !strings.Contains(result.HTML, ">receipt</b>") ||
		!strings.Contains(result.Text, "<b>receipt</b>") {
		t.Fatalf("mail renders: HTML %q, text %q, body calls %d, error %v",
			result.HTML, result.Text, calls, err)
	}
}

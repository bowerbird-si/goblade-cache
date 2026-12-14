package cache_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-cache"
)

type recordingStore struct {
	cache.Store
	ops               []operation
	readErr, writeErr error
}

func (s *recordingStore) Get(ctx context.Context, key string) (string, bool, error) {
	s.ops = append(s.ops, operation{Fn: "get", Key: key})
	if s.readErr != nil {
		return "", false, s.readErr
	}
	return s.Store.Get(ctx, key)
}

func (s *recordingStore) Put(ctx context.Context, key, html string, ttl time.Duration) error {
	if ttl <= 0 {
		s.ops = append(s.ops, operation{Fn: "forget", Key: key})
	} else {
		s.ops = append(s.ops, operation{Fn: "put", Key: key, Seconds: int64(ttl / time.Second)})
	}
	if s.writeErr != nil {
		return s.writeErr
	}
	return s.Store.Put(ctx, key, html, ttl)
}

func engine(t testing.TB, store cache.Store, cfg cache.Config, options ...goblade.Option) *goblade.Engine {
	t.Helper()
	opt, err := cache.Option(store, cfg)
	if err != nil {
		t.Fatal(err)
	}
	return goblade.New(append(options, opt)...)
}

func assertRender(t testing.TB, e *goblade.Engine, src string, data map[string]any, want string) {
	t.Helper()
	got, err := e.RenderString(src, data)
	if err != nil || got != want {
		t.Fatalf("got %q, %v; want %q", got, err, want)
	}
}

func TestLazyCacheHit(t *testing.T) {
	s := &recordingStore{Store: new(cache.MemoryStore)}
	var bodyCalls, ttlCalls int
	e := engine(t, s, cache.DefaultConfig(),
		goblade.WithShare("body", func() string { bodyCalls++; return "<one>" }),
		goblade.WithShare("ttl", func() any {
			ttlCalls++
			if ttlCalls == 1 {
				return 60
			}
			return nil
		}),
	)
	const src = "x:@cache(8, ttl()){{ body() }}@endcache:y"
	assertRender(t, e, src, nil, "x:&lt;one&gt;:y")
	assertRender(t, e, src, nil, "x:&lt;one&gt;:y")
	if bodyCalls != 1 || ttlCalls != 2 {
		t.Fatalf("body calls %d, TTL expression calls %d", bodyCalls, ttlCalls)
	}
	want := []operation{{"get", cache.StorageKey(cache.DefaultConfig().Prefix, "8"), 0}, {"put", cache.StorageKey(cache.DefaultConfig().Prefix, "8"), 60}, {"get", cache.StorageKey(cache.DefaultConfig().Prefix, "8"), 0}}
	if !slices.Equal(s.ops, want) {
		t.Fatalf("operations %+v, want %+v", s.ops, want)
	}
}

func TestArgumentsAndCloser(t *testing.T) {
	s := &recordingStore{Store: new(cache.MemoryStore)}
	var called int
	e := engine(t, s, cache.DefaultConfig(), goblade.WithShare("body", func() int { called++; return called }))
	for _, tc := range []struct {
		args string
		want error
	}{
		{"", cache.ErrArguments}, {"'x', 4, 5", cache.ErrArguments}, {"null", cache.ErrKey},
		{"true", cache.ErrKey}, {"1.25", cache.ErrKey}, {"['x']", cache.ErrKey},
	} {
		src := "@cache(" + tc.args + "){{ body() }}@endcache"
		if _, err := e.RenderString(src, nil); !errors.Is(err, tc.want) {
			t.Errorf("%s returned %v, want %v", src, err, tc.want)
		}
	}
	if called != 0 || len(s.ops) != 0 {
		t.Fatalf("invalid opener touched the body (%d times) or store (%+v)", called, s.ops)
	}
	assertRender(t, e, "@cache('x')<b>ok</b>@endcache(body())", nil, "<b>ok</b>")
	if called != 0 {
		t.Fatalf("closer evaluated its arguments")
	}
	if _, err := e.RenderString("@cache('x')<b>ok</b>@endcache(", nil); !errors.Is(err, goblade.ErrSyntax) {
		t.Fatalf("unclosed closer returned %v", err)
	}
}

func TestNestedAndPrefixedKeys(t *testing.T) {
	store := new(cache.MemoryStore)
	cfg := cache.DefaultConfig()
	first := engine(t, store, cfg)
	cfg.Prefix = "tenant:other:"
	second := engine(t, store, cfg)
	const src = "@cache('outer')O{{ n }}<@cache('inner')I{{ n }}@endcache>@endcache"
	assertRender(t, first, src, map[string]any{"n": 1}, "O1<I1>")
	assertRender(t, first, src, map[string]any{"n": 2}, "O1<I1>")
	assertRender(t, second, src, map[string]any{"n": 2}, "O2<I2>")
	assertRender(t, first, "@cache('inner')<b>wrong</b>@endcache", nil, "I1")
}

func TestTTLExpiryAndDisabled(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	s := cache.NewMemoryStore(func() time.Time { return now })
	cfg := cache.DefaultConfig()
	cfg.Now = func(context.Context) time.Time { return now }
	e := engine(t, s, cfg)
	const src = "@cache('news', until){{ value }}@endcache"
	until := now.Add(time.Second + time.Microsecond)
	assertRender(t, e, src, map[string]any{"value": "first", "until": until}, "first")
	now = now.Add(time.Second)
	assertRender(t, e, src, map[string]any{"value": "second", "until": until}, "first")
	now = now.Add(time.Second)
	assertRender(t, e, src, map[string]any{"value": "second", "until": until}, "second")
	if _, found, err := s.Get(t.Context(), cfg.Prefix+"news"); err != nil || found {
		t.Fatalf("past date was stored: found %v, error %v", found, err)
	}
	assertRender(t, e, "@cache('news')<b>seed</b>@endcache", nil, "<b>seed</b>")
	cfg.Enabled = false
	disabled := engine(t, s, cfg)
	assertRender(t, disabled, "@cache('news')<b>fresh</b>@endcache", nil, "<b>fresh</b>")
	assertRender(t, e, "@cache('news')<b>seed</b>@endcache", nil, "<b>fresh</b>")
	assertRender(t, disabled, "@cache('news', 0)<b>drop</b>@endcache", nil, "<b>drop</b>")
	assertRender(t, e, "@cache('news')<b>seed</b>@endcache", nil, "<b>seed</b>")
}

func TestConfigValidation(t *testing.T) {
	for _, duration := range []time.Duration{-time.Second, time.Millisecond, cache.MaxTTL + time.Second} {
		cfg := cache.DefaultConfig()
		cfg.DefaultTTL = duration
		_, err := cache.Option(new(cache.MemoryStore), cfg)
		if !errors.Is(err, cache.ErrConfig) || !errors.Is(err, cache.ErrTTL) {
			t.Errorf("default TTL %v returned %v", duration, err)
		}
	}
	cfg := cache.DefaultConfig()
	cfg.MaxEntryBytes = -1
	if _, err := cache.Option(new(cache.MemoryStore), cfg); !errors.Is(err, cache.ErrConfig) {
		t.Errorf("negative limit returned %v", err)
	}
}

func TestStoreAndBodyErrors(t *testing.T) {
	cause := errors.New("backend unavailable")
	for _, read := range []bool{true, false} {
		s := &recordingStore{Store: new(cache.MemoryStore)}
		if read {
			s.readErr = cause
		} else {
			s.writeErr = cause
		}
		e := engine(t, s, cache.DefaultConfig())
		if got, err := e.RenderString("@cache('x')<b>text</b>@endcache", nil); got != "" || !errors.Is(err, cache.ErrStore) || !errors.Is(err, cause) {
			t.Errorf("read failure=%v: got %q, %v", read, got, err)
		}
	}
	s := &recordingStore{Store: new(cache.MemoryStore)}
	e := engine(t, s, cache.DefaultConfig(), goblade.WithShare("bad", func() (string, error) { return "", cause }))
	for range 2 {
		if _, err := e.RenderString("@cache('x'){{ bad() }}@endcache", nil); err == nil {
			t.Fatal("body failure was swallowed")
		}
	}
	want := []operation{{"get", cache.StorageKey(cache.DefaultConfig().Prefix, "x"), 0}, {"get", cache.StorageKey(cache.DefaultConfig().Prefix, "x"), 0}}
	if !slices.Equal(s.ops, want) {
		t.Fatalf("operations %+v, want %+v", s.ops, want)
	}
}

func TestOutputLimits(t *testing.T) {
	s := &recordingStore{Store: new(cache.MemoryStore)}
	cfg := cache.DefaultConfig()
	cfg.MaxEntryBytes = 4
	e := engine(t, s, cfg)
	if _, err := e.RenderString("@cache('x')<b>abcde</b>@endcache", nil); !errors.Is(err, cache.ErrBudget) {
		t.Fatalf("oversized miss returned %v", err)
	}
	if len(s.ops) != 1 || s.ops[0].Fn != "get" {
		t.Fatalf("oversized miss performed %+v", s.ops)
	}
	if err := s.Store.Put(t.Context(), cache.StorageKey(cfg.Prefix, "x"), "abcde", time.Hour); err != nil {
		t.Fatal(err)
	}
	if _, err := e.RenderString("@cache('x')!@endcache", nil); !errors.Is(err, cache.ErrBudget) {
		t.Fatalf("oversized hit returned %v", err)
	}
	cfg.MaxEntryBytes = 6
	budgeted := engine(t, s, cfg, goblade.MaxOutputBytes(5))
	if _, err := budgeted.RenderString("-@cache('x')!@endcache", nil); !errors.Is(err, cache.ErrBudget) {
		t.Fatalf("hit beyond remaining output returned %v", err)
	}
	assertRender(t, e, "@cache('border'){{ word }}@endcache", map[string]any{"word": "éé"}, "éé")
}

func TestConcurrentRenders(t *testing.T) {
	e := engine(t, new(cache.MemoryStore), cache.DefaultConfig())
	for i := range 24 {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			t.Parallel()
			for range 10 {
				assertRender(t, e, "@cache('shared')<b>same</b>@endcache", nil, "<b>same</b>")
				assertRender(t, e, "@cache(key){{ key }}@endcache", map[string]any{"key": i}, strconv.Itoa(i))
			}
		})
	}
}

func FuzzCacheRender(f *testing.F) {
	f.Add("news", "<one>", true)
	f.Add("", "", false)
	f.Add("", " ", true)
	f.Add("{{ / }}", "@endcache", true)
	f.Fuzz(func(t *testing.T, key, text string, preseed bool) {
		if len(key)+len(text) > 1024 {
			t.Skip()
		}
		cfg := cache.DefaultConfig()
		cfg.MaxEntryBytes = 8192
		s := new(cache.MemoryStore)
		calls := 0
		e := engine(t, s, cfg, goblade.WithShare("body", func() string { calls++; return text }))
		// GoBlade trims leading view whitespace. Anchor the fragment so
		// the check measures the bytes emitted by the directive itself.
		const src = "|@cache(key, ttl){{ body() }}@endcache"
		data := map[string]any{"key": key, "ttl": 60}
		if preseed {
			if err := s.Put(t.Context(), cache.StorageKey(cfg.Prefix, key), text, time.Hour); err != nil {
				t.Fatal(err)
			}
			data["ttl"] = nil
		}
		first, err := e.RenderString(src, data)
		if err != nil {
			t.Fatal(err)
		}
		if preseed && first != "|"+text {
			t.Fatalf("seeded hit got %q; want %q", first, "|"+text)
		}
		data["ttl"] = nil
		assertRender(t, e, src, data, first)
		if (preseed && calls != 0) || (!preseed && calls != 1) {
			t.Fatalf("preseed=%v, unexpected %d body calls", preseed, calls)
		}
	})
}

func TestGateRegressions(t *testing.T) {
	t.Run("prefix-isolation", func(t *testing.T) {
		shared := new(cache.MemoryStore)
		cfg1 := cache.DefaultConfig()
		cfg1.Prefix = "team:"
		cfg2 := cache.DefaultConfig()
		cfg2.Prefix = "team:eu:"
		e1 := engine(t, shared, cfg1)
		e2 := engine(t, shared, cfg2)
		assertRender(t, e1, "@cache('eu:news')<b>one</b>@endcache", nil, "<b>one</b>")
		assertRender(t, e2, "@cache('news')<b>two</b>@endcache", nil, "<b>two</b>")
		assertRender(t, e1, "@cache('eu:news')<b>stale</b>@endcache", nil, "<b>one</b>")
	})

	t.Run("memory-store-bounds-and-expiry-sweep", func(t *testing.T) {
		now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
		s := cache.NewMemoryStore(func() time.Time { return now })
		for i := range 1024 {
			if err := s.Put(t.Context(), fmt.Sprintf("k%d", i), "x", time.Second); err != nil {
				t.Fatal(err)
			}
			now = now.Add(2 * time.Second)
		}
		if got := s.Len(); got != 1 {
			t.Fatalf("expired entries retained: Len()=%d, want 1", got)
		}
		// Mixed TTLs: a live long-TTL entry ahead of an expired short-TTL entry.
		mixed := cache.NewMemoryStore(func() time.Time { return now })
		if err := mixed.Put(t.Context(), "long", "x", time.Hour); err != nil {
			t.Fatal(err)
		}
		if err := mixed.Put(t.Context(), "short", "y", time.Second); err != nil {
			t.Fatal(err)
		}
		now = now.Add(2 * time.Second)
		if err := mixed.Put(t.Context(), "fresh", "z", time.Hour); err != nil {
			t.Fatal(err)
		}
		if got := mixed.Len(); got != 2 {
			t.Fatalf("mixed-TTL expired entry retained: Len()=%d, want 2", got)
		}
		bounded := &cache.MemoryStore{MaxEntries: 2, MaxBytes: 100}
		for _, k := range []string{"a", "b", "c"} {
			if err := bounded.Put(t.Context(), k, "val", time.Hour); err != nil {
				t.Fatal(err)
			}
		}
		if got := bounded.Len(); got != 2 {
			t.Fatalf("MaxEntries not enforced: Len()=%d, want 2", got)
		}
		if _, found, _ := bounded.Get(t.Context(), "a"); found {
			t.Fatal("oldest entry 'a' should have been evicted")
		}
	})

	t.Run("metered-ttl-string", func(t *testing.T) {
		s := new(cache.MemoryStore)
		e := engine(t, s, cache.DefaultConfig(), goblade.MaxWork(512))
		ttl := strings.Repeat("0", 65536) + "1"
		if _, err := e.RenderString("@cache('k', ttl)<b>x</b>@endcache", map[string]any{"ttl": ttl}); !errors.Is(err, goblade.ErrLimit) {
			t.Fatalf("got %v, want goblade.ErrLimit", err)
		}
	})

	t.Run("typed-nil-store-rejected", func(t *testing.T) {
		var s *cache.MemoryStore
		if _, err := cache.Option(s, cache.DefaultConfig()); !errors.Is(err, cache.ErrConfig) || !errors.Is(err, cache.ErrStore) {
			t.Fatalf("got %v, want ErrConfig + ErrStore", err)
		}
	})

	t.Run("named-integer-ttl", func(t *testing.T) {
		type Seconds int
		s := new(cache.MemoryStore)
		e := engine(t, s, cache.DefaultConfig())
		assertRender(t, e, "@cache('named', ttl)<b>ok</b>@endcache", map[string]any{"ttl": Seconds(30)}, "<b>ok</b>")
		assertRender(t, e, "@cache('named', ttl)<b>miss</b>@endcache", map[string]any{"ttl": Seconds(30)}, "<b>ok</b>")
	})
}

package cache_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-cache"
)

type caseConfig struct {
	Enabled *bool
	TTL     *int64
}

type fixtureStep struct {
	At     int64
	Data   map[string]any
	Config caseConfig
}

type fixtureCase struct {
	ID          string
	Rust        string
	RustViews   map[string]string `json:"rust_views"`
	Store       string
	Seed        map[string]string
	SeedSeconds int64 `json:"seed_seconds"`
	Data        map[string]any
	Config      caseConfig
	Steps       []fixtureStep
}

type fixtureResult struct {
	ID    string
	Steps []json.RawMessage
}

type operation struct {
	Fn      string `json:"fn"`
	Key     string `json:"key"`
	Seconds int64  `json:"seconds,omitempty"`
}

type goResult struct {
	Out   string      `json:"out"`
	Error string      `json:"error,omitempty"`
	Ticks int         `json:"ticks"`
	Store []operation `json:"store,omitempty"`
}

type difference struct {
	Reason string          `json:"reason"`
	PHP    json.RawMessage `json:"php"`
	Go     goResult        `json:"go"`
}

func readJSON(t *testing.T, path string, out any) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(out); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

func TestConformance(t *testing.T) {
	var differences map[string]difference
	readJSON(t, "testdata/go-differences.json", &differences)
	seen := map[string]bool{}
	total := 0
	for _, group := range []string{"calls", "directives", "render"} {
		var inputs struct{ Cases []fixtureCase }
		var php struct{ Cases []fixtureResult }
		readJSON(t, filepath.Join("testdata/cases", group+".json"), &inputs)
		readJSON(t, filepath.Join("testdata/conformance", group+".json"), &php)
		if len(inputs.Cases) != len(php.Cases) {
			t.Fatalf("%s: input and result counts differ", group)
		}
		total += len(inputs.Cases)
		for index, input := range inputs.Cases {
			want := php.Cases[index]
			t.Run(group+"/"+input.ID, func(t *testing.T) {
				if input.ID == "" || input.ID != want.ID {
					t.Fatalf("case identifier %q differs from %q", input.ID, want.ID)
				}
				results := replay(t, group, input)
				if len(results) != len(want.Steps) {
					t.Fatalf("step counts differ: Go %d, PHP %d", len(results), len(want.Steps))
				}
				for i, got := range results {
					id := fmt.Sprintf("%s/%s/%d", group, input.ID, i)
					if seen[id] {
						t.Fatalf("duplicate step %s", id)
					}
					seen[id] = true
					if diff, ok := differences[id]; ok {
						if diff.Reason == "" || !equalJSON(diff.PHP, want.Steps[i]) {
							t.Errorf("%s: pinned PHP outcome changed: %s", id, want.Steps[i])
						}
						if !reflect.DeepEqual(got, diff.Go) {
							t.Errorf("%s (%s): Go got %+v, want %+v", id, diff.Reason, got, diff.Go)
						}
					} else if input.Store == "file" || input.Store == "database" {
						t.Errorf("%s: PHP %s case needs an explicit Go backend expectation", id, input.Store)
					} else {
						comparePHP(t, id, got, want.Steps[i])
					}
				}
			})
		}
	}
	if total != 88 {
		t.Errorf("replayed %d PHP fixtures, want 88", total)
	}
	for id := range differences {
		if !seen[id] {
			t.Errorf("unused difference %s", id)
		}
	}
}

func equalJSON(left, right json.RawMessage) bool {
	decode := func(raw json.RawMessage) (any, error) {
		var value any
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		err := dec.Decode(&value)
		return value, err
	}
	l, lerr := decode(left)
	r, rerr := decode(right)
	return lerr == nil && rerr == nil && reflect.DeepEqual(l, r)
}

func comparePHP(t *testing.T, id string, got goResult, raw json.RawMessage) {
	t.Helper()
	var want struct {
		Out      string
		Error    json.RawMessage
		Warnings []any
		Ticks    int
		Store    []struct {
			Fn      string
			Key     any
			Seconds int64
		}
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&want); err != nil {
		t.Fatal(err)
	}
	var store []operation
	for _, op := range want.Store {
		store = append(store, operation{Fn: op.Fn, Key: fmt.Sprint(op.Key), Seconds: op.Seconds})
	}
	if got.Out != want.Out || got.Ticks != want.Ticks || !reflect.DeepEqual(got.Store, store) || want.Error != nil || len(want.Warnings) != 0 || got.Error != "" {
		t.Errorf("%s: Go got %+v, PHP %s", id, got, raw)
	}
}

func replay(t *testing.T, group string, input fixtureCase) []goResult {
	t.Helper()
	src := goTemplate(input)
	views := maps.Clone(input.RustViews)
	if views == nil {
		views = map[string]string{}
	}
	views["view"] = src
	steps := input.Steps
	if len(steps) == 0 {
		steps = []fixtureStep{{}}
	}
	base := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	now := base
	cfg := cache.DefaultConfig()
	cfg.Now = func(_ context.Context) time.Time { return now }
	store := &recordingStore{Store: cache.NewMemoryStore(func() time.Time { return now })}
	for key, html := range input.Seed {
		seconds := input.SeedSeconds
		if seconds == 0 {
			seconds = 3600
		}
		if err := store.Store.Put(t.Context(), cache.StorageKey(cfg.Prefix, key), html, time.Duration(seconds)*time.Second); err != nil {
			t.Fatal(err)
		}
	}
	var ticks int
	var results []goResult
	for _, step := range steps {
		now = base.Add(time.Duration(step.At) * time.Second)
		cfg.Enabled, cfg.DefaultTTL = true, time.Hour
		for _, overrides := range []caseConfig{input.Config, step.Config} {
			if overrides.Enabled != nil {
				cfg.Enabled = *overrides.Enabled
			}
			if overrides.TTL != nil {
				cfg.DefaultTTL = time.Duration(*overrides.TTL) * time.Second
			}
		}
		opt, err := cache.Option(store, cfg)
		if err != nil {
			t.Fatal(err)
		}
		engine := goblade.New(opt, goblade.WithLoader(goblade.MemoryLoader(views)), goblade.WithClock(func() time.Time { return now }),
			goblade.WithShare("tick", func() int { ticks++; return ticks }),
			goblade.WithShare("fail_render", func(msg string) (string, error) { return "", errors.New(msg) }),
		)
		data := map[string]any{}
		for _, bindings := range []map[string]any{input.Data, step.Data} {
			for k, value := range bindings {
				data[k] = fixtureValue(t, value)
			}
		}
		switch input.ID {
		case "ttl-interval":
			data["interval"] = 3 * time.Second
		case "ttl-over-100-years":
			// A GoBlade integer literal uses native int. Use a typed value
			// so 32-bit Go reaches the directive's portable TTL check.
			data["ttl"] = int64(4_000_000_000)
		}
		store.ops = nil
		out, err := engine.Render("view", data)
		got := goResult{Out: out, Ticks: ticks, Error: renderError(t, err)}
		if group == "calls" || input.ID == "break-inside-body" || input.ID == "continue-inside-body" {
			got.Store = store.ops
			prefix := cache.StorageKey(cfg.Prefix, "")
			for i := range got.Store {
				if !strings.HasPrefix(got.Store[i].Key, prefix) {
					t.Fatalf("unprefixed operation %+v", got.Store[i])
				}
				got.Store[i].Key = strings.TrimPrefix(got.Store[i].Key, prefix)
			}
		}
		results = append(results, got)
	}
	return results
}

func fixtureValue(t *testing.T, value any) any {
	switch v := value.(type) {
	case json.Number:
		if i, err := v.Int64(); err == nil {
			return i
		}
		f, err := v.Float64()
		if err != nil {
			t.Fatal(err)
		}
		return f
	case []any:
		for i, item := range v {
			v[i] = fixtureValue(t, item)
		}
	case map[string]any:
		for k, item := range v {
			v[k] = fixtureValue(t, item)
		}
	}
	return value
}

func goTemplate(input fixtureCase) string {
	switch input.ID {
	case "ttl-over-100-years":
		return strings.Replace(input.Rust, "4000000000", "ttl", 1)
	case "ttl-interval":
		return "@cache('g', interval)\n    n={{ n }}\n@endcache\n"
	case "file-hit-within-ttl":
		return "@cache('g', 60)\n    n={{ n }}\n@endcache\n"
	case "file-expiry-at-one-second":
		return "@cache('g', 1)\n    n={{ n }}\n@endcache\n"
	}
	return strings.NewReplacer(
		"now().add_seconds(3).add_milliseconds(200)", "carbon.addSeconds(carbon.now(), 3.2)",
		"now().add_seconds(3)", "carbon.addSeconds(carbon.now(), 3)",
		"now().add_microseconds(100)", "carbon.addSeconds(carbon.now(), 0.0001)",
		"now().sub_second()", "carbon.subSeconds(carbon.now(), 1)",
		"None", "null",
		"'k' + tick().to_string()", "php.sprintf('%s%d', 'k', tick())",
		"'item_' + item.to_string()", "php.sprintf('item_%d', item)",
		"'k' + i.to_string()", "php.sprintf('k%d', i)",
		"'user_profile_' + user.id.to_string()", "php.sprintf('user_profile_%d', user.id)",
		"'user_' + str::ucfirst(k)", "'user_' + str.ucfirst(k)",
	).Replace(input.Rust)
}

func renderError(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		return ""
	}
	for _, kind := range []error{cache.ErrArguments, cache.ErrKey, cache.ErrTTL, goblade.ErrSyntax, goblade.ErrRender} {
		if errors.Is(err, kind) {
			return kind.Error()
		}
	}
	t.Fatalf("unclassified render error: %v", err)
	return ""
}

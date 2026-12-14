package cache

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/bowerbird-si/laravel-go-format/carbon"
)

func TestTTLValues(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		value any
		ttl   time.Duration
	}{
		{0, 0}, {-1.9, 0}, {"-1", 0}, {2.9, 2 * time.Second}, {"  6e1\t", time.Minute},
		{"+9.99", 9 * time.Second}, {int64(MaxTTL / time.Second), MaxTTL},
		{float64(MaxTTL/time.Second) + 0.9, MaxTTL}, {now.Add(-time.Nanosecond), 0},
		{now, 0}, {now.Add(time.Nanosecond), time.Second},
		{now.Add(time.Second), time.Second}, {now.Add(time.Second + time.Nanosecond), 2 * time.Second},
		{carbon.FromTime(now.Add(3*time.Second + 200*time.Millisecond)), 4 * time.Second},
		{now.Add(MaxTTL), MaxTTL},
	} {
		got, err := resolveTTL(tc.value, func() time.Time { return now })
		if err != nil || got != tc.ttl {
			t.Errorf("%v (%T): TTL %v, %v; want %v", tc.value, tc.value, got, err, tc.ttl)
		}
	}
	for _, value := range []any{
		nil, true, false, "1 hour", "0x10", "1_000", "1e1000", "\u00a01", []int{1},
		(*carbon.DateTime)(nil), math.NaN(), math.Inf(-1), math.Inf(1),
		"9223372036854775808", "-99999999999999999999", uint64(math.MaxUint64),
		now.Add(MaxTTL + time.Nanosecond), int64(MaxTTL/time.Second) + 1,
	} {
		if _, err := resolveTTL(value, func() time.Time { return now }); !errors.Is(err, ErrTTL) {
			t.Errorf("%v (%T): %v, want ErrTTL", value, value, err)
		}
	}
}

func FuzzCacheKeyAndTTL(f *testing.F) {
	f.Add("page:1", "3e2", int64(-12), 2.9)
	f.Add("", "1 hour", int64(math.MaxInt64), math.Inf(1))
	f.Fuzz(func(t *testing.T, key, ttl string, integer int64, floating float64) {
		if value, err := cacheKey(key); err != nil || value != key {
			t.Fatalf("string key changed to %q, %v", value, err)
		}
		if _, err := cacheKey(integer); err != nil {
			t.Fatal(err)
		}
		if _, err := cacheKey(floating); !errors.Is(err, ErrKey) {
			t.Fatalf("float key returned %v", err)
		}
		for _, value := range []any{ttl, integer, floating} {
			got, err := resolveTTL(value, func() time.Time { panic("numeric coercion should not use the clock") })
			if err == nil && (got < 0 || got > MaxTTL || got%time.Second != 0) {
				t.Fatalf("invalid TTL %s for %v", got, value)
			}
			if err != nil && !errors.Is(err, ErrTTL) {
				t.Fatal(err)
			}
		}
	})
}

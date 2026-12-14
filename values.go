package cache

import (
	"fmt"
	"math"
	"reflect"
	"strconv"
	"time"

	format "github.com/bowerbird-si/laravel-go-format"
)

// Key values may be literals or named integer and string types supplied by Go.
func cacheKey(value any) (string, error) {
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.String:
		return v.String(), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(v.Uint(), 10), nil
	default:
		return "", fmt.Errorf("%w, got %T", ErrKey, value)
	}
}

func resolveTTL(value any, now func() time.Time) (time.Duration, error) {
	switch value := value.(type) {
	case int:
		return seconds(int64(value))
	case int8:
		return seconds(int64(value))
	case int16:
		return seconds(int64(value))
	case int32:
		return seconds(int64(value))
	case int64:
		return seconds(value)
	case uint:
		return unsignedSeconds(uint64(value))
	case uint8:
		return seconds(int64(value))
	case uint16:
		return seconds(int64(value))
	case uint32:
		return seconds(int64(value))
	case uint64:
		return unsignedSeconds(value)
	case float64:
		return floatSeconds(value)
	case float32:
		return floatSeconds(float64(value))
	case string:
		number, ok := format.FromNumericString(value)
		if !ok {
			return 0, ErrTTL
		}
		if number.IsInt() {
			return seconds(number.Int64())
		}
		return floatSeconds(number.Float64())
	case time.Time:
		return dateTTL(value, now())
	case interface{ Time() time.Time }:
		v := reflect.ValueOf(value)
		if v.Kind() == reflect.Pointer && v.IsNil() {
			return 0, ErrTTL
		}
		return dateTTL(value.Time(), now())
	default:
		return 0, fmt.Errorf("%w, got %T", ErrTTL, value)
	}
}

func seconds(count int64) (time.Duration, error) {
	if count > int64(MaxTTL/time.Second) {
		return 0, ErrTTL
	}
	return time.Duration(max(0, count)) * time.Second, nil
}

func unsignedSeconds(count uint64) (time.Duration, error) {
	if count > uint64(MaxTTL/time.Second) {
		return 0, ErrTTL
	}
	return time.Duration(count) * time.Second, nil
}

func floatSeconds(number float64) (time.Duration, error) {
	const limit = 1 << 63
	if math.IsNaN(number) || number >= limit || number < -limit {
		return 0, ErrTTL
	}
	return seconds(int64(number))
}

func dateTTL(date, now time.Time) (time.Duration, error) {
	delta := date.Sub(now)
	switch {
	case delta <= 0:
		return 0, nil
	case delta > MaxTTL:
		return 0, ErrTTL
	default:
		return ((delta + time.Second - 1) / time.Second) * time.Second, nil
	}
}

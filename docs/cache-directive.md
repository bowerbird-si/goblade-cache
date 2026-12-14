# The cache directive

Use `@cache(key, ttl)` to cache a GoBlade HTML block. The opener evaluates a string or integer key and an optional expiry value on each render.

```blade
@cache('news:v1', 60)<b>{{ title }}</b>@endcache
```

The directive checks arity and key type before reading or evaluating the body.
An integer and its decimal string share the same entry. Strings are used
verbatim after the configured prefix. On a hit, the stored HTML is emitted
without evaluating the body or converting the TTL. GoBlade still evaluates both
opener expressions, including helper calls, before invoking the directive.

On a miss, the directive captures the body under the engine's render limits,
validates the entry size, resolves the TTL and writes the chunk. A body or store
error fails the render. With `Enabled = false` the directive skips reads and
continues to write. A subsequent enabled render can use those writes.

| TTL value | Behavior on a miss |
| --- | --- |
| Omitted | Use `Config.DefaultTTL`, one hour in `DefaultConfig()` |
| Integer seconds | Use the given duration |
| Float or PHP numeric string | Truncate toward zero to whole seconds |
| `time.Time` or Carbon date | Round the positive time remaining up to whole seconds, using the clock at write time |
| Zero, a negative number or a past date | Delete the key and return the rendered body |
| Null, boolean, interval or other unsupported value | Return `ErrTTL` |
| Resolved duration above 100 years | Return `ErrTTL` |

For a template-created Carbon date, use an expression such as
`carbon.addSeconds(carbon.now(), 90)`. Pass an application-clock `time.Time`
in the view data when you control that clock separately from GoBlade.

## Block boundaries

GoBlade recognizes the directive names in either case. Leave a word boundary
before a marker. `@@cache` escapes it, and `@verbatim` and Blade comments keep
markers from running. Balanced arguments on `@endcache` are consumed without
evaluation. Leave them off in new templates.

Nested blocks have independent keys and lifetimes. An outer hit skips all
inner lookups. A cached outer chunk retains its inner HTML until the outer
entry expires. Includes and escaping run on misses. Pushes and other side
effects inside the block run only when its body runs.

Move `@parent` and any `@break` or `@continue` that targets a surrounding loop
outside the block. The GoBlade callback cannot inspect deferred parent state or
interruptions. A miss can store a partial result, and a hit skips the control
transfer. Use the directive in HTML views with ordinary text or HTML content.

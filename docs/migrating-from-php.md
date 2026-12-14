# Migrating from PHP

Keep the same block markers when moving a PHP Blade view to GoBlade. Update argument expressions, cache configuration and keys for the Go application.

| PHP Blade | GoBlade |
| --- | --- |
| `@cache('sidebar', 300)` | `@cache('sidebar', 300)` |
| `@cache($key)` | `@cache(key)` |
| `@cache("item_{$item}", 60)` | `@cache(php.sprintf('item_%d', item), 60)` |
| `@cache('news', now()->addSeconds(3))` | `@cache('news', carbon.addSeconds(carbon.now(), 3))` |

- A hit takes one read. Store errors fail the render.
- Pass one or two positional arguments. Use a string or integer key. PHP's
  coercion of other key types is rejected before the body runs.
- A TTL must resolve to seconds or an absolute date. Replace `null`, booleans,
  nonnumeric strings and intervals. TTLs above 100 years cause an error.
- Marker names are case-insensitive. GoBlade reports a syntax error for
  unmatched markers and consumes balanced closing arguments.
- Each nested block keeps its own key and TTL. Keep `@parent` and control
  transfers that leave the block outside it. PHP can leave a buffer open on
  such a transfer. In GoBlade a miss can cache partial HTML and a hit can
  skip the transfer.
- Use HTML views. GoBlade's lazy callback has no channel signal, so a cache
  block in a shared Markdown mail template can serve HTML to the text channel.
- Register the Go package explicitly and configure it at application startup.
  Go apps use neither Composer discovery, facade aliases nor vendor publishing.
  Rebuild the engine to change the configuration. Laravel for Go parses
  `Enabled` as a boolean and the default TTL as whole seconds.
- Chunks use the application cache's driver and prefix, plus the directive
  prefix. PHP file-driver fixtures use Go memory storage in the replay. Foreign
  non-string values in the Laravel cache cause an error, and null is a miss.

The [parity matrix](../parity.toml) links each ability to its evidence.

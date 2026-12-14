# Security

A cached chunk becomes trusted HTML on a hit. Protect the cache namespace and use keys that distinguish every request context that changes a fragment.

- Use separate application or tenant prefixes when sharing a store. Reserve
  each chunk namespace for writers you trust.
- Include authorization scope, user identity when relevant, tenant, locale and
  content revision in your key. Perform permission checks before the block.
- Keep CSRF tokens, per-response nonces, and other request-specific state
  outside cached HTML. Keep the same escaping you use in uncached views.
- Use short lifetimes where stale markup would expose old state. Bump a key's
  version or invalidate it when you change the trust or escaping rules.
- Keep HTML blocks out of shared mail templates and plain-text views.
- Bound the number and length of keys derived from user input and set an
  output budget appropriate to the view. Choose a cache backend with
  capacity limits if the key space can grow.

`MaxEntryBytes` defaults to 1 MiB and applies to hits and misses. GoBlade also
applies its own render limits. The byte cap applies to rendered HTML after
capture or lookup, so the backend still needs its own limits for stored values
and network replies.

See the [threat model](../design/threat-model.md) and
[private reporting policy](../SECURITY.md).

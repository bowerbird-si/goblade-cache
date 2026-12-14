# Cache stores

Use a process-local store for standalone GoBlade, or use Laravel for Go's default store to share cached chunks with other application processes.

## Standalone

`new(cache.MemoryStore)` creates an empty bounded store (defaulting to
`DefaultMaxMemoryEntries` = 1,024 entries and `DefaultMaxMemoryBytes` = 16 MiB).
Use `cache.NewMemoryStore(now)` to set its clock during tests. Expired entries
are reclaimed on lookup and write, and oldest entries are evicted when a limit
is reached.

Implement `cache.Store` to connect another backend. Return `found = true` for
a stored empty string. `Put` replaces the entry and sets a fresh TTL. A zero TTL
removes the key. Use the context's cancellation and deadline for store I/O, and
allow concurrent calls. Multiple requests can miss the same key and render at
the same time. The last successful write supplies the next hit.

## Laravel for Go

The adapter uses the application's default cache repository and honors its
driver and prefix. Its keys also include `Config.Prefix` via `cache.StorageKey`
(length-delimited so distinct prefixes cannot collide). Chunks use the
repository's JSON string encoding and must be valid UTF-8. A JSON null entry
is a miss, and other non-string entries cause `ErrStore`.

The same repository calls apply to built-in and custom Laravel for Go stores.
The PHP file and database fixture cases are replayed against `MemoryStore` with
pinned PHP expectations.

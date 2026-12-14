# Cache stores

Use a process-local store for standalone GoBlade, or use Laravel for Go's default store to share cached chunks with other application processes.

## Standalone

`new(cache.MemoryStore)` creates an empty store. Use `cache.NewMemoryStore(now)`
to set its clock during tests. Reads delete expired entries. Choose a bounded
set of keys if the store lives for the lifetime of your process because keys
that are never read again stay in memory.

Implement `cache.Store` to connect another backend. Return `found = true` for
a stored empty string. `Put` replaces the entry and sets a fresh TTL. A zero TTL
removes the key. Use the context's cancellation and deadline for store I/O, and
allow concurrent calls. Multiple requests can miss the same key and render at
the same time. The last successful write supplies the next hit.

## Laravel for Go

The adapter uses the application's default cache repository and honors its
driver and prefix. Its keys also include `Config.Prefix`. Chunks use the
repository's JSON string encoding and must be valid UTF-8. A JSON null entry
is a miss, and other non-string entries cause `ErrStore`.

The same repository calls apply to built-in and custom Laravel for Go stores.
The PHP file driver has no corresponding built-in driver. The PHP file cases
are replayed against the Go memory store.

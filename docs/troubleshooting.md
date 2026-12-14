# Troubleshooting

Use Go's errors.Is with the cache and GoBlade error values to distinguish invalid arguments, invalid settings, render limits and backend failures.

| Error or symptom | What to check |
| --- | --- |
| `cache.ErrArguments` | Use a key and at most one positional TTL. |
| `cache.ErrKey` | Convert the key to a string or integer before rendering. |
| `cache.ErrTTL` | Pass seconds or a date. An omitted argument uses the configured default. |
| `cache.ErrConfig` | Check the default TTL range, whole-second precision and nonnegative byte limit. |
| `cache.ErrStore` | Check the render context, driver, and values under the namespace. Inspect the error cause for store failures. |
| `cache.ErrBudget` | Reduce the fragment, or adjust the chunk limit or the GoBlade output limit for stored hits. |
| `goblade.ErrLimit` | Check the engine's work, depth and output limits on a miss. |
| `goblade.ErrSyntax` | Pair both markers and leave a word boundary before each. |
| Old content after a deploy | Change the key version or invalidate the old entry. |
| Body side effects run only on some requests | Move side effects outside the cached block. |
| Different HTML or text while rendering mail | Move the cache directive out of the shared template. |

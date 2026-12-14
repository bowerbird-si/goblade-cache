# Cookbook

Give cached fragments keys that describe the data they read. Use nested blocks when the inner fragment needs a separate lifetime or appears in multiple views.

## Localize a cached heading

```blade
@cache('news:v1:' + locale, 60)<b>{{ title }}</b>@endcache
```

Include the content version, locale and any other data that changes the chunk.
Change the version when a template or its dependencies change.

## Cache nested content

```blade
@cache('outer')O{{ n }}<@cache('inner')I{{ n }}@endcache>@endcache
```

With `n = 1`, this renders `O1<I1>`. Both keys are written. Rendering the
same view with `n = 2` returns the first chunk until the outer entry expires.

## Remove an existing entry

```blade
@cache('news', 0)<b>{{ title }}</b>@endcache
```

This deletes the entry when the block runs on a miss. A hit skips TTL
conversion. If you need deletion regardless of hit status, call your store
directly or render through an engine built with `Enabled = false`.

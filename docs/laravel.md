# Laravel for Go

Install the cache directives alongside your GoBlade views. The adapter uses the render context to find Laravel for Go's default cache repository.

```go
import (
    fragment "github.com/bowerbird-si/goblade-cache/laravel"
    blade "github.com/bowerbird-si/goblade/laravel"
    framework "go.laravel.com"
)

func packages() []framework.Package {
    return []framework.Package{fragment.Package(nil, blade.WithFS(views))}
}
```

Here `views` is the application's Blade filesystem. Pass the packages to
`framework.Options.Packages`. If your app already builds `blade.Package`, call
`fragment.BladeOption(cache.DefaultConfig())`, check the error, and add the
option to that package instead.

| Environment setting | Default | Behavior |
| --- | --- | --- |
| `BLADE_CACHE_DIRECTIVE_ENABLED` | `true` | `false`, `0`, `off`, `no` and `(false)` skip reads. Writes still run. |
| `BLADE_CACHE_DIRECTIVE_TTL` | `3600` | Nonnegative whole seconds, up to 100 years. Invalid values stop startup. |
| `CACHE_STORE` and `CACHE_PREFIX` | Application settings | Select and namespace the default Laravel cache. |

Pass a nonnil `*cache.Config` to `fragment.Package` to supply all directive
settings explicitly. Start with `cache.DefaultConfig()`. Configuration is
captured at registration. The adapter resolves date TTLs with
`go.laravel.com/date.Now(ctx)` unless you supply `Config.Now`.

Run standalone rendering with `cache.Option` and an explicit store. For app
renders, use a Laravel request or a context from `app.Context(ctx)`.

# goblade-cache

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/goblade-cache/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/goblade-cache/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/goblade-cache) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/goblade-cache/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%2088%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`ryangjchandler/blade-cache-directive`](https://github.com/ryangjchandler/blade-cache-directive). Store the HTML from a block in GoBlade or Laravel for Go. A hit skips the block's body.

## Quick start

```shellscript
go get github.com/bowerbird-si/goblade-cache
```

```go
package cache_test

import (
	"fmt"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-cache"
)

func Example() {
	opt, err := cache.Option(new(cache.MemoryStore), cache.DefaultConfig())
	if err != nil {
		panic(err)
	}
	engine := goblade.New(opt)
	const view = "@cache('news:v1', 60)<b>{{ title }}</b>@endcache"
	for _, title := range []string{"First & foremost", "New title"} {
		html, err := engine.RenderString(view, map[string]any{"title": title})
		if err != nil {
			panic(err)
		}
		fmt.Println(html)
	}
	// Output:
	// <b>First &amp; foremost</b>
	// <b>First &amp; foremost</b>
}
```

## PHP parity

<!-- kit:parity -->
Follows [ryangjchandler/blade-cache-directive](https://github.com/ryangjchandler/blade-cache-directive) 1.1.1 (commit `de8c812cd175`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 42 | 23 | 19 | 0 | 88 | 2026-12-14 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/goblade-cache/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- A hit reads the store once. Backend errors fail the render. Reserve a chunk
  namespace in your cache. The Laravel adapter treats JSON null as a miss and
  reports an error for foreign non-string entries.
- Use one or two positional arguments and a string or integer key. Null,
  boolean, nonnumeric or interval TTLs fail on a miss. TTL is limited to 100
  years. GoBlade evaluates opener expressions even on a hit.
- Marker names are case-insensitive. GoBlade reports unmatched markers as
  syntax errors and consumes balanced closer arguments without evaluating them.
- Nested blocks keep their own keys. Move `@parent` and control transfers
  targeting surrounding loops outside the block. GoBlade can cache a partial
  body on a miss, and the transfer is skipped on a hit.
- Use HTML views. Both GoBlade mail channels share the cache namespace.
- Register the Go package explicitly with startup configuration. Laravel for
  Go parses its environment values. PHP file-store fixtures replay against
  the Go memory store.

See [Migrating from PHP](docs/migrating-from-php.md) for details.

## Installation and configuration

Use `cache.Option` with a `cache.Store` in GoBlade. In Laravel for Go, install
`laravel.Package` or add `laravel.BladeOption` to your existing Blade package.
See [Getting started](docs/getting-started.md) and [Laravel for Go](docs/laravel.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/goblade-cache` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
17 tests · 88 PHP fixtures · 2 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`goblade`](https://github.com/bowerbird-si/goblade) ([docs](https://oss.bowerbird.si/goblade/)): the Blade engine that renders cache blocks.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [ryangjchandler/blade-cache-directive](https://github.com/ryangjchandler/blade-cache-directive). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Version 0.1.0 is alpha. Maintenance is active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.

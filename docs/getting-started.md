# Getting started

Install goblade-cache, attach the directive to a GoBlade engine, and render the same view twice to see how a cache hit reuses the first chunk.

```shellscript
go get github.com/bowerbird-si/goblade-cache
```

The example below runs with `go test`.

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

`DefaultConfig()` enables reads, sets a one-hour default TTL and namespaces keys
with `blade:chunk:` via `cache.StorageKey`. The example uses an explicit TTL of 60 seconds. Keep the
same store across renders. Use the [Laravel adapter](laravel.md) to use your
application's default cache instead of a process-local store.

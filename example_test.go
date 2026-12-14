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

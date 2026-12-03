---
title: Installation and setup
weight: 2
---

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`.

```sh
go get github.com/spatie/laravel-feed-go@v0.1.0
```

Add the package to `Packages` in `bootstrap/app.go`:

```go
feed.New(func(cfg *feed.Config) {
	cfg.Prefix = "/syndication"
	cfg.Feeds = []feed.Definition{{
		Name: "news",
		Path: "/news",
		Feed: feed.Feed{
			Title:       "My feed",
			Description: "The description of the feed.",
			Language:    "en-US",
			Format:      feed.Atom,
		},
		Items: getFeedItems,
	}}
})
```

`getFeedItems` is your `func(context.Context) ([]feed.Item, error)`. It can query any model or repository. The resulting route is `/syndication/news`, named `feeds.news`. Add several definitions for several feeds.

Optionally, set `cfg.Prefix` or `FEED_PREFIX` to add a URL prefix for all configured feeds.

There is no `feed:install` command or configuration file to publish. Configure feeds in Go instead.

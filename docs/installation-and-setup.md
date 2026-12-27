---
title: Installation and setup
weight: 2
---

## Upgrading to v0.1.3

Upgrade Laravel Go to v0.7.0 with this package. Apply the [v0.6 and v0.7 migration steps](https://github.com/laravel/go-framework/blob/v0.7.0/docs/upgrade.md) in order. Check inferred table and resource parameter names, custom commands and jobs, and decimal comparisons before deploying.

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.7.0`.

```sh
go get github.com/spatie/laravel-feed-go@v0.1.3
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

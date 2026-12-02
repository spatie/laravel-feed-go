---
title: Installation and setup
weight: 2
---

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`.

```sh
go get github.com/spatie/laravel-feed-go@v0.1.0
```

During development, run `go work init . ../laravel-feed-go` from a neighboring application. Do not commit a local `replace` directive.

Add the package to `Packages` in `bootstrap/app.go`. Installing the Go module alone does not activate its routes or template helper.

```go
feed.New(func(cfg *feed.Config) {
    cfg.Prefix = "/syndication"
    cfg.Feeds = []feed.Definition{{
        Name: "news",
        Path: "/news",
        Feed: feed.Feed{
            Title: "My feed",
            Description: "The description of the feed.",
            Language: "en-US",
            Format: feed.Atom,
        },
        Items: getFeedItems,
    }}
})
```

`getFeedItems` is your `func(context.Context) ([]feed.Item, error)`. It can query any model or repository. The resulting route is `/syndication/news`, named `feeds.news`. Add several definitions for several feeds.

`FEED_PREFIX` supplies a default for `cfg.Prefix`. Explicit callbacks run afterward. Registration is repeatable and each application gets its own definitions. Finish configuration before serving requests, and do not mutate shared slices or captured state concurrently.

There is no `feed:install` command or configuration file to publish. Laravel's native registrar installs routes and template functions. No package-tools dependency, database or external binary is needed.

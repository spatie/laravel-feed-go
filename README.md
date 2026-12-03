# Generate RSS, Atom and JSON feeds in Laravel Go

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-feed-go?style=flat-square)](https://github.com/spatie/laravel-feed-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-feed-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-feed-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-feed-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-feed-go)

This package provides an easy way to generate a feed for your Laravel Go application. Supported formats are RSS, Atom and JSON Feed. Configure a feed and a function that returns its items. The package handles serialization, URLs, timestamps and discovery links.

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-feed-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-feed-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`.

```sh
go get github.com/spatie/laravel-feed-go@v0.1.0
```

Install the package explicitly in `bootstrap/app.go`:

```go
import (
    "context"
    "github.com/spatie/laravel-feed-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{
            feed.New(func(cfg *feed.Config) {
                cfg.Feeds = []feed.Definition{{
                    Name: "news",
                    Path: "/feed",
                    Feed: feed.Feed{
                        Title: "All newsitems on mysite.com",
                        Description: "The latest news.",
                        Language: "en-US",
                        Format: feed.Atom,
                    },
                    Items: getFeedItems,
                }}
            }),
        },
    }
}

func getFeedItems(ctx context.Context) ([]feed.Item, error) {
    // Query your application models and return feed.ItemsOf(models).
    return nil, nil
}
```

Each feed registers a GET and HEAD route named `feeds.<name>` in Laravel's web group. `cfg.Prefix` adds a shared URL prefix. `FEED_PREFIX` supplies its environment default, and code callbacks run afterward.

The example loader is a placeholder. Return entries, or set `Feed.Updated` to your last publication timestamp for an empty Atom feed. Empty RSS and JSON feeds need no timestamp. No config publishing or route macro is needed in a compiled Go application.

## Usage

Imagine you have a model named `NewsItem` that contains records you want displayed in the feed. Implement the `Feedable` interface on that model. It expects one method, `ToFeedItem`, which returns an `Item`.

```go
func (n NewsItem) ToFeedItem() feed.Item {
    return feed.Item{
        ID: strconv.FormatInt(n.ID, 10),
        Title: n.Title,
        Summary: n.Summary,
        Updated: n.UpdatedAt,
        Link: n.Link,
        AuthorName: n.AuthorName,
        AuthorEmail: n.AuthorEmail,
    }
}
```

Use `feed.ItemsOf(models)` in your loader, or return `[]feed.Item` directly. Your models, queries and loader arguments stay application-owned. Capture arguments in a closure instead of configuring class names and method strings.

Entries retain their order and duplicates. Supply full rendered HTML in `Summary`. Optional fields include `Categories`, `Image` and `Enclosure`. Set `Format` to `feed.Atom` (the default), `feed.RSS` or `feed.JSON`.

### Customizing your feed views

Built-in serializers work without a template engine. Set `Feed.View` to a native Laravel view name to render an application template instead. It receives a `Feed` value with resolved URLs, `Items` and the latest timestamp in `Updated`. For an XML-specific template engine or other custom output, supply `Feed.Renderer`, a `func(context.Context, feed.Feed) ([]byte, error)`. It takes precedence over `View`.

### Automatically generate feed links

To discover a feed, feed readers look for a tag in the head section of your HTML documents. Add this inside your Laravel layout's `<head>`:

```html
{{feedLinks}}
```

The helper renders escaped discovery links for every configured feed without loading entries. `feed.From(r).Links(r)` returns the same trusted markup in Go. Set `Feed.DiscoveryType` to override a link's media type, and `Feed.ContentType` to override the response header.

See the [documentation](https://spatie.be/docs/laravel-feed-go/v1/introduction).

## Testing

```sh
go vet ./...
go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Jolita Grazyte](https://github.com/JolitaGrazyte)
- [Freek Van der Herten](https://github.com/freekmurze)
- [Sebastian De Deyne](https://github.com/sebastiandedeyne)
- [All Contributors](https://github.com/spatie/laravel-feed-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.

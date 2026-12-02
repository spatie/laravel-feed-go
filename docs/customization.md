---
title: Customization
weight: 6
---

## Convert application models

Imagine you have a model named `NewsItem` that contains records you want displayed in the feed. Implement `Feedable` on that model. It expects one method, `ToFeedItem`, which returns an `Item`.

```go
type NewsItem struct {
    ID, Title, Summary, Link, AuthorName string
    UpdatedAt time.Time
}

func (n NewsItem) ToFeedItem() feed.Item {
    return feed.Item{
        ID: n.ID,
        Title: n.Title,
        Summary: n.Summary,
        Updated: n.UpdatedAt,
        Link: n.Link,
        AuthorName: n.AuthorName,
    }
}
```

Next, create a function that returns all the items that must be displayed in the feed. Name it anything you like and do any query you want. Return `feed.ItemsOf(models)` to convert a `[]NewsItem`, or return `[]feed.Item` directly. The package owns no database models, jobs or profiles to replace. Your model and storage stay yours.

Capture arguments in a loader closure rather than using PHP class and method strings:

```go
Items: func(ctx context.Context) ([]feed.Item, error) {
    articles, err := repository.Published(ctx, "news")
    if err != nil {
        return nil, err
    }
    return feed.ItemsOf(articles), nil
},
```

`repository` is your application-owned repository. Conversion is synchronous. Keep fallible work in the loader and pass its context to database and HTTP operations.

## Customizing your feed views

The package provides built-in serializers for Atom, RSS and JSON Feed. You can use a custom view per feed by setting `Feed.View`, such as `"feeds.news"` for `resources/views/feeds/news.html`.

The view receives a `Feed` value. `.Title`, `.Description`, `.URL`, `.HomePageURL`, `.Language`, `.Image`, `.Stylesheet`, `.Updated` and `.Items` are available. URLs are resolved and `.Updated` holds the latest entry timestamp. Each item has the same exported fields as `feed.Item`. Absent enclosures are nil and other optional strings are empty. Dates remain `time.Time` values for your template to format.

Laravel views use `html/template`, not an XML template engine. For custom XML output, use a renderer with `encoding/xml` or an application-owned `text/template` whose escaping you control. The renderer receives the same normalized `Feed` value:

```go
Renderer: func(ctx context.Context, f feed.Feed) ([]byte, error) {
    return myXMLRenderer(ctx, f)
},
```

`myXMLRenderer` is your function. `Renderer` takes precedence over `View`. Both receive validated entries and preserve errors. `View` needs an active Laravel application context. A renderer may run without Laravel if it does not access framework services. The response keeps the format's media type unless `ContentType` overrides it. Empty Atom feeds still require `Updated`.

## Automatically generate feed links

To discover a feed, feed readers look for a tag in the head section of your HTML documents:

```html
<link rel="alternate" type="application/atom+xml" title="News" href="https://example.com/feed">
```

Add `{{feedLinks}}` inside your native Laravel layout's `<head>`. It replaces PHP's `feed::links` partial and `<x-feed-links />` component. The helper returns trusted, escaped markup in configuration order, without running item loaders.

From Go, call `feed.From(r).Links(r)`. For standalone feeds, call `feed.DiscoveryLinks(atom, rss, jsonFeed)`. Both return `(template.HTML, error)`. Pass the result directly as view data rather than marking unescaped application strings as trusted HTML.

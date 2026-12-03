---
title: Usage
weight: 3
---

Imagine you have a model named `NewsItem` that contains records that you want to have displayed in the feed.

First you must implement the `Feedable` interface on that model. `Feedable` expects one method, `ToFeedItem`, which should return an `Item`.

```go
type NewsItem struct {
	ID, Title, Summary, Link, AuthorName, AuthorEmail string
	UpdatedAt                                         time.Time
}

func (n NewsItem) ToFeedItem() feed.Item {
	return feed.Item{
		ID:          n.ID,
		Title:       n.Title,
		Summary:     n.Summary,
		Updated:     n.UpdatedAt,
		Link:        n.Link,
		AuthorName:  n.AuthorName,
		AuthorEmail: n.AuthorEmail,
	}
}
```

Import `time` and `github.com/spatie/laravel-feed-go`.

Next, create a function that will return all the items that must be displayed in the feed. You can name that function anything you like and you can do any query you want. Use `feed.ItemsOf(models)` to convert a slice of models, or return `[]feed.Item` directly.

Finally, configure the function and the URL where you want the feed to be rendered:

```go
func newsFeed(items func(context.Context) ([]feed.Item, error)) *feed.Package {
	return feed.New(func(cfg *feed.Config) {
		cfg.Feeds = []feed.Definition{{
			Name:  "news",
			Path:  "/feed",
			Items: items,
			Feed: feed.Feed{
				Title:  "All newsitems on mysite.com",
				Format: feed.Atom,
			},
		}}
	})
}
```

Import `context` for the loader's context. Add the returned package to your application's `Packages`.

Supported formats are `feed.RSS`, `feed.Atom` and `feed.JSON`. Atom is the default. Set `Image` to display a feed image. An item's `Categories`, `Image` and `Enclosure` fields can add tags, an image and an attachment.

Supply rendered HTML in `Summary`. The package escapes it for the selected feed format, but does not sanitize the HTML. Items keep the order returned by your loader.

An empty Atom feed needs an explicit `Feed.Updated` timestamp. Otherwise rendering returns `feed.ErrMissingUpdated`. RSS and JSON feeds do not require it.

### Customizing your feed views

The package provides built-in serializers for Atom, RSS and JSON Feed. You can use a custom view per feed by setting `Feed.View`, such as `"feeds.news"` for `resources/views/feeds/news.html`.

See [customization](customization.md) for custom views and renderers.

### Automatically generate feed links

To discover a feed, feed readers look for a tag in the head section of your HTML documents:

```html
<link rel="alternate" type="application/atom+xml" title="News" href="/feed">
```

You can add these links to your Laravel layout's `<head>` with the template function:

```html
{{feedLinks}}
```

---
title: Usage
weight: 4
---

## Create feed items

Supply a stable ID, title, update timestamp, canonical link, summary HTML and author name. Use a struct literal instead of PHP's arrays or fluent setters.

```go
func renderFeed(ctx context.Context) ([]byte, error) {
	item := feed.Item{
		ID:          "42",
		Title:       "A conversation",
		Updated:     time.Date(2026, 11, 30, 9, 0, 0, 0, time.FixedZone("Brussels", 3600)),
		Link:        "/42-a-conversation",
		Summary:     "<p>Listen & enjoy.</p>",
		AuthorName:  "Freek",
		AuthorEmail: "freek@spatie.be",
		Categories:  []string{"Go", "Podcasts"},
		Enclosure: &feed.Enclosure{
			URL:      "/audio/42.mp3",
			MIMEType: "audio/mpeg",
			Length:   123456,
		},
	}
	f := feed.Feed{
		Title:  "Conversations",
		URL:    "https://example.com/feed",
		Format: feed.RSS,
		Items:  []feed.Item{item},
	}
	return f.Render(ctx)
}
```

Import `context`, `github.com/spatie/laravel-feed-go` and `time`. `ctx` is normally a Laravel request, job or command context. Built-in rendering also works with `context.Background()`. Return `f.Response(r)` instead when serving a feed from a Laravel handler.

`ID`, `Title`, `Link` and `AuthorName` must be nonempty. `Updated` must be nonzero and have a year from 1 through 9999. `Summary` may be empty. Models can implement `Feedable`, or loaders can return items directly. See [customization](customization.md).

## Choose a format

An unset `Format` means Atom. Set `feed.RSS` or `feed.JSON` to select another format. Invalid formats return an error, and configured routes reject them at startup.

Atom and RSS responses use `application/xml;charset=UTF-8`. JSON uses `application/json;charset=UTF-8`. Discovery links use `application/atom+xml`, `application/rss+xml` and `application/feed+json` respectively. `ContentType` and `DiscoveryType` override those defaults independently.

`Image` on a feed renders as an Atom logo, RSS image or JSON icon. An item's `Image` is used by JSON Feed. An `Enclosure` requires its URL and MIME type, and contains its byte length. All three formats include enclosures. JSON Feed lists distinct authors by name and keeps item categories as tags.

## URLs, ordering and timestamps

`URL` is the absolute HTTP(S) self URL and Atom ID. Package routes fill it from the request path when unset, without its query string. Direct rendering requires it explicitly.

Relative IDs, links, images and enclosures resolve against `HomePageURL`. It defaults to the self URL's origin. ID `42` under `https://example.com/feed/news` becomes `https://example.com/42`. Absolute IDs such as `urn:post:42` remain unchanged. Set `HomePageURL: "https://example.com/blog/"` to keep relative paths under `/blog/`. Paths starting with `/` still resolve at the host root.

Entries keep their supplied order and duplicates. The feed update timestamp is the latest entry by instant, not by local clock value. Atom and JSON timestamps use whole-second RFC 3339 and retain their UTC offset. RSS uses RFC 1123 with numeric offsets. UTC offsets must be whole minutes and less than 24 hours. Convert historical second-resolution offsets to UTC before rendering. Rendering does not mutate the supplied items.

Empty Atom feeds require an explicit `Updated`, for example your collection's last publication or removal timestamp. Without it, rendering returns `feed.ErrMissingUpdated`. Nonempty feeds always use the latest entry. Empty RSS and JSON feeds need no timestamp.

## Escaping and errors

Pass raw rendered HTML, not XML-escaped strings, as `Summary`. Atom stores it in `summary type="html"`, RSS in `description` and JSON in `content_html`. XML escaping preserves the original content after parsing, including CDATA terminators, line breaks and query strings. JSON uses JSON escaping rather than HTML entities.

XML 1.0 forbidden characters and invalid UTF-8 return errors instead of silently changing content. HTML is not sanitized. Supply content safe for your audience.

`Render` returns URL, validation, cancellation and custom renderer errors. `errors.Is(err, feed.ErrMissingUpdated)` identifies an empty Atom feed without a timestamp. A failed render becomes an HTTP error through `Response`, never a successful empty feed.

## XML stylesheets

Set `Stylesheet: "/feed.xsl"` to include a stylesheet processing instruction in Atom or RSS. The URL resolves against `HomePageURL`. JSON ignores the stylesheet. Unlike PHP's published Atom presentation assets, stylesheets and their CSS remain application-owned. No stylesheet is injected by default.

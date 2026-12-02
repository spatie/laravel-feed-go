---
title: HTTP integration
weight: 5
---

The package registers each configured feed in Laravel's web middleware group. `Definition.Name` produces a route named `feeds.<name>`, and `Definition.Path` is joined with `Config.Prefix`. Set `FEED_PREFIX` for an environment default or override it in the configuration callback.

The loader runs for every GET or HEAD request and receives the request's context. It returns `[]feed.Item` and an error. Entries are not shared or cached between requests. Select published items, apply filters, choose ordering and limit results in your loader.

Loader errors go through `web.Fail` unchanged. Validation and rendering failures become HTTP errors rather than empty successful feeds. Missing routes return 404, and unsupported methods follow Laravel's normal routing behavior.

Leave `Feed.URL` empty to use the request's absolute path without query parameters. Set it explicitly for a fixed canonical URL. Discovery links use the named route when the URL is unset. Set `APP_URL` correctly for URL generation outside HTTP requests.

For route-specific middleware or request parameters, register a normal application handler instead:

```go
func Show(r *web.Request) *web.Response {
    items, err := getFeedItems(r)
    if err != nil {
        return web.Fail(err)
    }
    return (feed.Feed{
        Title: "News",
        URL: urls.To(r, "/feed"),
        Format: feed.RSS,
        Items: items,
    }).Response(r)
}
```

Import `go.laravel.com/web`, `go.laravel.com/urls` and `github.com/spatie/laravel-feed-go`. Your application provides `getFeedItems`. Add caching, authorization or other route middleware using Laravel's native router.

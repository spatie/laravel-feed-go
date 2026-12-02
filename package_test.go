package feed_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"

	"github.com/spatie/laravel-feed-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

type article struct{ title string }

func (a article) ToFeedItem() feed.Item {
	i := sample().Items[0]
	i.Title = a.title
	return i
}

func newApp(t testing.TB, pkg laravel.Package, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{pkg},
		Views: fstest.MapFS{
			"head.html":   {Data: []byte(`<head>{{feedLinks}}</head>`)},
			"custom.html": {Data: []byte(`{{.Title}}:{{range .Items}}{{.ID}}|{{.Title}}|{{.Summary}}{{end}}`)},
		},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/head", func(r *web.Request) *web.Response { return web.View("head", nil) })
		}},
	}, with...)
}

func TestNamedFeedsLoadModelsPerRequestAndGenerateDiscoveryLinks(t *testing.T) {
	var calls atomic.Int64
	pkg := feed.New(func(cfg *feed.Config) {
		for _, format := range []feed.Format{feed.Atom, feed.RSS, feed.JSON} {
			cfg.Feeds = append(cfg.Feeds, feed.Definition{
				Name: string(format), Path: "/" + string(format), Feed: feed.Feed{Title: string(format), Format: format},
				Items: func(ctx context.Context) ([]feed.Item, error) {
					if ctx.Err() != nil {
						return nil, ctx.Err()
					}
					return feed.ItemsOf([]article{{title: fmt.Sprintf("Custom model %d", calls.Add(1))}}), nil
				},
			})
		}
	})
	client := newApp(t, pkg, laraveltest.Env(map[string]string{"FEED_PREFIX": "/syndication/"}))
	client.Get("/head").AssertOK().AssertSeeHTML(`<link rel="alternate" type="application/atom+xml"`).
		AssertSee(`/syndication/rss`).AssertSee(`application/feed+json`)
	if calls.Load() != 0 {
		t.Fatal("discovery must not load entries")
	}
	client.Get("/syndication/atom?filter=recent").AssertOK().AssertHeader("Content-Type", "application/xml;charset=UTF-8").
		AssertSee("Custom model 1").AssertSee("/syndication/atom").AssertDontSee("filter=recent")
	client.Get("/syndication/rss").AssertOK().AssertSee("Custom model 2")
	client.Get("/syndication/json").AssertOK().AssertHeader("Content-Type", "application/json;charset=UTF-8").AssertSee("Custom model 3")
	head := client.Head("/syndication/json").AssertOK().AssertHeader("Content-Type", "application/json;charset=UTF-8")
	if head.Body != "" {
		t.Fatalf("HEAD returned a body: %s", head.Body)
	}
	if calls.Load() != 4 {
		t.Fatalf("GET and HEAD must load fresh models, got %d", calls.Load())
	}
	client.Post("/syndication/atom", nil).AssertStatus(405)
	client.Get("/missing").AssertNotFound()
}

func TestPackageReuseAndExplicitPrefixOverride(t *testing.T) {
	pkg := feed.New(func(cfg *feed.Config) {
		cfg.Feeds = []feed.Definition{{Name: "news", Path: "/news", Feed: feed.Feed{Title: "News", Format: feed.JSON}, Items: func(context.Context) ([]feed.Item, error) { return nil, nil }}}
	})
	first := newApp(t, pkg, laraveltest.Env(map[string]string{"FEED_PREFIX": "one"}))
	second := newApp(t, pkg, laraveltest.Env(map[string]string{"FEED_PREFIX": "two"}))
	first.Get("/one/news").AssertOK()
	first.Get("/two/news").AssertNotFound()
	second.Get("/two/news").AssertOK()
	second.Get("/one/news").AssertNotFound()
	overridden := newApp(t, feed.New(func(cfg *feed.Config) {
		cfg.Prefix = "/chosen"
		cfg.Feeds = []feed.Definition{{Name: "news", Path: "/news", Feed: feed.Feed{Format: feed.JSON}, Items: func(context.Context) ([]feed.Item, error) { return nil, nil }}}
	}), laraveltest.Env(map[string]string{"FEED_PREFIX": "ignored"}))
	overridden.Get("/chosen/news").AssertOK()
}

func TestCustomNativeViewAndContentTypes(t *testing.T) {
	client := newApp(t, feed.New(func(cfg *feed.Config) {
		cfg.Feeds = []feed.Definition{{Name: "custom", Path: "/custom", Feed: feed.Feed{
			Title: "Custom view", Format: feed.RSS, View: "custom", ContentType: "text/custom", DiscoveryType: "application/custom",
		}, Items: func(context.Context) ([]feed.Item, error) {
			return feed.ItemsOf([]article{{title: "Replacement article"}}), nil
		}}}
	}))
	client.Get("/custom").AssertOK().AssertHeader("Content-Type", "text/custom").AssertSee("Custom view").AssertSee("Replacement article").AssertSee("/42").AssertSee(sample().Items[0].Summary)
	client.Get("/head").AssertOK().AssertSeeHTML(`type="application/custom"`)
}

func TestLoaderAndRenderFailuresAreNotSuccessfulFeeds(t *testing.T) {
	for _, test := range []struct {
		name   string
		f      feed.Feed
		loader feed.Loader
	}{
		{"loader", feed.Feed{}, func(context.Context) ([]feed.Item, error) { return nil, errors.New("load failed") }},
		{"empty atom", feed.Feed{}, func(context.Context) ([]feed.Item, error) { return nil, nil }},
		{"missing view", feed.Feed{Format: feed.JSON, View: "missing"}, func(context.Context) ([]feed.Item, error) { return nil, nil }},
		{"renderer", feed.Feed{Format: feed.JSON, Renderer: func(context.Context, feed.Feed) ([]byte, error) { return nil, errors.New("render failed") }}, func(context.Context) ([]feed.Item, error) { return nil, nil }},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := newApp(t, feed.New(func(cfg *feed.Config) {
				cfg.Feeds = []feed.Definition{{Name: "broken", Path: "/broken", Feed: test.f, Items: test.loader}}
			}))
			client.Get("/broken").AssertStatus(500)
		})
	}
}

func TestInvalidDefinitionsFailAtStartup(t *testing.T) {
	valid := feed.Definition{Name: "news", Path: "/news", Items: func(context.Context) ([]feed.Item, error) { return nil, nil }}
	for _, name := range []string{"missing name", "missing loader", "format", "route parameters", "duplicate name", "duplicate path"} {
		t.Run(name, func(t *testing.T) {
			definitions := []feed.Definition{valid}
			switch name {
			case "missing name":
				definitions[0].Name = ""
			case "missing loader":
				definitions[0].Items = nil
			case "format":
				definitions[0].Feed.Format = "invalid"
			case "route parameters":
				definitions[0].Path = "/{news}"
			case "duplicate name":
				definitions = append(definitions, valid)
				definitions[1].Path = "/other"
			case "duplicate path":
				definitions = append(definitions, valid)
				definitions[1].Name = "other"
			}
			app, err := laravel.New(laravel.Options{
				Env:      config.NewEnv(map[string]string{"APP_ENV": "testing", "CACHE_STORE": "array", "SESSION_DRIVER": "array"}),
				Packages: []laravel.Package{feed.New(func(cfg *feed.Config) { cfg.Feeds = definitions })},
			})
			if app != nil {
				_ = app.Close()
			}
			if err == nil || !strings.Contains(err.Error(), "feed:") {
				t.Fatalf("expected feed configuration error, got %v", err)
			}
		})
	}
}

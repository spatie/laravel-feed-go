package feed

import (
	"context"
	"fmt"
	"html/template"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/urls"
	"go.laravel.com/web"
)

// Loader fetches fresh entries on each request. Capture arguments or application
// repositories in a closure and pass ctx to database and HTTP operations.
type Loader func(context.Context) ([]Item, error)

// Definition configures a named route and its item loader.
type Definition struct {
	Name, Path string
	Feed       Feed
	Items      Loader
}

// Config holds application-owned feed definitions and a shared URL prefix.
type Config struct {
	Prefix string
	Feeds  []Definition
}

// Package installs named feeds and the feedLinks template helper.
type Package struct {
	configure []func(*Config)
}

// New configures feeds after reading FEED_PREFIX from the application environment.
func New(configure ...func(*Config)) *Package {
	return &Package{configure: configure}
}

// Register installs fresh, app-scoped definitions. Reusing a Package is supported.
func (p *Package) Register(app *laravel.Registrar) error {
	cfg := Config{Prefix: app.Env().String("FEED_PREFIX", "")}
	for _, change := range p.configure {
		change(&cfg)
	}
	definitions := append([]Definition(nil), cfg.Feeds...)
	names, paths := map[string]bool{}, map[string]bool{}
	for n := range definitions {
		d := &definitions[n]
		d.Path = "/" + strings.Trim(strings.Trim(cfg.Prefix, "/")+"/"+strings.Trim(d.Path, "/"), "/")
		if d.Name == "" || names[d.Name] || paths[d.Path] || d.Items == nil || strings.ContainsAny(d.Path, "?#{}\r\n") {
			return fmt.Errorf("feed: invalid or duplicate definition %q at %q", d.Name, d.Path)
		}
		if err := d.Feed.Format.validate(); err != nil {
			return fmt.Errorf("feed %q: %w", d.Name, err)
		}
		names[d.Name], paths[d.Path] = true, true
	}
	app.Services(&Service{feeds: definitions})
	app.Web(func(route *routing.Router, _ *config.Config) {
		for _, definition := range definitions {
			route.Get(definition.Path, func(r *web.Request) *web.Response {
				items, err := definition.Items(r)
				if err != nil {
					return web.Fail(err)
				}
				f := definition.Feed
				if f.URL == "" {
					f.URL = urls.To(r, r.URL.Path)
				}
				f.Items = items
				return f.Response(r)
			}).Name("feeds." + definition.Name)
		}
	})
	app.ViewFuncs(func(ctx context.Context) template.FuncMap {
		return template.FuncMap{"feedLinks": func() (template.HTML, error) {
			return From(ctx).Links(ctx)
		}}
	})
	return nil
}

// Service provides discovery markup without calling item loaders.
type Service struct {
	feeds []Definition
}

// From returns the feed service in the current application.
func From(ctx context.Context) *Service {
	return laravel.ServicesOf[*Service](ctx)
}

// Links renders configured discovery links in definition order.
func (s *Service) Links(ctx context.Context) (template.HTML, error) {
	feeds := make([]Feed, len(s.feeds))
	for n, definition := range s.feeds {
		feeds[n] = definition.Feed
		if feeds[n].URL == "" {
			value, err := urls.Route(ctx, "feeds."+definition.Name)
			if err != nil {
				return "", err
			}
			feeds[n].URL = value
		}
	}
	return DiscoveryLinks(feeds...)
}

// DiscoveryLinks renders escaped HTML links without loading or validating entries.
func DiscoveryLinks(feeds ...Feed) (template.HTML, error) {
	var links []string
	for _, f := range feeds {
		if err := f.Format.validate(); err != nil {
			return "", err
		}
		if _, err := webURL(f.URL); err != nil {
			return "", err
		}
		mediaType := f.DiscoveryType
		if mediaType == "" {
			mediaType = f.Format.discoveryType()
		}
		links = append(links, fmt.Sprintf(`<link rel="alternate" type="%s" href="%s" title="%s">`,
			template.HTMLEscapeString(mediaType), template.HTMLEscapeString(f.URL), template.HTMLEscapeString(f.Title)))
	}
	return template.HTML(strings.Join(links, "\n")), nil
}

var _ laravel.Package = (*Package)(nil)

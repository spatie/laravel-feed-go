// Package feed generates Atom, RSS and JSON feeds in Laravel Go.
package feed

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"

	"go.laravel.com/view"
	"go.laravel.com/web"
)

// Format selects the feed serialization. An empty format means Atom.
type Format string

const (
	Atom Format = "atom"
	RSS  Format = "rss"
	JSON Format = "json"
)

// ErrMissingUpdated indicates that an empty Atom feed needs an update timestamp.
var ErrMissingUpdated = errors.New("feed: an empty Atom feed requires Updated")

// Item contains an entry's text and rendered HTML. Summary is not sanitized.
type Item struct {
	ID, Title, Summary, Link string
	Updated                  time.Time
	AuthorName, AuthorEmail  string
	Categories               []string
	Enclosure                *Enclosure
	Image                    string
}

// Enclosure describes a downloadable attachment.
type Enclosure struct {
	URL, MIMEType string
	Length        uint64
}

// Feedable converts an application-owned model to an entry.
type Feedable interface {
	ToFeedItem() Item
}

// ToFeedItem allows entries and application models to use the same conversion API.
func (i Item) ToFeedItem() Item { return i }

// ItemsOf converts models without changing their order or removing duplicates.
func ItemsOf[T Feedable](models []T) []Item {
	items := make([]Item, len(models))
	for n, model := range models {
		items[n] = model.ToFeedItem()
	}
	return items
}

// Renderer replaces the built-in serialization. It receives resolved URLs and
// the latest entry timestamp in Updated. It may call Laravel's view.Render.
type Renderer func(context.Context, Feed) ([]byte, error)

// Feed holds metadata and entries. Set URL when rendering outside a route.
// HomePageURL defaults to URL's origin. Relative entry URLs resolve against it.
type Feed struct {
	Title, URL, HomePageURL, Description, Language, Image string
	Format                                                Format
	Items                                                 []Item
	Updated                                               time.Time
	View                                                  string
	Renderer                                              Renderer
	ContentType, DiscoveryType, Stylesheet                string
}

// Render serializes entries or renders a custom native view. Built-in formats
// need no running application. A custom View needs an application context.
func (f Feed) Render(ctx context.Context) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	f, err := f.resolved()
	if err != nil {
		return nil, err
	}
	if f.Renderer != nil {
		return f.Renderer(ctx, f)
	}
	if f.View != "" {
		return view.Render(ctx, f.View, f)
	}
	switch f.Format {
	case JSON:
		return renderJSON(f)
	case RSS:
		return renderRSS(f)
	default:
		return renderAtom(f)
	}
}

// Response renders a feed. Loader and rendering errors are never successful feeds.
func (f Feed) Response(ctx context.Context) *web.Response {
	body, err := f.Render(ctx)
	if err != nil {
		return web.Fail(err)
	}
	contentType := f.ContentType
	if contentType == "" {
		contentType = "application/xml;charset=UTF-8"
		if f.Format == JSON {
			contentType = "application/json;charset=UTF-8"
		}
	}
	return web.Text(string(body)).WithHeader("Content-Type", contentType)
}

func (f Feed) resolved() (Feed, error) {
	if err := f.Format.validate(); err != nil {
		return f, err
	}
	self, err := webURL(f.URL)
	if err != nil {
		return f, err
	}
	if f.HomePageURL == "" {
		f.HomePageURL = (&url.URL{Scheme: self.Scheme, Host: self.Host, Path: "/"}).String()
	}
	base, err := webURL(f.HomePageURL)
	if err != nil {
		return f, err
	}
	resolve := func(value string) (string, error) {
		u, err := url.Parse(value)
		if err != nil {
			return "", fmt.Errorf("feed: URL %q: %w", value, err)
		}
		return base.ResolveReference(u).String(), nil
	}
	for _, field := range []*string{&f.Image, &f.Stylesheet} {
		if *field != "" {
			*field, err = resolve(*field)
			if err != nil {
				return f, err
			}
		}
	}
	f.Items = append([]Item(nil), f.Items...)
	var latest time.Time
	for n := range f.Items {
		i := &f.Items[n]
		if i.ID == "" || i.Title == "" || i.Updated.IsZero() || i.Link == "" || i.AuthorName == "" {
			return f, fmt.Errorf("feed: item %d requires ID, Title, Updated, Link and AuthorName", n)
		}
		if err := validateTimestamp(i.Updated); err != nil {
			return f, fmt.Errorf("feed: item %d Updated: %w", n, err)
		}
		for _, field := range []*string{&i.ID, &i.Link, &i.Image} {
			if *field != "" {
				*field, err = resolve(*field)
				if err != nil {
					return f, err
				}
			}
		}
		if i.Enclosure != nil {
			e := *i.Enclosure
			if e.URL == "" || e.MIMEType == "" {
				return f, fmt.Errorf("feed: item %d enclosure requires URL and MIMEType", n)
			}
			e.URL, err = resolve(e.URL)
			if err != nil {
				return f, err
			}
			i.Enclosure = &e
		}
		if n == 0 || i.Updated.After(latest) {
			latest = i.Updated
		}
	}
	if len(f.Items) > 0 {
		f.Updated = latest
	}
	if f.Format != RSS && f.Format != JSON && f.Updated.IsZero() {
		return f, ErrMissingUpdated
	}
	if !f.Updated.IsZero() {
		if err := validateTimestamp(f.Updated); err != nil {
			return f, fmt.Errorf("feed: Updated: %w", err)
		}
	}
	return f, nil
}

func validateTimestamp(value time.Time) error {
	if value.Year() < 1 || value.Year() > 9999 {
		return errors.New("year must be between 1 and 9999")
	}
	_, offset := value.Zone()
	if offset%60 != 0 || offset <= -24*3600 || offset >= 24*3600 {
		return errors.New("UTC offset must be whole minutes and less than 24 hours")
	}
	return nil
}

func webURL(value string) (*url.URL, error) {
	u, err := url.Parse(value)
	if err != nil {
		return nil, fmt.Errorf("feed: URL %q: %w", value, err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("feed: URL %q must be absolute HTTP(S)", value)
	}
	return u, nil
}

func (f Format) validate() error {
	switch f {
	case "", Atom, RSS, JSON:
		return nil
	default:
		return fmt.Errorf("feed: unrecognized format %q", f)
	}
}

func (f Format) discoveryType() string {
	switch f {
	case RSS:
		return "application/rss+xml"
	case JSON:
		return "application/feed+json"
	default:
		return "application/atom+xml"
	}
}

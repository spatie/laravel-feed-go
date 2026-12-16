package feed_test

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/spatie/laravel-feed-go"
)

func sample() feed.Feed {
	return feed.Feed{
		Title: `News "&" ]]> updates`, URL: "https://example.com/feeds/news",
		HomePageURL: "https://example.com/blog/", Description: "Our <news>", Language: "en-US", Image: "logo.png?width=240&height=120",
		Items: []feed.Item{
			{ID: "42", Title: `One "&" <two> ]]>`, Summary: "<p>A & B ]]>\r\n\t🙂</p>", Link: "posts/42?a=1&b=2",
				Updated:    time.Date(2026, 11, 30, 10, 0, 0, 123, time.FixedZone("Brussels", 3600)),
				AuthorName: `Freek "&" team`, AuthorEmail: "freek@example.com", Categories: []string{`Go "&" XML`, "Podcasts"},
				Enclosure: &feed.Enclosure{URL: "/audio/42.mp3", MIMEType: "audio/mpeg", Length: 123456}, Image: "42.jpg"},
			{ID: "urn:post:9", Title: "Earlier on the clock, later by instant", Summary: "Second", Link: "/9",
				Updated: time.Date(2026, 11, 30, 9, 30, 0, 0, time.UTC), AuthorName: `Freek "&" team`},
		},
	}
}

func TestAtomPreservesContentOrderAndURLs(t *testing.T) {
	f := sample()
	f.Stylesheet = "/feed.xsl?a=1&b=2"
	body, err := f.Render(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var parsed struct {
		XMLName xml.Name
		Title   string `xml:"title"`
		Updated string `xml:"updated"`
		Logo    string `xml:"logo"`
		Entries []struct {
			ID      string `xml:"id"`
			Title   string `xml:"title"`
			Summary string `xml:"summary"`
			Updated string `xml:"updated"`
			Author  struct {
				Name  string `xml:"name"`
				Email string `xml:"email"`
			} `xml:"author"`
			Links []struct {
				Rel    string `xml:"rel,attr"`
				Href   string `xml:"href,attr"`
				Type   string `xml:"type,attr"`
				Length string `xml:"length,attr"`
			} `xml:"link"`
			Categories []struct {
				Term string `xml:"term,attr"`
			} `xml:"category"`
		} `xml:"entry"`
	}
	if err := xml.Unmarshal(body, &parsed); err != nil {
		t.Fatalf("invalid XML: %v\n%s", err, body)
	}
	if parsed.XMLName.Space != "http://www.w3.org/2005/Atom" || parsed.Title != f.Title || parsed.Updated != "2026-11-30T09:30:00Z" || parsed.Logo != "https://example.com/blog/logo.png?width=240&height=120" {
		t.Fatalf("wrong metadata: %+v", parsed)
	}
	if len(parsed.Entries) != 2 {
		t.Fatalf("wrong entries: %+v", parsed.Entries)
	}
	one := parsed.Entries[0]
	if one.ID != "https://example.com/blog/42" || parsed.Entries[1].ID != "urn:post:9" || one.Summary != f.Items[0].Summary || one.Title != f.Items[0].Title || one.Author.Name != f.Items[0].AuthorName || one.Author.Email != "freek@example.com" || one.Updated != "2026-11-30T10:00:00+01:00" {
		t.Fatalf("entry changed: %+v", one)
	}
	if len(one.Links) != 2 || one.Links[0].Href != "https://example.com/blog/posts/42?a=1&b=2" || one.Links[1].Rel != "enclosure" || one.Links[1].Length != "123456" || one.Links[1].Type != "audio/mpeg" || one.Categories[0].Term != `Go "&" XML` {
		t.Fatalf("wrong entry links/categories: %+v", one)
	}
	if !bytes.Contains(body, []byte(`<?xml-stylesheet href="https://example.com/feed.xsl?a=1&amp;b=2" type="text/xsl"?>`)) {
		t.Fatalf("missing stylesheet: %s", body)
	}
	if f.Items[0].ID != "42" || f.Items[0].Enclosure.URL != "/audio/42.mp3" {
		t.Fatal("render mutated caller-owned entries")
	}
}

func TestRSSIncludesAttachmentsAndLatestInstant(t *testing.T) {
	f := sample()
	f.Format = feed.RSS
	body, err := f.Render(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var parsed struct {
		Channel struct {
			Title   string `xml:"title"`
			Updated string `xml:"pubDate"`
			Image   struct {
				URL string `xml:"url"`
			} `xml:"image"`
			Items []struct {
				ID         string   `xml:"guid"`
				Title      string   `xml:"title"`
				Summary    string   `xml:"description"`
				Author     string   `xml:"author"`
				Date       string   `xml:"pubDate"`
				Categories []string `xml:"category"`
				Enclosure  struct {
					URL    string `xml:"url,attr"`
					Length uint64 `xml:"length,attr"`
				} `xml:"enclosure"`
			} `xml:"item"`
		} `xml:"channel"`
	}
	if err := xml.Unmarshal(body, &parsed); err != nil {
		t.Fatal(err)
	}
	c := parsed.Channel
	if c.Title != f.Title || c.Updated != "Mon, 30 Nov 2026 09:30:00 +0000" || c.Image.URL != "https://example.com/blog/logo.png?width=240&height=120" || len(c.Items) != 2 {
		t.Fatalf("wrong channel: %+v", c)
	}
	i := c.Items[0]
	if i.ID != "https://example.com/blog/42" || i.Title != f.Items[0].Title || i.Summary != f.Items[0].Summary || i.Author != `Freek "&" team <freek@example.com>` || i.Date != "Mon, 30 Nov 2026 10:00:00 +0100" || i.Enclosure.URL != "https://example.com/audio/42.mp3" || i.Enclosure.Length != 123456 || !reflect.DeepEqual(i.Categories, f.Items[0].Categories) {
		t.Fatalf("wrong item: %+v", i)
	}
}

func TestJSONFeedUsesJSONEscapingAndEmptyArrays(t *testing.T) {
	f := sample()
	f.Format = feed.JSON
	f.Items = append(f.Items, f.Items[0])
	body, err := f.Render(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var parsed struct {
		Version string `json:"version"`
		Title   string `json:"title"`
		Icon    string `json:"icon"`
		Authors []struct {
			Name string `json:"name"`
		} `json:"authors"`
		Items []struct {
			ID          string   `json:"id"`
			Content     string   `json:"content_html"`
			Image       string   `json:"image"`
			Tags        []string `json:"tags"`
			Attachments []struct {
				URL  string `json:"url"`
				Size uint64 `json:"size_in_bytes"`
			} `json:"attachments"`
		} `json:"items"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.Version != "https://jsonfeed.org/version/1.1" || parsed.Title != f.Title || parsed.Icon != "https://example.com/blog/logo.png?width=240&height=120" || len(parsed.Authors) != 1 || parsed.Authors[0].Name != f.Items[0].AuthorName || len(parsed.Items) != 3 {
		t.Fatalf("wrong document: %+v", parsed)
	}
	i := parsed.Items[0]
	if i.Content != f.Items[0].Summary || i.Image != "https://example.com/blog/42.jpg" || i.Attachments[0].Size != 123456 || i.Attachments[0].URL != "https://example.com/audio/42.mp3" || !reflect.DeepEqual(i.Tags, f.Items[0].Categories) || parsed.Items[1].Tags == nil || parsed.Items[2].ID != i.ID {
		t.Fatalf("wrong items: %+v", parsed.Items)
	}
	f.Items = nil
	body, err = f.Render(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(body, []byte(`"items":[]`)) || !bytes.Contains(body, []byte(`"authors":[]`)) {
		t.Fatalf("empty collections must be arrays: %s", body)
	}
}

func TestEmptyFeedsValidationAndCancellation(t *testing.T) {
	f := feed.Feed{Title: "Empty", URL: "https://example.com/feed"}
	if _, err := f.Render(t.Context()); !errors.Is(err, feed.ErrMissingUpdated) {
		t.Fatalf("missing timestamp: %v", err)
	}
	f.Updated = sample().Items[0].Updated
	if _, err := f.Render(t.Context()); err != nil {
		t.Fatal(err)
	}
	for _, format := range []feed.Format{feed.RSS, feed.JSON} {
		f.Format, f.Updated = format, time.Time{}
		if _, err := f.Render(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	for name, change := range map[string]func(*feed.Feed){
		"format":      func(f *feed.Feed) { f.Format = "invalid" },
		"URL":         func(f *feed.Feed) { f.URL = "/feed" },
		"home scheme": func(f *feed.Feed) { f.HomePageURL = "file:///feed" },
		"ID":          func(f *feed.Feed) { f.Items[0].ID = "" },
		"time":        func(f *feed.Feed) { f.Items[0].Updated = time.Time{} },
		"year":        func(f *feed.Feed) { f.Items[0].Updated = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC) },
		"zone": func(f *feed.Feed) {
			f.Items[0].Updated = time.Date(2026, 1, 1, 0, 0, 0, 0, time.FixedZone("invalid", 25*3600))
		},
		"zone seconds": func(f *feed.Feed) {
			f.Items[0].Updated = time.Date(2026, 1, 1, 0, 0, 0, 0, time.FixedZone("seconds", 61))
		},
		"URL escape":    func(f *feed.Feed) { f.Items[0].Link = "%zz" },
		"XML character": func(f *feed.Feed) { f.Items[0].Summary = "bad\x00text" },
		"UTF-8":         func(f *feed.Feed) { f.Title = string([]byte{255}) },
		"attachment":    func(f *feed.Feed) { f.Items[0].Enclosure.MIMEType = "" },
	} {
		t.Run(name, func(t *testing.T) {
			f := sample()
			change(&f)
			if _, err := f.Render(t.Context()); err == nil {
				t.Fatal("expected error")
			}
		})
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := sample().Render(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation lost: %v", err)
	}
}

func TestEarliestSupportedTimestampIsNotLost(t *testing.T) {
	f := sample()
	f.Items = f.Items[:1]
	f.Items[0].Updated = time.Date(1, 1, 1, 0, 0, 0, 0, time.FixedZone("offset", 3600))
	body, err := f.Render(t.Context())
	if err != nil || !bytes.Contains(body, []byte("<updated>0001-01-01T00:00:00+01:00</updated>")) {
		t.Fatalf("earliest timestamp lost: %s %v", body, err)
	}
}

func TestCustomRendererAndConcurrentRendering(t *testing.T) {
	f := sample()
	f.Renderer = func(_ context.Context, f feed.Feed) ([]byte, error) {
		return []byte(f.Items[0].Link + " " + f.Updated.Format(time.RFC3339)), nil
	}
	body, err := f.Render(t.Context())
	if err != nil || string(body) != "https://example.com/blog/posts/42?a=1&b=2 2026-11-30T09:30:00Z" {
		t.Fatalf("custom renderer: %s %v", body, err)
	}
	want := errors.New("render failed")
	f.Renderer = func(context.Context, feed.Feed) ([]byte, error) { return nil, want }
	if _, err := f.Render(t.Context()); !errors.Is(err, want) {
		t.Fatalf("renderer error lost: %v", err)
	}
	f.Renderer = nil
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if _, err := f.Render(t.Context()); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
}

func TestDiscoveryEscapesAttributesAndUsesMediaTypes(t *testing.T) {
	for format, media := range map[feed.Format]string{feed.Atom: "application/atom+xml", feed.RSS: "application/rss+xml", feed.JSON: "application/feed+json"} {
		f := sample()
		f.Format = format
		f.URL += "?a=1&b=2"
		links, err := feed.DiscoveryLinks(f)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(links), `type="`+media+`"`) || !strings.Contains(string(links), `a=1&amp;b=2`) || !strings.Contains(string(links), `title="News &#34;&amp;&#34; ]]&gt; updates"`) {
			t.Fatalf("unsafe markup: %s", links)
		}
		f.DiscoveryType = "custom/type"
		links, err = feed.DiscoveryLinks(f)
		if err != nil || !strings.Contains(string(links), `type="custom/type"`) {
			t.Fatalf("override: %s %v", links, err)
		}
	}
}

func ExampleFeed_Render() {
	f := feed.Feed{Title: "News", URL: "https://example.com/feed", Format: feed.JSON, Items: []feed.Item{{
		ID: "42", Title: "Hello", Summary: "<p>Our news.</p>", Link: "/posts/42",
		Updated: time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC), AuthorName: "Spatie",
	}}}
	body, err := f.Render(context.Background())
	if err != nil {
		panic(err)
	}
	var result struct {
		Title string `json:"title"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		panic(err)
	}
	fmt.Println(result.Title)
	// Output: News
}

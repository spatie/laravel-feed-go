package feed

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"strconv"
	"time"
	"unicode/utf8"
)

func renderAtom(f Feed) ([]byte, error) {
	x := newXML(f)
	x.start("feed", "xmlns", "http://www.w3.org/2005/Atom", "xml:lang", f.Language)
	x.element("id", f.URL)
	x.start("link", "href", f.URL, "rel", "self")
	x.end("link")
	x.element("title", f.Title)
	x.element("subtitle", f.Description)
	if f.Image != "" {
		x.element("logo", f.Image)
	}
	x.element("updated", f.Updated.Format(time.RFC3339))
	for _, i := range f.Items {
		x.start("entry")
		x.element("title", i.Title)
		x.start("link", "rel", "alternate", "href", i.Link)
		x.end("link")
		x.element("id", i.ID)
		x.start("author")
		x.element("name", i.AuthorName)
		if i.AuthorEmail != "" {
			x.element("email", i.AuthorEmail)
		}
		x.end("author")
		x.start("summary", "type", "html")
		x.text(i.Summary)
		x.end("summary")
		if e := i.Enclosure; e != nil {
			x.start("link", "rel", "enclosure", "href", e.URL, "length", strconv.FormatUint(e.Length, 10), "type", e.MIMEType)
			x.end("link")
		}
		for _, category := range i.Categories {
			x.start("category", "term", category)
			x.end("category")
		}
		x.element("updated", i.Updated.Format(time.RFC3339))
		x.end("entry")
	}
	x.end("feed")
	return x.finish()
}

func renderRSS(f Feed) ([]byte, error) {
	x := newXML(f)
	x.start("rss", "version", "2.0", "xmlns:atom", "http://www.w3.org/2005/Atom")
	x.start("channel")
	x.start("atom:link", "href", f.URL, "rel", "self", "type", "application/rss+xml")
	x.end("atom:link")
	x.element("title", f.Title)
	x.element("link", f.URL)
	x.element("description", f.Description)
	x.element("language", f.Language)
	if f.Image != "" {
		x.start("image")
		x.element("url", f.Image)
		x.element("title", f.Title)
		x.element("link", f.URL)
		x.end("image")
	}
	if !f.Updated.IsZero() {
		x.element("pubDate", f.Updated.Format(time.RFC1123Z))
	}
	for _, i := range f.Items {
		x.start("item")
		x.element("title", i.Title)
		x.element("link", i.Link)
		x.start("guid", "isPermaLink", "false")
		x.text(i.ID)
		x.end("guid")
		x.element("description", i.Summary)
		author := i.AuthorName
		if i.AuthorEmail != "" {
			author += " <" + i.AuthorEmail + ">"
		}
		x.element("author", author)
		x.element("pubDate", i.Updated.Format(time.RFC1123Z))
		for _, category := range i.Categories {
			x.element("category", category)
		}
		if e := i.Enclosure; e != nil {
			x.start("enclosure", "url", e.URL, "length", strconv.FormatUint(e.Length, 10), "type", e.MIMEType)
			x.end("enclosure")
		}
		x.end("item")
	}
	x.end("channel")
	x.end("rss")
	return x.finish()
}

func renderJSON(f Feed) ([]byte, error) {
	authors, items := []any{}, []any{}
	seen := map[string]bool{}
	for _, i := range f.Items {
		author := map[string]string{"name": i.AuthorName}
		if !seen[i.AuthorName] {
			authors = append(authors, author)
			seen[i.AuthorName] = true
		}
		categories := i.Categories
		if categories == nil {
			categories = []string{}
		}
		entry := map[string]any{
			"id": i.ID, "title": i.Title, "url": i.Link,
			"content_html": i.Summary, "summary": i.Summary,
			"date_published": i.Updated.Format(time.RFC3339), "date_modified": i.Updated.Format(time.RFC3339),
			"authors": []any{author}, "tags": categories,
		}
		if i.Image != "" {
			entry["image"] = i.Image
		}
		if e := i.Enclosure; e != nil {
			entry["attachments"] = []any{map[string]any{"url": e.URL, "mime_type": e.MIMEType, "size_in_bytes": e.Length}}
		}
		items = append(items, entry)
	}
	document := map[string]any{
		"version": "https://jsonfeed.org/version/1.1", "title": f.Title,
		"home_page_url": f.HomePageURL, "feed_url": f.URL,
		"authors": authors, "items": items,
	}
	if f.Description != "" {
		document["description"] = f.Description
	}
	if f.Language != "" {
		document["language"] = f.Language
	}
	if f.Image != "" {
		document["icon"] = f.Image
	}
	return json.Marshal(document)
}

type xmlWriter struct {
	body bytes.Buffer
	enc  *xml.Encoder
	err  error
}

func newXML(f Feed) *xmlWriter {
	x := &xmlWriter{}
	x.body.WriteString(xml.Header)
	x.enc = xml.NewEncoder(&x.body)
	if f.Stylesheet != "" {
		var href bytes.Buffer
		_ = xml.EscapeText(&href, []byte(f.Stylesheet))
		x.token(xml.ProcInst{Target: "xml-stylesheet", Inst: []byte(`href="` + href.String() + `" type="text/xsl"`)})
	}
	return x
}

func (x *xmlWriter) start(name string, attrs ...string) {
	element := xml.StartElement{Name: xml.Name{Local: name}}
	for n := 0; n < len(attrs); n += 2 {
		x.validate(attrs[n+1])
		element.Attr = append(element.Attr, xml.Attr{Name: xml.Name{Local: attrs[n]}, Value: attrs[n+1]})
	}
	x.token(element)
}

func (x *xmlWriter) end(name string) {
	x.token(xml.EndElement{Name: xml.Name{Local: name}})
}

func (x *xmlWriter) text(value string) {
	x.validate(value)
	x.token(xml.CharData(value))
}

func (x *xmlWriter) element(name, value string) {
	x.start(name)
	x.text(value)
	x.end(name)
}

func (x *xmlWriter) token(token xml.Token) {
	if x.err == nil {
		x.err = x.enc.EncodeToken(token)
	}
}

func (x *xmlWriter) validate(value string) {
	if !utf8.ValidString(value) {
		x.err = fmt.Errorf("feed: invalid UTF-8 in XML")
		return
	}
	for _, r := range value {
		if r != '\t' && r != '\n' && r != '\r' && (r < 0x20 || r == 0xfffe || r == 0xffff) {
			x.err = fmt.Errorf("feed: invalid XML character U+%04X", r)
			return
		}
	}
}

func (x *xmlWriter) finish() ([]byte, error) {
	if x.err != nil {
		return nil, x.err
	}
	if err := x.enc.Flush(); err != nil {
		return nil, err
	}
	return x.body.Bytes(), nil
}

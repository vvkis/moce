package reflow

import (
	"bytes"
	"encoding/xml"
	"net/url"
	"strings"

	"golang.org/x/net/html"

	"moce/pkg/chapters"
)

// A spine document can contain several chapters. Only use its TOC label
// to complete a heading when the file maps to a single entry.
type epubTOC struct {
	headings []chapters.Heading
	labels   map[string]string
	targets  map[string][]target
}

func (t *epubTOC) add(dir, href, title string, depth int) {
	title = strings.Join(strings.Fields(title), " ")
	if title == "" {
		return
	}
	t.headings = append(t.headings, chapters.Heading{Title: title, Depth: depth})
	file, id, _ := strings.Cut(href, "#")
	if file == "" {
		return
	}
	if t.labels == nil {
		t.labels = make(map[string]string)
		t.targets = make(map[string][]target)
	}
	key := epubPath(dir, file)
	if value, err := url.PathUnescape(id); err == nil {
		id = value
	}
	t.targets[key] = append(t.targets[key], target{len(t.headings) - 1, id})
	if _, exists := t.labels[key]; exists {
		t.labels[key] = ""
	} else {
		t.labels[key] = title
	}
}

func parseNCX(data []byte, dir string) epubTOC {
	type point struct {
		Label   string `xml:"navLabel>text"`
		Content struct {
			Src string `xml:"src,attr"`
		} `xml:"content"`
		Children []point `xml:"navPoint"`
	}
	var doc struct {
		Points []point `xml:"navMap>navPoint"`
	}
	var toc epubTOC
	if xml.Unmarshal(data, &doc) != nil {
		return toc
	}
	var walk func([]point, int)
	walk = func(points []point, depth int) {
		for _, p := range points {
			toc.add(dir, p.Content.Src, p.Label, depth)
			walk(p.Children, depth+1)
		}
	}
	walk(doc.Points, 1)
	return toc
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func parseNav(data []byte, dir string) epubTOC {
	var toc epubTOC
	doc, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return toc
	}
	root := doc
	for n := range doc.Descendants() {
		if n.Type == html.ElementNode && n.Data == "nav" {
			if attr(n, "epub:type") == "toc" || attr(n, "id") == "toc" {
				root = n
				break
			}
			if root == doc {
				root = n
			}
		}
	}
	var walk func(*html.Node, int)
	walk = func(n *html.Node, depth int) {
		if n.Type != html.ElementNode && n.Type != html.DocumentNode {
			return
		}
		if n.Data == "ol" {
			depth++
		}
		if depth > 0 && (n.Data == "a" || n.Data == "span" && n.Parent.Data == "li") {
			toc.add(dir, attr(n, "href"), inlineText(n), depth)
			return
		}
		for c := range n.ChildNodes() {
			walk(c, depth)
		}
	}
	walk(root, 0)
	return toc
}

// Keep a heading on one line even if its number and title use separate
// spans, source lines or a visual line break.
func inlineText(n *html.Node) string {
	var b strings.Builder
	for c := range n.Descendants() {
		if c.Type == html.TextNode {
			b.WriteString(c.Data)
		} else if c.Type == html.ElementNode && c.Data == "br" {
			b.WriteByte(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

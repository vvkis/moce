package reflow

import (
	"bytes"
	"fmt"
	"golang.org/x/net/html"
	std "html"
	"moce/pkg/chapters"
	"moce/pkg/epub"
	"net/http"
	"path"
	"strings"
)

type target struct {
	index int
	id    string
}
type block struct {
	text, markup string
	ids          []string
	heading      int
}
type page []block

func (p page) text() string {
	var lines []string
	for _, b := range p {
		lines = append(lines, b.text)
	}
	return strings.Join(lines, "\n\n")
}

type sourceBook struct {
	toc       epubTOC
	parts     []chapters.Part
	images    []epub.Picture
	image     func(string, string) []byte
	names     map[string]string
	anchors   map[string]string
	warning   string
	matched   int
	lastIndex int
}

func (s *sourceBook) anchor(file, id string) string {
	if s.anchors == nil {
		s.anchors = map[string]string{}
	}
	key := file + "#" + id
	if s.anchors[key] == "" {
		s.anchors[key] = fmt.Sprintf("mo%d", len(s.anchors)+1)
	}
	return s.anchors[key]
}
func (s *sourceBook) illustration(file, src string) string {
	if s.image == nil || src == "" {
		return ""
	}
	key := epubPath(path.Dir(file), src)
	if s.names == nil {
		s.names = map[string]string{}
	}
	if name, ok := s.names[key]; ok {
		return name
	}
	raw := s.image(file, src)
	mime := http.DetectContentType(raw)
	ext := map[string]string{"image/jpeg": "jpg", "image/png": "png", "image/gif": "gif", "image/webp": "webp"}[mime]
	if ext == "" {
		s.names[key] = ""
		return ""
	}
	name := fmt.Sprintf("illustration_%d.%s", len(s.images)+1, ext)
	s.images = append(s.images, epub.Picture{Name: name, MIME: mime, Data: raw})
	s.names[key] = name
	return name
}
func epubText(data []byte, label string) (string, error) {
	s := sourceBook{toc: epubTOC{labels: map[string]string{"": label}}}
	p, err := s.page(data, "")
	return p.text(), err
}
func compact(v string) string { return strings.Join(strings.Fields(v), "") }
func (s *sourceBook) page(data []byte, file string) (page, error) {
	root, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	var out page
	var line, rich strings.Builder
	var ids []string
	var title string
	label := s.toc.labels[file]
	flush := func() {
		t := strings.Join(strings.Fields(line.String()), " ")
		if t != "" {
			b := block{text: t, ids: ids}
			var anchors strings.Builder
			for _, id := range ids {
				anchors.WriteString(`<span id="` + s.anchor(file, id) + `"></span>`)
			}
			if r := anchors.String() + strings.TrimSpace(rich.String()); r != std.EscapeString(t) && strings.Contains(r, "<") {
				b.markup = r
			}
			out = append(out, b)
			ids = nil
		}
		line.Reset()
		rich.Reset()
	}
	var visit func(*html.Node, string, string)
	visit = func(n *html.Node, open, close string) {
		if n.Type == html.TextNode {
			line.WriteString(n.Data)
			rich.WriteString(open + std.EscapeString(n.Data) + close)
			return
		}
		if n.Type != html.ElementNode && n.Type != html.DocumentNode {
			return
		}
		tag := n.Data
		if tag == "title" {
			title = inlineText(n)
			return
		}
		switch tag {
		case "script", "style", "nav", "template", "noscript":
			return
		}
		for _, cl := range strings.Fields(attr(n, "class")) {
			if cl == "coverpage" || cl == "vol-count" || cl == "toc-item" {
				return
			}
		}
		isBlock := blockTags[tag] || tag == "section" || tag == "aside" || tag == "article" || tag == "hr" || tag == "figure" || tag == "figcaption" || tag == "pre"
		if isBlock {
			flush()
		}
		if id := attr(n, "id"); id != "" {
			ids = append(ids, id)

		}
		heading := len(tag) == 2 && tag[0] == 'h' && tag[1] >= '1' && tag[1] <= '6'
		if heading || tag == "p" && len(out) == 0 && label != "" && compact(inlineText(n)) == compact(label) {
			v := inlineText(n)
			if v == "" {
				v = attr(n, "title")
			}
			if len(out) == 0 && label != "" && v != "" && (compact(v) == compact(label) || strings.HasSuffix(label, v) || strings.HasPrefix(label, v) || attr(n, "title") == label) {
				v = label
			}
			if v != "" {
				level := 1
				if heading {
					level = int(tag[1] - '0')
				}
				out = append(out, block{text: v, ids: ids, heading: level})
				ids = nil
				rich.Reset()
				return
			}
		}
		switch tag {
		case "img", "image":
			if attr(n, "class") == "logo" || attr(n, "alt") == "logo" {
				return
			}
			src := attr(n, "src")
			if src == "" {
				src = attr(n, "href")
			}
			if name := s.illustration(file, src); name != "" {
				line.WriteString("[插图]")
				rich.WriteString(open + `<img src="` + name + `" alt="` + std.EscapeString(attr(n, "alt")) + `"/>` + close)
			}
		case "hr":
			line.WriteString("⁂")
			rich.WriteString(`<span class="separator">⁂</span>`)
		case "b", "strong", "i", "em", "sup", "sub", "u", "s":
			open += "<" + tag + ">"
			close = "</" + tag + ">" + close
		case "a":
			f, id, ok := strings.Cut(attr(n, "href"), "#")
			if ok && id != "" && !strings.Contains(f, ":") {
				dest := file
				if f != "" {
					dest = epubPath(path.Dir(file), f)
				}
				open += `<a href="#` + s.anchor(dest, id) + `">`
				close = "</a>" + close
			}
		}
		for c := range n.ChildNodes() {
			visit(c, open, close)
		}
		if isBlock {
			flush()
		}
	}
	visit(root, "", "")
	flush()
	if len(out) > 0 && label != "" && title == label && out[0].heading == 0 && out[0].text != label {
		out = append(page{{text: label, heading: 1}}, out...)
	}
	return out, nil
}

// Resolve navigation targets in reading order. Never drop prose preceding a target.
func (s *sourceBook) addPage(p page, file string) {
	if len(p) == 0 {
		return
	}
	targets := s.toc.targets[file]
	at := map[int][]int{}
	anchors := map[string]int{}
	for i, b := range p {
		for _, id := range b.ids {
			anchors[id] = i
		}
	}
	for k, t := range targets {
		pos, found := anchors[t.id]
		h := s.toc.headings[t.index]
		if !found && (k > 0 || t.id != "") {
			for i, b := range p {
				if compact(b.text) == compact(h.Title) {
					pos = i
					found = true
					break
				}
			}
		}
		if t.id != "" && !found && k == 0 && len(targets) > 1 {
			s.warning = "原书部分目录锚点缺失，已从页首保留正文"
		}
		if !found && k > 0 && h.Depth <= s.toc.headings[targets[k-1].index].Depth {
			s.warning = "部分原书目录锚点无法定位，已保留其正文，请核对分章"
			continue
		}
		at[pos] = append(at[pos], t.index)
	}
	for i, b := range p {
		list := at[i]
		if len(list) > 0 {
			for _, idx := range list {
				h := s.toc.headings[idx]
				// EPUB3 allows a parent label with no hyperlink.
				for k := s.lastIndex; k < idx; k++ {
					a := s.toc.headings[k]
					if a.Depth < h.Depth && a.Depth < s.toc.headings[k+1].Depth {
						s.parts = append(s.parts, chapters.Part{Title: a.Title, Level: a.Depth})
					}
				}
				s.lastIndex = idx + 1
				s.parts = append(s.parts, chapters.Part{Title: h.Title, Level: h.Depth})
				s.matched++
			}
			if compact(b.text) == compact(s.parts[len(s.parts)-1].Title) && !strings.Contains(b.markup, "<img ") {
				continue
			}
		} else if b.heading > 0 && len(s.toc.headings) == 0 {
			s.parts = append(s.parts, chapters.Part{Title: b.text, Level: b.heading})
			s.matched++
			continue
		}
		if len(s.parts) == 0 {
			s.parts = append(s.parts, chapters.Part{Title: "前言", Level: 1})
		}
		part := &s.parts[len(s.parts)-1]
		if b.markup != "" {
			if part.Markup == nil {
				part.Markup = map[int]string{}
			}
			part.Markup[len(part.Paragraphs)] = b.markup
		}
		part.Paragraphs = append(part.Paragraphs, b.text)
	}
}
func (s *sourceBook) native() []chapters.Part {
	if s.matched == 0 {
		return nil
	}
	return s.parts
}

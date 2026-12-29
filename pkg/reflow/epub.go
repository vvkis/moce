package reflow

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"net/url"
	"path"
	"strings"

	"moce/pkg/chapters"
	"moce/pkg/epub"
)

// Book is the text and metadata pulled out of an existing ebook.
type Book struct {
	Text          string
	Title         string
	Author        string
	Publisher     string
	Language      string
	Published     string
	Identifier    string
	Intro         string
	Tags          []string
	Cover         []byte
	CoverName     string
	Headings      []chapters.Heading
	Format        string
	Parts         []chapters.Part
	Images        []epub.Picture
	NativeWarning string
}

func openEPUB(data []byte) (Book, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return Book{}, fmt.Errorf("无法读取 EPUB")
	}
	files := map[string]*zip.File{}
	for _, f := range zr.File {
		files[f.Name] = f
	}
	root, err := readZip(files, "META-INF/container.xml")
	if err != nil {
		return Book{}, fmt.Errorf("无法读取 EPUB")
	}
	opfPath := containerRoot(root)
	if opfPath == "" {
		return Book{}, fmt.Errorf("无法读取 EPUB")
	}
	opf, err := readZip(files, opfPath)
	if err != nil {
		return Book{}, fmt.Errorf("无法读取 EPUB")
	}
	book, err := parseOPF(opf, path.Dir(opfPath), files)
	if err != nil {
		return Book{}, err
	}
	book.Format = "EPUB"
	return book, nil
}

func readZip(files map[string]*zip.File, name string) ([]byte, error) {
	f := files[name]
	if f == nil {
		for k, v := range files {
			if strings.EqualFold(k, name) {
				f = v
				break
			}
		}
	}
	if f == nil {
		return nil, fmt.Errorf("missing")
	}
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	const maxEntry = 40 << 20
	if f.UncompressedSize64 > maxEntry {
		return nil, fmt.Errorf("文件超过 40 MiB")
	}
	buf, err := io.ReadAll(io.LimitReader(r, maxEntry+1))
	if err != nil {
		return nil, err
	}
	if len(buf) > maxEntry {
		return nil, fmt.Errorf("文件超过 40 MiB")
	}
	return buf, nil
}

// Resolve EPUB URI references against the archive, without treating '+'
// in a file name as a space or an escaped '#' as a fragment separator.
func epubPath(dir, href string) string {
	file, _, _ := strings.Cut(href, "#")
	file, _, _ = strings.Cut(file, "?")
	if decoded, err := url.PathUnescape(file); err == nil {
		file = decoded
	}
	if strings.HasPrefix(file, "/") {
		return strings.TrimPrefix(path.Clean(file), "/")
	}
	return path.Join(dir, file)
}

func containerRoot(data []byte) string {
	var doc struct {
		Rootfiles []struct {
			FullPath string `xml:"full-path,attr"`
		} `xml:"rootfiles>rootfile"`
	}
	if xml.Unmarshal(data, &doc) != nil || len(doc.Rootfiles) == 0 {
		return ""
	}
	return doc.Rootfiles[0].FullPath
}

func parseOPF(data []byte, dir string, files map[string]*zip.File) (Book, error) {
	var opf struct {
		Metadata struct {
			Titles      []string `xml:"title"`
			Creators    []string `xml:"creator"`
			Publisher   []string `xml:"publisher"`
			Language    []string `xml:"language"`
			Date        []string `xml:"date"`
			Identifiers []string `xml:"identifier"`
			Description []string `xml:"description"`
			Subjects    []string `xml:"subject"`
			Meta        []struct {
				Name     string `xml:"name,attr"`
				Content  string `xml:"content,attr"`
				Property string `xml:"property,attr"`
			} `xml:"meta"`
		} `xml:"metadata"`
		Manifest struct {
			Items []struct {
				ID         string `xml:"id,attr"`
				Href       string `xml:"href,attr"`
				MediaType  string `xml:"media-type,attr"`
				Properties string `xml:"properties,attr"`
			} `xml:"item"`
		} `xml:"manifest"`
		Spine struct {
			Refs []struct {
				IDRef string `xml:"idref,attr"`
			} `xml:"itemref"`
		} `xml:"spine"`
		Guide struct {
			Refs []struct {
				Type string `xml:"type,attr"`
				Href string `xml:"href,attr"`
			} `xml:"reference"`
		} `xml:"guide"`
	}
	if err := xml.Unmarshal(data, &opf); err != nil {
		return Book{}, fmt.Errorf("无法读取 EPUB")
	}
	byID := map[string]string{}
	var navHref, ncxHref, coverHref, coverName, coverPageHref string
	for _, item := range opf.Manifest.Items {
		href := epubPath(dir, item.Href)
		byID[item.ID] = href
		if strings.Contains(item.Properties, "nav") || strings.HasSuffix(item.Href, "nav.xhtml") {
			navHref = href
		}
		if strings.Contains(item.MediaType, "dtbncx") || strings.HasSuffix(item.Href, ".ncx") {
			ncxHref = href
		}
		if strings.Contains(item.Properties, "cover-image") {
			coverHref, coverName = href, path.Base(item.Href)
		}
		if strings.EqualFold(item.ID, "cover") && strings.Contains(item.MediaType, "html") {
			coverPageHref = href
		}
	}
	for _, ref := range opf.Guide.Refs {
		if strings.EqualFold(ref.Type, "cover") && ref.Href != "" {
			clean := ref.Href
			if i := strings.IndexByte(clean, '#'); i >= 0 {
				clean = clean[:i]
			}
			if clean != "" {
				coverPageHref = epubPath(dir, clean)
			}
		}
	}
	for _, m := range opf.Metadata.Meta {
		if m.Name == "cover" && coverHref == "" {
			if href := byID[m.Content]; href != "" {
				coverHref, coverName = href, path.Base(href)
			}
		}
	}
	var toc epubTOC
	if navHref != "" {
		if raw, err := readZip(files, navHref); err == nil {
			toc = parseNav(raw, path.Dir(navHref))
		}
	}
	if len(toc.headings) == 0 && ncxHref != "" {
		if raw, err := readZip(files, ncxHref); err == nil {
			toc = parseNCX(raw, path.Dir(ncxHref))
		}
	}
	var text strings.Builder
	source := sourceBook{toc: toc}
	source.image = func(file, src string) []byte {
		key := epubPath(path.Dir(file), src)
		if key == coverHref {
			return nil
		}
		b, _ := readZip(files, key)
		return b
	}
	for _, ref := range opf.Spine.Refs {
		href := byID[ref.IDRef]
		if href == "" {
			return Book{}, fmt.Errorf("EPUB 正文清单缺少条目 %q", ref.IDRef)
		}
		if navHref != "" && href == navHref {
			continue
		}
		body, err := readZip(files, href)
		if err != nil {
			return Book{}, fmt.Errorf("无法读取 EPUB 正文 %q：%w", href, err)
		}
		page, err := source.page(body, href)
		chunk := page.text()
		if err != nil {
			return Book{}, fmt.Errorf("无法解析 EPUB 正文 %q：%w", href, err)
		}
		if coverPageHref != "" && href == coverPageHref && isPureCoverText(chunk, first(opf.Metadata.Titles), first(opf.Metadata.Creators)) {
			continue
		}
		source.addPage(page, href)
		if chunk == "" {
			continue
		}
		if text.Len() > 0 {
			text.WriteString("\n\n")
		}
		text.WriteString(chunk)
	}
	if strings.TrimSpace(text.String()) == "" {
		return Book{}, fmt.Errorf("这本书里没有可排版的正文")
	}
	out := Book{
		Text:  text.String(),
		Parts: source.native(), Images: source.images, NativeWarning: source.warning,
		Title:      first(opf.Metadata.Titles),
		Author:     strings.Join(cleanList(opf.Metadata.Creators), " & "),
		Publisher:  first(opf.Metadata.Publisher),
		Language:   first(opf.Metadata.Language),
		Published:  first(opf.Metadata.Date),
		Identifier: isbnOf(opf.Metadata.Identifiers),
		Intro:      first(opf.Metadata.Description),
		Tags:       cleanList(opf.Metadata.Subjects),
		Headings:   toc.headings,
	}
	if coverHref != "" {
		if raw, err := readZip(files, coverHref); err == nil && len(raw) > 0 {
			out.Cover = raw
			out.CoverName = coverName
		}
	}
	return out, nil
}

func isPureCoverText(chunk, title, author string) bool {
	lines := strings.Split(chunk, "\n")
	if len(lines) > 6 {
		return false
	}
	for _, line := range lines {
		t := strings.TrimSpace(line)
		if t == "" || t == "封面" || t == "墨册" {
			continue
		}
		if title != "" && (t == title || t == "《"+title+"》") {
			continue
		}
		if author != "" && (t == author || strings.Contains(t, author) && len([]rune(t)) <= len([]rune(author))+6) {
			continue
		}
		return false
	}
	return true
}

func first(v []string) string {
	for _, s := range v {
		s = strings.TrimSpace(s)
		if s != "" {
			return s
		}
	}
	return ""
}

func cleanList(v []string) []string {
	var out []string
	for _, s := range v {
		s = strings.TrimSpace(s)
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

func isbnOf(ids []string) string {
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if strings.Contains(strings.ToLower(id), "isbn") || len(digits(id)) >= 10 {
			return id
		}
	}
	return first(ids)
}

func digits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

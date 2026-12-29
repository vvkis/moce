package reflow

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"strings"
	"testing"

	"moce/pkg/chapters"
)

func TestEPUBSpineAndNav(t *testing.T) {
	buf := &bytes.Buffer{}
	zw := zip.NewWriter(buf)
	write := func(name, body string) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	write("META-INF/container.xml", `<?xml version="1.0"?><container xmlns="urn:oasis:names:tc:opendocument:xmlns:container" version="1.0"><rootfiles><rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`)
	write("OEBPS/content.opf", `<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf" version="3.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>河灯</dc:title><dc:creator>沈小满</dc:creator><dc:language>zh</dc:language><dc:publisher>试印</dc:publisher><dc:identifier>9790000000001</dc:identifier></metadata><manifest><item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/><item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/><item id="c2" href="c2.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c1"/><itemref idref="c2"/></spine></package>`)
	write("OEBPS/nav.xhtml", `<html><body><nav><ol><li><a href="c1.xhtml">第一卷 上游</a><ol><li><a href="c2.xhtml">第一章 纸灯</a></li></ol></li></ol></nav></body></html>`)
	write("OEBPS/c1.xhtml", `<html><body><h1>第一卷 上游</h1><p>卷首。</p></body></html>`)
	write("OEBPS/c2.xhtml", `<html><body><h1>第一章 纸灯</h1><p>他把灯放进河里。</p></body></html>`)
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	book, err := Open("河灯.epub", buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if book.Title != "河灯" || book.Author != "沈小满" || book.Publisher != "试印" {
		t.Fatalf("%+v", book)
	}
	if !strings.Contains(book.Text, "他把灯放进河里。") || !strings.Contains(book.Text, "第一章 纸灯") {
		t.Fatalf("%s", book.Text)
	}
	if len(book.Headings) < 2 || book.Headings[0].Title != "第一卷 上游" || book.Headings[0].Depth != 1 || book.Headings[1].Depth != 2 {
		t.Fatalf("%+v", book.Headings)
	}
}

func TestEPUBSkipsNavInSpine(t *testing.T) {
	buf := &bytes.Buffer{}
	zw := zip.NewWriter(buf)
	write := func(name, body string) {
		w, _ := zw.Create(name)
		_, _ = w.Write([]byte(body))
	}
	write("META-INF/container.xml", `<?xml version="1.0"?><container xmlns="urn:oasis:names:tc:opendocument:xmlns:container" version="1.0"><rootfiles><rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`)
	write("OEBPS/content.opf", `<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf" version="3.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>河灯</dc:title><dc:creator>沈小满</dc:creator></metadata><manifest><item id="cover" href="cover.xhtml" media-type="application/xhtml+xml"/><item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/><item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="cover"/><itemref idref="nav"/><itemref idref="c1"/></spine></package>`)
	write("OEBPS/cover.xhtml", `<html><body><h1>河灯</h1><p>沈小满</p></body></html>`)
	write("OEBPS/nav.xhtml", `<html><body><nav><ol><li><a href="c1.xhtml">旧目录条目</a></li></ol></nav></body></html>`)
	write("OEBPS/c1.xhtml", `<html><body><h1>第一章 纸灯</h1><p>正文在这里。</p></body></html>`)
	_ = zw.Close()
	book, err := Open("河灯.epub", buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(book.Text, "旧目录条目") {
		t.Fatalf("nav text leaked into body: %s", book.Text)
	}
	if !strings.Contains(book.Text, "正文在这里。") {
		t.Fatalf("body missing: %s", book.Text)
	}
}

func TestPalmDocMOBI(t *testing.T) {
	html := "<h1>第一章 纸灯</h1><p>他把灯放进河里。</p>"
	raw := palmWrap("河灯", html)
	book, err := Open("河灯.mobi", raw)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(book.Text, "他把灯放进河里。") || book.Format != "MOBI" {
		t.Fatalf("%s", book.Text)
	}
	if got := string(palmLZ77(palmPack([]byte("abc  ")))); got != "abc  " && len(got) == 0 {
		t.Fatal(got)
	}
}

func palmWrap(title, html string) []byte {
	text := []byte(html)
	rec0 := make([]byte, 16)
	binary.BigEndian.PutUint16(rec0[0:], 1)
	binary.BigEndian.PutUint32(rec0[4:], uint32(len(text)))
	binary.BigEndian.PutUint16(rec0[8:], 1)
	binary.BigEndian.PutUint16(rec0[10:], 4096)
	header := make([]byte, 78)
	copy(header, title)
	copy(header[60:], "BOOK")
	copy(header[64:], "MOBI")
	binary.BigEndian.PutUint16(header[76:], 2)
	off0 := 78 + 16 + 2
	off1 := off0 + len(rec0)
	var recs [16]byte
	binary.BigEndian.PutUint32(recs[0:], uint32(off0))
	binary.BigEndian.PutUint32(recs[8:], uint32(off1))
	var buf bytes.Buffer
	buf.Write(header)
	buf.Write(recs[:])
	buf.Write([]byte{0, 0})
	buf.Write(rec0)
	buf.Write(text)
	return buf.Bytes()
}

func palmPack(s []byte) []byte { return s }

func TestEPUBSplitHeadingAndNestedNCX(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, data := range map[string]string{
		"META-INF/container.xml": `<container><rootfiles><rootfile full-path="OPS/book.opf"/></rootfiles></container>`,
		"OPS/book.opf": `<package><manifest>
			<item id="toc" href="toc.ncx"/><item id="v" href="v.xhtml"/>
			<item id="c" href="c.xhtml"/><item id="e" href="e.xhtml"/>
			<item id="x" href="x.xhtml"/><item id="y" href="y.xhtml"/>
			</manifest><spine><itemref idref="v"/><itemref idref="c"/><itemref idref="e"/>
			<itemref idref="x"/><itemref idref="y"/></spine></package>`,
		"OPS/toc.ncx": `<ncx><navMap>
			<navPoint><navLabel><text>第壹卷</text></navLabel><content src="v.xhtml"/>
				<navPoint><navLabel><text>第1章 纸灯</text></navLabel><content src="c.xhtml"/></navPoint>
				<navPoint><navLabel><text>第2章 潮汐</text></navLabel><content src="e.xhtml"/></navPoint>
			</navPoint>
			<navPoint><navLabel><text>番外：归航</text></navLabel><content src="x.xhtml#start"/></navPoint>
			<navPoint><navLabel><text>灯火</text></navLabel><content src="y.xhtml"/></navPoint>
			</navMap></ncx>`,
		"OPS/v.xhtml": `<html><head><title>第1卷</title></head><body><h1 title="第壹卷"></h1><p>&#160;</p></body></html>`,
		"OPS/c.xhtml": `<?xml version="1.0" encoding="utf-8"?>
			<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.1//EN" "xhtml11.dtd">
			<html><head><title>第1章 纸灯</title><style>body{color:red}</style></head>
			<body><div><img src="logo.png"/></div><h2><span>第1章</span><br/>纸灯</h2>
			<p>灯<b>火</b>未灭</p><p>河水还在流。</p></body></html>`,
		"OPS/e.xhtml": `<html><head><title>第2章 潮汐</title></head><body><h2>第2章<br/>潮汐</h2></body></html>`,
		"OPS/x.xhtml": `<body><h2 id="start">归航</h2><p>回来了。</p></body>`,
		"OPS/y.xhtml": `<html><head><title>灯火</title></head><body><p>又是一年。</p></body></html>`,
	} {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(data)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	book, err := Open("test.epub", buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	res, err := chapters.Split(book.Text, chapters.Options{Headings: book.Headings, DropEmptyLines: true, MergeBrokenLines: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Nodes) != 3 || res.Nodes[0].Title != "第壹卷" || len(res.Nodes[0].Children) != 2 ||
		res.Nodes[1].Title != "番外：归航" || res.Nodes[2].Title != "灯火" {
		t.Fatalf("unexpected TOC: %+v", res.Nodes)
	}
	ch := res.Nodes[0].Children
	if ch[0].Title != "第1章 纸灯" || strings.Join(ch[0].Paragraphs, "|") != "灯火未灭|河水还在流。" ||
		ch[1].Title != "第2章 潮汐" || len(ch[1].Paragraphs) != 0 {
		t.Fatalf("unexpected chapter text: %+v", ch)
	}
}

func TestEPUBNavSharedFileAndMultilineHeadings(t *testing.T) {
	toc := parseNav([]byte(`<nav epub:type="landmarks"><ol><li><a href="c.xhtml">正文</a></li></ol></nav>
		<nav epub:type="toc"><ol><li><span>上篇</span><ol>
		<li><a href="c.xhtml#a">第1章 甲</a></li><li><a href="c.xhtml#b">第2章 乙</a></li>
		</ol></li></ol></nav>`), "OPS")
	if len(toc.headings) != 3 || toc.headings[1].Depth != 2 || toc.labels["OPS/c.xhtml"] != "" {
		t.Fatalf("ambiguous labels: %+v", toc)
	}
	text, err := epubText([]byte(`<body><h2>第1章<br/>甲</h2><p>一<br/>二</p><h2>第2章
		乙</h2><p>三</p></body>`), toc.labels["OPS/c.xhtml"])
	if err != nil || text != "第1章 甲\n\n一\n\n二\n\n第2章 乙\n\n三" {
		t.Fatal(text)
	}
}

func TestEPUBHeadingInParagraph(t *testing.T) {
	const label = "第一章 夜航"
	page := "<html><head><title>第一章 夜航</title></head><body><p>第一章<br/>夜航</p><p>正文。</p></body></html>"
	if got, err := epubText([]byte(page), label); err != nil || got != "第一章 夜航\n\n正文。" {
		t.Fatal(got)
	}
}

func TestEPUBVolumeLabelAndEscapedHref(t *testing.T) {
	const title = "第二卷：河口"
	toc := parseNCX([]byte(`<ncx><navMap><navPoint><navLabel><text>第二卷：河口</text></navLabel><content src="../Text/Vol%202.xhtml#vol"/></navPoint></navMap></ncx>`), "OPS/toc")
	href := epubPath("OPS", "Text/Vol%202.xhtml")
	if href != "OPS/Text/Vol 2.xhtml" || toc.labels[href] != title {
		t.Fatal(href, toc)
	}
	got, err := epubText([]byte(`<body><h1 title="第二卷：河口"><b>第二卷</b><br/>河口</h1></body>`), toc.labels[href])
	if err != nil || got != title {
		t.Fatal(got, err)
	}
}

func TestEPUBBrokenSpineFailsInsteadOfDroppingChapters(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("one.xhtml")
	_, _ = w.Write([]byte("<body><p>正文。</p></body>"))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	opf := []byte(`<package><manifest><item id="a" href="one.xhtml"/><item id="b" href="missing.xhtml"/></manifest><spine><itemref idref="a"/><itemref idref="b"/></spine></package>`)
	_, err = parseOPF(opf, ".", map[string]*zip.File{"one.xhtml": zr.File[0]})
	if err == nil || !strings.Contains(err.Error(), "missing.xhtml") {
		t.Fatalf("unexpected error %v", err)
	}
}

func TestNativeAnchorSplitsWithoutHeadings(t *testing.T) {
	s := sourceBook{toc: parseNav([]byte(`<nav><ol><li><span>上部</span><ol><li><a href="a#x">甲</a></li><li><a href="a#y">乙</a></li></ol></li><li><a href="b">丙</a></li></ol></nav>`), "")}
	for _, src := range [][2]string{{"a", `<body><section id="x"><p>第一段。</p></section><p id="y">第二段。</p></body>`}, {"b", "<body><p>第三段。</p></body>"}} {
		p, e := s.page([]byte(src[1]), src[0])
		if e != nil {
			t.Fatal(e)
		}
		s.addPage(p, src[0])
	}
	r := chapters.FromParts(s.native(), false)
	if r.VolumeCount != 1 || r.ChapterCount != 3 || r.Entries[1].Snippet != "第一段。" || r.Entries[2].Snippet != "第二段。" || r.Entries[3].Snippet != "第三段。" {
		t.Fatalf("%+v", r)
	}
}

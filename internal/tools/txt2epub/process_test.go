package txt2epub

import (
	"encoding/base64"
	"encoding/json"
	"moce/pkg/azw3"
	"moce/pkg/chapters"
	"moce/pkg/epub"
	"moce/pkg/reflow"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStructuredRoundTrip(t *testing.T) {
	pic, _ := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+kB0QAAAAASUVORK5CYII=")
	for _, style := range []string{"classic", "skip", "divider"} {
		book := epub.Book{Title: "River", Language: "en", InlineTOC: true, VolumePageStyle: style, Pictures: []epub.Picture{{Name: "ill.png", MIME: "image/png", Data: pic}}, Chapters: []epub.Chapter{
			{Title: "Volume", Children: []epub.Chapter{
				{Title: "Light", Paragraphs: []string{"Fire[插图]"}, Markup: map[int]string{0: `<b>Fire</b><sup><a href="#mo1"><img src="ill.png" alt=""/></a></sup>`}},
				{Title: "Water", Paragraphs: []string{"Annotation"}, Markup: map[int]string{0: `<span id="mo1"></span><em>Annotation</em>`}},
			}},
		}}
		for ext, writer := range map[string]func(epub.Book) ([]byte, error){"epub": epub.Write, "azw3": azw3.Write} {
			raw, e := writer(book)
			if e != nil {
				t.Fatal(e)
			}
			b, e := reflow.Open("river."+ext, raw)
			if e != nil || len(b.Parts) != 3 || b.Parts[1].Level != 2 || b.Parts[1].Title != "Light" || len(b.Images) != 1 || strings.Contains(b.Text, "共 2 章") || strings.Contains(b.Text, "<?xml") || strings.Contains(b.Text, "目录") {
				t.Fatalf("%s %s %v %v images %d %q", style, ext, e, b.Parts, len(b.Images), b.Text)
			}
			if ext == "epub" {
				b2 := book
				b2.Chapters = toChapters(chapters.FromParts(b.Parts, false).Nodes)
				b2.Pictures = b.Images
				data, err := epub.Write(b2)
				if err != nil {
					t.Fatal(err)
				}
				files := unzip(t, data)
				var all string
				for f, html := range files {
					if strings.HasSuffix(f, ".xhtml") {
						if !strings.Contains(string(html), `xml:lang="en"`) {
							t.Fatalf("%s missing language", f)
						}
						all += string(html)
					}
				}
				for _, want := range []string{`<b>Fire</b><sup><a href="chapter_`, `<em>Annotation</em>`, `<img src="illustration_1.png"`, `<span id="mo1">`} {
					if !strings.Contains(all, want) {
						t.Fatalf("%s missing %q", style, want)
					}
				}
			}
		}
	}
}
func TestSourceMetadataAndGuard(t *testing.T) {
	if got := guessTitle("河灯.txt", "第一章 书\n他读过《另一本书》。"); got != "河灯" {
		t.Fatal(got)
	}
	in := fileIn{Name: "河灯.txt", Options: fullOptions(), DataBase64: base64.StdEncoding.EncodeToString([]byte("《河灯》\n作者：唐河\n第一章 初见\n　　他来了。\n第二章 回家\n　　她到了。")), ReturnBytes: true}
	tool := New()
	p, e := tool.probe(in)
	if e != nil || p.ChapterCount != 2 {
		t.Fatal(e, p)
	}
	in.SourceKey = p.SourceKey
	in.Title = "新书名"
	in.Author = "新作者"
	in.TOCEdits = []chapters.Edit{{Index: 1, Title: "改名"}}
	v, e := tool.convert(in)
	if e != nil {
		t.Fatal(e)
	}
	data, _ := base64.StdEncoding.DecodeString(v.DataBase64)
	b, e := reflow.Open(v.Filename, data)
	if e != nil || len(b.Parts) != 2 || b.Parts[1].Title != "改名" || b.Parts[1].Paragraphs[0] != "她到了。" {
		t.Fatal(e, b.Parts)
	}
	in.SourceKey = "changed"
	if _, err := tool.convert(in); err == nil {
		t.Fatal("stale edits were accepted")
	}
}
func TestCleaningAndDiagnostics(t *testing.T) {
	o, _ := normalize(fullOptions())
	o.CleanAds = true
	o.CleanGroups = true
	o.CleanLinks = true
	o.CleanSpaces = true
	o.Punct = "full"
	o.Find = "纸"
	o.Replace = "花"
	d := loadedDoc{text: "第一章 灯\n　　纸灯,今天还在这里吗? http://test.test\n　　书友群：12345678\n　　请记住本站网址。\n第三章 夜\n　　纸灯,今天还在这里吗?\n第3章 书\n　　<?xml version=\"1\"?>�"}
	r, e := process(fileIn{Name: "灯.txt"}, d, o, false)
	if e != nil || len(r.Entries) != 3 || r.changes != 4 || len(r.Entries[1].Issues) != 2 || len(r.Entries[2].Issues) != 3 || r.Entries[0].Snippet != "花灯，今天还在这里吗？" {
		t.Fatalf("%v %d %+v", e, r.changes, r.Entries)
	}
	o.Find = ".+"
	o.Replace = ""
	if _, err := process(fileIn{}, d, o, false); err == nil {
		t.Fatal("rule would erase chapters")
	}
}
func TestWorkspaceSaveIsSeparate(t *testing.T) {
	dir := t.TempDir()
	jobMu.Lock()
	old := jobData
	jobData = dir
	jobMu.Unlock()
	defer func() { jobMu.Lock(); jobData = old; jobMu.Unlock() }()
	for _, payload := range []string{`{"jobs":[]}`, `{"jobs":[{"title":"河灯"}]}`} {
		if _, e := workspace("saveWorkspace", json.RawMessage(payload)); e != nil {
			t.Fatal(e)
		}
		got, e := workspace("loadWorkspace", nil)
		if e != nil || string(got.(json.RawMessage)) != payload {
			t.Fatal(e, got)
		}
	}
	files, e := os.ReadDir(dir)
	if e != nil || len(files) != 1 || filepath.Base(files[0].Name()) != "workspace.json" {
		t.Fatal(e, files)
	}
}

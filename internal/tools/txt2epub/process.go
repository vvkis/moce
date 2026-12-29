package txt2epub

import (
	"crypto/sha256"
	"fmt"
	"moce/pkg/chapters"
	"moce/pkg/reflow"
	"regexp"
	"strings"
	"unicode/utf8"
)

type processed struct {
	chapters.Result
	native       bool
	key, warning string
	before       []string
	changes      int
}

func sourceMeta(in fileIn, d loadedDoc) (string, string) {
	title, author := guessTitle(in.Name, d.text), guessAuthor(in.Name, d.text)
	if d.book != nil {
		if d.book.Title != "" {
			title = d.book.Title
		}
		if d.book.Author != "" {
			author = d.book.Author
		}
	}
	return title, author
}
func ordered(ns []chapters.Node) []*chapters.Node {
	var out []*chapters.Node
	var walk func([]chapters.Node)
	walk = func(nodes []chapters.Node) {
		for i := range nodes {
			out = append(out, &nodes[i])
			walk(nodes[i].Children)
		}
	}
	walk(ns)
	return out
}

func process(in fileIn, d loadedDoc, opt Options, preview bool) (processed, error) {
	var p processed
	title, author := sourceMeta(in, d)
	custom := opt.ChapterPattern != chapters.DefaultChapterPattern || opt.VolumePattern != chapters.DefaultVolumePattern
	if d.book != nil && opt.ImportMode != "split" && (opt.ImportMode == "original" || !custom) {
		parts := d.book.Parts
		if opt.RemoveDupCover && len(parts) > 1 && parts[0].Title == "前言" && len(parts[0].Paragraphs) > 0 && stripLeadingMeta(strings.Join(parts[0].Paragraphs, "\n"), title, author) == "" {
			parts = parts[1:]
		}
		if len(parts) > 0 {
			p.Result = chapters.FromParts(parts, false)
			p.native = true
			p.warning = d.book.NativeWarning
		} else if opt.ImportMode == "original" {
			return p, fmt.Errorf("没有可定位的原书目录，请改用智能识别或完全重新分章")
		}
	}
	if !p.native {
		text := d.text
		if opt.RemoveDupCover {
			text = stripLeadingMeta(text, title, author)
		}
		opts := splitOptions(opt, d)
		if custom || opt.ImportMode == "split" {
			opts.Headings = nil
		}
		r, err := chapters.Split(text, opts)
		if err != nil {
			return p, err
		}
		p.Result = r
		if preview {
			opts.MergeBrokenLines = false
			opts.DropEmptyLines = false
			if d.book != nil {
				opts.DropEmptyLines = true
			}
			if before, e := chapters.Split(text, opts); e == nil && len(before.Entries) == len(r.Entries) {
				ns := ordered(chapters.ApplyEdits(before, in.TOCEdits).Nodes)
				if in.PreviewIndex >= 0 && in.PreviewIndex < len(ns) {
					p.before = ns[in.PreviewIndex].Paragraphs
				}
			}
		}
	}
	digest := sha256.New()
	digest.Write([]byte(d.text))
	for _, e := range p.Entries {
		fmt.Fprintf(digest, "\x00%d:%s", e.Level, e.Title)
	}
	p.key = fmt.Sprintf("%x", digest.Sum(nil))
	if in.SourceKey != "" && in.SourceKey != p.key {
		return p, fmt.Errorf("源文件或目录已变化，请重新识别后再排版")
	}
	if len(in.TOCEdits) > 0 {
		p.Result = chapters.ApplyEdits(p.Result, in.TOCEdits)
	}
	nodes := ordered(p.Nodes)
	if preview && in.PreviewIndex >= 0 && in.PreviewIndex < len(nodes) && p.before == nil {
		p.before = nodes[in.PreviewIndex].Paragraphs
	}
	var re *regexp.Regexp
	if opt.Find != "" {
		var err error
		re, err = regexp.Compile(opt.Find)
		if err != nil {
			return p, fmt.Errorf("清理正则无效：%w", err)
		}
		if re.MatchString("") {
			return p, fmt.Errorf("清理正则不能匹配空串")
		}
	}
	if opt.CleanAds || opt.CleanLinks || opt.CleanGroups || opt.CleanMeta || opt.CleanSpaces || opt.Punct != "" && opt.Punct != "keep" || re != nil {
		for _, n := range nodes {
			var paras []string
			marks := map[int]string{}
			for i, v := range n.Paragraphs {
				line := clean(v, opt, title, author, re)
				if strings.Contains(n.Markup[i], "<img ") {
					line = v
				}
				if line != v {
					p.changes++
					if trim(line) == "" {
						continue
					}
				} else if m := n.Markup[i]; m != "" {
					marks[len(paras)] = m
				}
				paras = append(paras, line)
			}
			if strings.TrimSpace(strings.Join(n.Paragraphs, "")) != "" && strings.TrimSpace(strings.Join(paras, "")) == "" {
				return p, fmt.Errorf("清理会删空《%s》，请调整规则", n.Title)
			}
			n.Paragraphs, n.Markup = paras, marks
		}
		p.Entries = chapters.Flatten(p.Nodes)
	}
	if !preview {
		diagnose(p.Entries, nodes)
	}
	return p, nil
}

var (
	adLine      = regexp.MustCompile(`^(?:请记住本站|本书由.{1,32}(?:整理|提供|发布)|本章未完[，,。]请点击|最新网址[:：]|手机用户请浏览|更多精彩小说请)`)
	link        = regexp.MustCompile(`(?i)(https?://|www\.)[a-z0-9./%_?=&+#~:@-]+`)
	group       = regexp.MustCompile(`(?i)^(?:欢迎加入|加入|欢迎加|加)?(?:书友|读者|粉丝|QQ|扣扣|企鹅){1,3}群.{0,14}[0-9]{5,}`)
	extraSpaces = regexp.MustCompile(`[ \t　\x{a0}]+`)
	markupLeak  = regexp.MustCompile(`(?i)<(?:\?xml|!doctype|/?(?:html|body|head|style|div|span|p|br)\b)|(?:font-size|line-height|text-indent)\s*:\s*[\d.]`)
	number      = regexp.MustCompile(`^第\s*([0-9零〇一二两三四五六七八九十百千万]+)\s*章`)
)

func clean(v string, o Options, title, author string, re *regexp.Regexp) string {
	t := trim(v)
	if o.CleanAds && adLine.MatchString(t) || o.CleanGroups && group.MatchString(t) || o.CleanMeta && (title != "" && (t == title || t == "《"+title+"》" || t == "书名："+title) || author != "" && (t == author || t == "作者："+author || t == "作者:"+author)) {
		return ""
	}
	if o.CleanLinks {
		v = link.ReplaceAllString(v, "")
	}
	if o.CleanSpaces {
		v = extraSpaces.ReplaceAllString(trim(v), " ")
	}
	if re != nil {
		v = re.ReplaceAllString(v, o.Replace)
	}
	if (o.Punct == "full" || o.Punct == "half") && !markupLeak.MatchString(v) && !link.MatchString(v) {
		from, to := ",!?;:()", "，！？；：（）"
		if o.Punct == "half" {
			from, to = to, from
		}
		dst := []rune(to)
		v = strings.Map(func(r rune) rune {
			for i, a := range []rune(from) {
				if r == a {
					return dst[i]
				}
			}
			return r
		}, v)
	}
	return v
}
func ordinal(s string) int {
	sum, part, digit := 0, 0, 0
	for _, c := range s {
		switch c {
		case '十', '百', '千':
			part += max(1, digit) * map[rune]int{'十': 10, '百': 100, '千': 1000}[c]
			digit = 0
		case '万':
			sum = (part + digit) * 10000
			part = 0
			digit = 0
		case '两':
			digit = 2
		case '〇':
			digit *= 10
		default:
			if c >= '0' && c <= '9' {
				digit = digit*10 + int(c-'0')
			} else {
				digit = digit*10 + strings.IndexRune("零一二三四五六七八九", c)/3
			}
		}
	}
	return sum + part + digit
}
func diagnose(entries []chapters.Entry, ns []*chapters.Node) {
	prev := 0
	seen := map[int]bool{}
	bodies := map[[32]byte]string{}
	for i, n := range ns {
		e := &entries[i]
		flag := func(s string) { e.Issues = append(e.Issues, s) }
		if e.Kind == "volume" {
			seen = map[int]bool{}
			prev = 0
		} else if e.Runes == 0 {
			flag("空章")
		}
		if m := number.FindStringSubmatch(n.Title); m != nil {
			num := ordinal(m[1])
			if seen[num] {
				flag("章号重复")
			} else if prev > 0 && num > prev+1 {
				flag(fmt.Sprintf("上章为第%d章，疑似缺章", prev))
			}
			seen[num] = true
			prev = num
		}
		body := strings.Join(n.Paragraphs, "\n")
		if e.Runes >= 10 {
			hash := sha256.Sum256([]byte(strings.Join(strings.Fields(body), "")))
			if other, ok := bodies[hash]; ok {
				flag("正文重复 · " + other)
			} else {
				bodies[hash] = n.Title
			}
		}
		if markupLeak.MatchString(body) {
			flag("疑似代码残留")
		}
		if strings.ContainsAny(body, "\ufffd\x00") || strings.Contains(body, "锟斤拷") {
			flag("疑似乱码")
		}
		for _, v := range n.Paragraphs {
			if strings.HasPrefix(v, "第") && utf8.RuneCountInString(v) < 50 && number.MatchString(v) && !strings.ContainsAny(v, "。！？，") {
				flag("正文疑似含章名")
				break
			}
		}
	}
}

func (t *Tool) preview(in fileIn) (any, error) {
	opt, err := normalize(in.Options)
	if err != nil {
		return nil, err
	}
	d, err := loadDocument(in)
	if err != nil {
		return nil, err
	}
	p, err := process(in, d, opt, true)
	if err != nil {
		return nil, err
	}
	ns := ordered(p.Nodes)
	if in.PreviewIndex < 0 || in.PreviewIndex >= len(ns) {
		return nil, fmt.Errorf("请选择有效章节")
	}
	n := ns[in.PreviewIndex]
	return map[string]any{"title": n.Title, "before": p.before, "after": n.Paragraphs, "changes": p.changes}, nil
}

// Compare ordered paragraphs and titles, ignoring only presentation whitespace.
func verify(filename string, data []byte, split chapters.Result) error {
	b, err := reflow.Open(filename, data)
	if err != nil {
		return fmt.Errorf("成书回读失败：%w", err)
	}
	ns := ordered(split.Nodes)
	if len(ns) != len(b.Parts) {
		return fmt.Errorf("成书目录校验未通过，预计 %d 项，回读 %d 项", len(ns), len(b.Parts))
	}
	norm := func(v string) string { return strings.Join(strings.Fields(v), " ") }
	for i, n := range ns {
		part := b.Parts[i]
		if norm(n.Title) != norm(part.Title) || part.Level != split.Entries[i].Level || norm(strings.Join(n.Paragraphs, "\n")) != norm(strings.Join(part.Paragraphs, "\n")) {
			return fmt.Errorf("成书校验未通过，请核对第 %d 项《%s》", i+1, n.Title)
		}
	}
	return nil
}

package reflow

import (
	"encoding/binary"
	"moce/pkg/chapters"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

func readVar(b []byte, pos *int) int {
	v := 0
	for i := 0; i < 5 && *pos < len(b); i++ {
		x := b[*pos]
		(*pos)++
		v = v<<7 | int(x&127)
		if x&128 != 0 {
			return v
		}
	}
	return -1
}

// Read KF8 NCX entries with a single control byte. Unknown layouts fall back
// to actual h1..h6 elements, in document order.
func kindleIndex(records [][]byte) map[int][]chapters.Heading {
	first := int(u32(records[0], 244))
	if first <= 0 || first >= len(records) {
		return nil
	}
	head := records[first]
	count := int(u32(head, 24))
	off := int(u32(head, 4))
	if count <= 0 || first+count+1 >= len(records) || off+28 > len(head) || string(head[off:off+4]) != "TAGX" || u32(head, off+8) != 1 {
		return nil
	}
	for i := 0; i < 4; i++ {
		if head[off+12+i*4] != byte(i+1) || head[off+14+i*4] != 1<<i {
			return nil
		}
	}
	result := map[int][]chapters.Heading{}
	for _, b := range records[first+1 : first+1+count] {
		idx, n := int(u32(b, 20)), int(u32(b, 24))
		if idx+4+2*n > len(b) || string(b[idx:idx+4]) != "IDXT" {
			return nil
		}
		for i := 0; i < n; i++ {
			p := int(binary.BigEndian.Uint16(b[idx+4+i*2:]))
			if p >= idx {
				return nil
			}
			p += int(b[p]) + 1
			if p >= idx || b[p]&15 != 15 {
				return nil
			}
			p++
			start := readVar(b, &p)
			readVar(b, &p)
			label := readVar(b, &p)
			depth := readVar(b, &p)
			rec := first + count + 1 + (label >> 16)
			if label < 0 || rec >= len(records) || depth < 0 || depth > 32 || start < 0 {
				return nil
			}
			c := records[rec]
			pos := label & 65535
			size := readVar(c, &pos)
			if size <= 0 || pos+size > len(c) || !utf8.Valid(c[pos:pos+size]) {
				return nil
			}
			result[start] = append(result[start], chapters.Heading{Title: string(c[pos : pos+size]), Depth: depth + 1})
		}
	}
	return result
}

var htmlStart = regexp.MustCompile(`(?i)<html\b`)
var bodyStart = regexp.MustCompile(`(?i)<body\b`)

func kindlePages(text string, recs [][]byte, image int) (string, sourceBook) {
	var s sourceBook
	s.image = func(file, src string) []byte {
		ref, _, _ := strings.Cut(src, "?")
		n, e := strconv.ParseInt(strings.TrimPrefix(ref, "kindle:embed:"), 32, 32)
		if e != nil || image < 1 || n < 1 || image+int(n) > len(recs) {
			return nil
		}
		return recs[image+int(n)-1]
	}
	index := kindleIndex(recs)
	offsets := htmlStart.FindAllStringIndex(text, -1)
	if len(offsets) == 0 {
		offsets = [][]int{{0, 0}}
	}
	var chunks []string
	for i, p := range offsets {
		end := len(text)
		if i+1 < len(offsets) {
			end = offsets[i+1][0]
		}
		raw := text[p[0]:end]
		if strings.Contains(raw, `class="coverpage"`) || strings.Contains(raw, `class="toc-item `) && strings.Contains(raw, "kindle:pos:fid:") {
			continue
		}
		file := strconv.Itoa(i)
		if start := bodyStart.FindStringIndex(raw); start != nil {
			labels := index[p[0]+start[0]]
			sort.SliceStable(labels, func(i, j int) bool { return labels[i].Depth < labels[j].Depth })
			for _, h := range labels {
				s.toc.add("", file, h.Title, h.Depth)
			}
		}
		// KF8 stores content fragments immediately after the empty skeleton.
		raw = strings.Replace(raw, "</body></html>", "", 1)
		page, _ := s.page([]byte(raw), file)
		if len(page) == 0 {
			continue
		}
		chunks = append(chunks, page.text())
		s.addPage(page, file)
	}
	return strings.Join(chunks, "\n\n"), s
}

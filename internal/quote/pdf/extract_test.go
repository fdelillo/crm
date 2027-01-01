package pdf

import (
	"bytes"
	"compress/zlib"
	"encoding/hex"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"
)

// The tests read the finished PDF back, so they check what a reader sees and not what the renderer meant to write: the text of each
// page through the ToUnicode tables of its fonts, with the place and the width of each run through the widths of the same fonts.

// run is a piece of text on a page. y grows downwards, like the page is read.
type run struct {
	x, y, size, width float64
	text              string
}

func (r run) right() float64 { return r.x + r.width }

type textPage struct{ runs []run }

// text is the page as its lines, from top to bottom.
func (p textPage) text() string {
	var b strings.Builder
	for i, r := range p.runs {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(r.text)
	}
	return b.String()
}

type pdfFont struct {
	runes  map[uint16]string
	widths map[uint16]float64
}

type pdfObject struct {
	dict   string
	stream []byte
}

var (
	objectStart = regexp.MustCompile(`(?m)^(\d+) 0 obj\n`)
	lengthEntry = regexp.MustCompile(`/Length (\d+)`)
	kidsEntry   = regexp.MustCompile(`/Kids \[([^\]]*)\]`)
	refEntry    = regexp.MustCompile(`(\d+) 0 R`)
	contentsRef = regexp.MustCompile(`/Contents\s+(\d+) 0 R`)
	fontRef     = regexp.MustCompile(`/F(\d+) (\d+) 0 R`)
	unicodeRef  = regexp.MustCompile(`/ToUnicode (\d+) 0 R`)
	childRef    = regexp.MustCompile(`/DescendantFonts \[(\d+) 0 R\]`)
	rangeEntry  = regexp.MustCompile(`<([0-9A-Fa-f]{4})><([0-9A-Fa-f]{4})><([0-9A-Fa-f]+)>`)
	widthEntry  = regexp.MustCompile(`(\d+)\s*\[\s*(\d+)\s*\]`)
	imageEntry  = regexp.MustCompile(`([\d.]+) 0 0\s+([\d.]+) ([\d.]+) ([\d.]+) cm /I\d+ Do`)
	runEntry    = regexp.MustCompile(`(?s)BT\n([\d.-]+) ([\d.-]+) TD\n/F(\d+) ([\d.]+) Tf.*?\[<([0-9A-Fa-f]*)>\] TJ\nET`)
)

func parseObjects(t testing.TB, data []byte) map[int]pdfObject {
	t.Helper()
	objects := map[int]pdfObject{}
	for at := 0; ; {
		m := objectStart.FindSubmatchIndex(data[at:])
		if m == nil {
			return objects
		}
		id, _ := strconv.Atoi(string(data[at+m[2] : at+m[3]]))
		rest := data[at+m[1]:]
		end := bytes.Index(rest, []byte("endobj"))
		if end < 0 {
			t.Fatalf("object %d has no end", id)
		}
		obj := pdfObject{dict: string(rest[:end])}
		if s := bytes.Index(rest[:end], []byte("stream\n")); s >= 0 {
			obj.dict = string(rest[:s])
			length := lengthEntry.FindStringSubmatch(obj.dict)
			if length == nil {
				t.Fatalf("stream %d has no length", id)
			}
			n, _ := strconv.Atoi(length[1])
			obj.stream = rest[s+len("stream\n") : s+len("stream\n")+n]
			end = s + len("stream\n") + n
			if strings.Contains(obj.dict, "/FlateDecode") && !strings.Contains(obj.dict, "/Image") {
				zr, err := zlib.NewReader(bytes.NewReader(obj.stream))
				if err != nil {
					t.Fatalf("stream %d: %v", id, err)
				}
				if obj.stream, err = io.ReadAll(zr); err != nil {
					t.Fatalf("stream %d: %v", id, err)
				}
			}
		}
		objects[id] = obj
		at += m[1] + end
	}
}

func decodeUTF16(t testing.TB, digits string) string {
	t.Helper()
	raw, err := hex.DecodeString(digits)
	if err != nil {
		t.Fatal(err)
	}
	units := make([]uint16, len(raw)/2)
	for i := range units {
		units[i] = uint16(raw[2*i])<<8 | uint16(raw[2*i+1])
	}
	return string(utf16.Decode(units))
}

func parseFont(t testing.TB, objects map[int]pdfObject, id int) pdfFont {
	t.Helper()
	ref := func(re *regexp.Regexp) pdfObject {
		m := re.FindStringSubmatch(objects[id].dict)
		if m == nil {
			t.Fatalf("font %d has no %s:\n%s", id, re, objects[id].dict)
		}
		n, _ := strconv.Atoi(m[1])
		return objects[n]
	}
	font := pdfFont{runes: map[uint16]string{}, widths: map[uint16]float64{}}
	for _, m := range rangeEntry.FindAllStringSubmatch(string(ref(unicodeRef).stream), -1) {
		glyph, _ := strconv.ParseUint(m[1], 16, 16)
		font.runes[uint16(glyph)] = decodeUTF16(t, m[3])
	}
	_, table, _ := strings.Cut(ref(childRef).dict, "/W")
	for _, m := range widthEntry.FindAllStringSubmatch(table, -1) {
		glyph, _ := strconv.ParseUint(m[1], 10, 16)
		font.widths[uint16(glyph)], _ = strconv.ParseFloat(m[2], 64)
	}
	return font
}

// readPDF gives the pages of a document with their text. A glyph that its font cannot turn into text is a failure of the test.
func readPDF(t testing.TB, data []byte) []textPage {
	t.Helper()
	objects := parseObjects(t, data)
	fonts := map[string]pdfFont{}
	var kids []string
	for _, obj := range objects {
		if strings.Contains(obj.dict, "/ProcSet") && strings.Contains(obj.dict, "/Font") {
			for _, m := range fontRef.FindAllStringSubmatch(obj.dict, -1) {
				id, _ := strconv.Atoi(m[2])
				fonts[m[1]] = parseFont(t, objects, id)
			}
		}
		if m := kidsEntry.FindStringSubmatch(obj.dict); m != nil {
			for _, r := range refEntry.FindAllStringSubmatch(m[1], -1) {
				kids = append(kids, r[1])
			}
		}
	}
	pages := make([]textPage, len(kids))
	for i, kid := range kids {
		id, _ := strconv.Atoi(kid)
		contents := contentsRef.FindStringSubmatch(objects[id].dict)
		if contents == nil {
			t.Fatalf("page %d has no contents", i+1)
		}
		id, _ = strconv.Atoi(contents[1])
		stream := string(objects[id].stream)
		found := runEntry.FindAllStringSubmatch(stream, -1)
		if want := strings.Count(stream, "BT\n"); len(found) != want {
			t.Fatalf("page %d: %d runs read of %d", i+1, len(found), want)
		}
		for _, m := range found {
			r := run{}
			r.x, _ = strconv.ParseFloat(m[1], 64)
			y, _ := strconv.ParseFloat(m[2], 64)
			r.y = pageHeight - y
			r.size, _ = strconv.ParseFloat(m[4], 64)
			font := fonts[m[3]]
			for g := 0; g < len(m[5]); g += 4 {
				glyph, _ := strconv.ParseUint(m[5][g:g+4], 16, 16)
				text, ok := font.runes[uint16(glyph)]
				if !ok {
					t.Fatalf("page %d: glyph %04X has no text", i+1, glyph)
				}
				r.text += text
				r.width += font.widths[uint16(glyph)] * r.size / 1000
			}
			pages[i].runs = append(pages[i].runs, r)
		}
	}
	return pages
}

// wholeText is the text of every page with its lines joined by one space, to look for a sentence the document broke in lines.
func wholeText(pages []textPage) string {
	parts := make([]string, len(pages))
	for i, p := range pages {
		parts[i] = p.text()
	}
	return strings.Join(strings.Fields(strings.ReplaceAll(strings.Join(parts, "\n"), "\u00a0", " ")), " ")
}

// layoutProblems are the runs that leave the page or its margins, and those that fall over another.
func layoutProblems(pages []textPage) []string {
	const slack = 0.75 // of a point: the widths of the PDF are whole thousandths and its coordinates have two decimals
	var problems []string
	for n, p := range pages {
		for i, a := range p.runs {
			if a.x < marginX-slack || a.right() > marginX+contentWidth+slack || a.y-a.size < 0 || a.y > pageHeight {
				problems = append(problems, fmt.Sprintf("page %d: %q is outside the margins (x %.1f to %.1f, y %.1f)", n+1, a.text, a.x, a.right(), a.y))
			}
			for _, b := range p.runs[i+1:] {
				if strings.TrimSpace(a.text) == "" || strings.TrimSpace(b.text) == "" {
					continue
				}
				apart := a.right() <= b.x+slack || b.right() <= a.x+slack
				// Two lines do not touch when their baselines are at least a letter of the lower one apart.
				lower := b
				if a.y > b.y {
					lower = a
				}
				if distance := max(a.y-b.y, b.y-a.y); !apart && distance < lower.size {
					problems = append(problems, fmt.Sprintf("page %d: %q is over %q", n+1, a.text, b.text))
				}
			}
		}
	}
	return problems
}

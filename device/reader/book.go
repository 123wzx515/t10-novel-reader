package reader

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/image/math/fixed"
)

const (
	ScreenW = 960
	ScreenH = 240

	TextLeft   = 32
	TextRight  = 32
	TextTop    = 12
	TextBottom = 12

	DefaultFontSize   = 24
	DefaultLineGap    = 1
	DefaultFontWeight = 2 // 0 regular, 1 medium, 2 bold
	MinFontSize       = 14
	MaxFontSize       = 30
	MinLineGap        = 0
	MaxLineGap        = 12
	MinFontWeight     = 0
	MaxFontWeight     = 2
)

// Settings are the reading preferences persisted on the pen.
type Settings struct {
	FontSize int
	LineGap  int
	Weight   int // 0 regular, 1 medium, 2 bold
	Night    bool
}

func clampSettings(s Settings) Settings {
	if s.FontSize < MinFontSize {
		s.FontSize = MinFontSize
	}
	if s.FontSize > MaxFontSize {
		s.FontSize = MaxFontSize
	}
	if s.LineGap < MinLineGap {
		s.LineGap = MinLineGap
	}
	if s.LineGap > MaxLineGap {
		s.LineGap = MaxLineGap
	}
	if s.Weight < MinFontWeight {
		s.Weight = MinFontWeight
	}
	if s.Weight > MaxFontWeight {
		s.Weight = MaxFontWeight
	}
	return s
}

// LibraryEntry is one item in the pen's bookshelf.
type LibraryEntry struct {
	ID     string
	Title  string
	Author string
	Chars  int
	Bytes  int
}

// Paragraph is one non-empty source line with its global rune offset.
type Paragraph struct {
	Start   int
	Runes   []rune
	Heading bool
}

// Line is one visual line of a page. Start is its global rune offset and
// Indent is the left indent in pixels (used for paragraph first lines).
type Line struct {
	Runes   []rune
	Start   int
	Indent  int
	Center  bool
	Heading bool
}

// Page is a group of visual lines. Start is the global rune offset of the
// first character on the page, which is what we persist as reading progress.
type Page struct {
	Start int
	Lines []Line
}

// Book is a parsed and paginated TXT book.
type Book struct {
	ID         string
	Title      string
	Author     string
	Chars      int
	Pages      []Page
	LineHeight int
	Ascent     int
	Lines      int

	// The current layout shares its rune and line storage with the source
	// paragraphs. Changing the line gap only needs new page boundaries.
	source     os.FileInfo
	paragraphs []Paragraph
	lines      []Line
	fontSize   int
}

var chapterRe = regexp.MustCompile(`^(第[0-9０-９零〇一二三四五六七八九十百千万两]+[章回节卷集部篇]|序章|楔子|引子|尾声|后记|番外)`)

func validID(id string) bool {
	if id == "" || len(id) > 64 {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '-' {
			continue
		}
		return false
	}
	return true
}

func settingsPath(dir string) string { return filepath.Join(dir, "settings") }
func libraryPath(dir string) string  { return filepath.Join(dir, "library.tsv") }
func booksDir(dir string) string     { return filepath.Join(dir, "books") }
func bookPath(dir, id string) string { return filepath.Join(booksDir(dir), id+".txt") }
func posPath(dir, id string) string  { return filepath.Join(booksDir(dir), id+".pos") }

func LoadSettings(dir string) Settings {
	s := Settings{FontSize: DefaultFontSize, LineGap: DefaultLineGap, Weight: DefaultFontWeight}
	b, err := os.ReadFile(settingsPath(dir))
	if err != nil {
		return s
	}
	for _, line := range strings.Split(string(b), "\n") {
		kv := strings.SplitN(strings.TrimSpace(line), "=", 2)
		if len(kv) != 2 {
			continue
		}
		key := strings.TrimSpace(kv[0])
		val := strings.TrimSpace(kv[1])
		if key == "night" {
			s.Night = val == "1" || strings.EqualFold(val, "true") || strings.EqualFold(val, "yes")
			continue
		}
		v, err := strconv.Atoi(val)
		if err != nil {
			continue
		}
		switch key {
		case "font_size":
			s.FontSize = v
		case "line_gap":
			s.LineGap = v
		case "font_weight":
			s.Weight = v
		}
	}
	return clampSettings(s)
}

func SaveSettings(dir string, s Settings) error {
	s = clampSettings(s)
	night := 0
	if s.Night {
		night = 1
	}
	body := fmt.Sprintf("font_size=%d\nline_gap=%d\nfont_weight=%d\nnight=%d\n", s.FontSize, s.LineGap, s.Weight, night)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return os.WriteFile(settingsPath(dir), []byte(body), 0644)
}

// LoadLibrary reads library.tsv and also picks up any manually copied TXT
// files that are not listed in it.
func LoadLibrary(dir string) []LibraryEntry {
	var out []LibraryEntry
	seen := make(map[string]bool)

	if b, err := os.ReadFile(libraryPath(dir)); err == nil {
		for _, raw := range strings.Split(string(b), "\n") {
			line := strings.TrimRight(raw, "\r")
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			fields := strings.Split(line, "\t")
			if len(fields) < 1 {
				continue
			}
			id := strings.TrimSpace(fields[0])
			if !validID(id) || seen[id] {
				continue
			}
			title := ""
			author := ""
			chars := 0
			bytes := 0
			if len(fields) > 1 {
				title = strings.TrimSpace(fields[1])
			}
			if len(fields) > 2 {
				author = strings.TrimSpace(fields[2])
			}
			if len(fields) > 3 {
				chars, _ = strconv.Atoi(strings.TrimSpace(fields[3]))
			}
			if len(fields) > 4 {
				bytes, _ = strconv.Atoi(strings.TrimSpace(fields[4]))
			}
			if _, err := os.Stat(bookPath(dir, id)); err != nil {
				continue
			}
			if title == "" {
				title = id
			}
			out = append(out, LibraryEntry{ID: id, Title: title, Author: author, Chars: chars, Bytes: bytes})
			seen[id] = true
		}
	}

	entries, _ := os.ReadDir(booksDir(dir))
	var extra []LibraryEntry
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".txt") {
			continue
		}
		id := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		if !validID(id) || seen[id] {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		title := id
		if raw, err := os.ReadFile(bookPath(dir, id)); err == nil {
			chars := scanParagraphs(string(raw), func(start int, text string) {
				if start == 0 && utf8.RuneCountInString(text) <= 40 {
					title = text
				}
			})
			extra = append(extra, LibraryEntry{ID: id, Title: title, Author: "", Chars: chars, Bytes: int(info.Size())})
		}
		seen[id] = true
	}
	sort.Slice(extra, func(i, j int) bool { return extra[i].Title < extra[j].Title })
	out = append(out, extra...)
	return out
}

// ReadProgress returns the saved rune offset for a book.
func ReadProgress(dir, id string) int {
	b, err := os.ReadFile(posPath(dir, id))
	if err != nil {
		return 0
	}
	v, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil || v < 0 {
		return 0
	}
	return v
}

func SaveProgress(dir, id string, pos int) error {
	if pos < 0 {
		pos = 0
	}
	return os.WriteFile(posPath(dir, id), []byte(strconv.Itoa(pos)), 0644)
}

func isASCIIWordRune(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '\''
}

func isOpeningPunct(r rune) bool {
	return strings.ContainsRune("“‘（《「『【〔〈", r)
}

func isClosingPunct(r rune) bool {
	return strings.ContainsRune("，。！？；：、”’）》」』】〕〉…—", r)
}

// wrapParagraph measures one token at a time. A token is a single rune
// except for ASCII words, which must stay together even if wider than a line.
func wrapParagraph(lines []Line, p Paragraph, face *FaceInfo, firstIndent int, maxWidth fixed.Int26_6) []Line {
	runes := p.Runes
	indent := firstIndent
	if p.Heading {
		indent = 0
	}
	for i := 0; i < len(runes); {
		// Do not start a line with ASCII spaces.
		for i < len(runes) && runes[i] == ' ' {
			i++
		}
		if i == len(runes) {
			break
		}

		start := i
		limit := max(maxWidth-fixed.I(indent), fixed.I(face.Size*4))
		var width fixed.Int26_6
		for i < len(runes) {
			r := runes[i]
			j := i + 1
			tokenWidth := face.Advance(r)
			if isASCIIWordRune(r) {
				for j < len(runes) && isASCIIWordRune(runes[j]) {
					tokenWidth += face.Advance(runes[j])
					j++
				}
			}
			// Always take the first token. Allow closing punctuation to
			// hang slightly past the right margin.
			if i > start && width+tokenWidth > limit {
				if !isClosingPunct(r) || width+tokenWidth > limit+fixed.I(face.Size*5/4) {
					break
				}
			}
			width += tokenWidth
			i = j
		}

		// Carry opening punctuation to the next line, leaving at least
		// one token on this line. Each such mark is a single-rune token.
		for i > start+1 && i < len(runes) && isOpeningPunct(runes[i-1]) {
			i--
		}
		end := i
		for end > start && runes[end-1] == ' ' {
			end--
		}
		lines = append(lines, Line{
			Runes:   runes[start:end:end],
			Start:   p.Start + start,
			Indent:  indent,
			Center:  p.Heading,
			Heading: p.Heading,
		})
		indent = 0
	}
	return lines
}

// scanParagraphs uses the same rune offsets for manual TXT entries on the
// shelf and for page starts. Only one separator between paragraphs counts.
func scanParagraphs(text string, visit func(start int, text string)) int {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	text = strings.TrimPrefix(text, "\ufeff")
	chars := 0
	for text != "" {
		var line string
		line, text, _ = strings.Cut(text, "\n")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if chars > 0 {
			chars++
		}
		visit(chars, line)
		chars += utf8.RuneCountInString(line)
	}
	return chars
}

// BuildBook parses raw UTF-8 text and paginates it for the given face/settings.
func BuildBook(id, title, author string, raw []byte, face *FaceInfo, settings Settings) (*Book, error) {
	b := Book{ID: id, Title: title, Author: author}
	b.Chars = scanParagraphs(string(raw), func(start int, text string) {
		r := []rune(text)
		heading := len(r) <= 32 && chapterRe.MatchString(text)
		b.paragraphs = append(b.paragraphs, Paragraph{Start: start, Runes: r, Heading: heading})
	})
	if len(b.paragraphs) == 0 {
		return nil, fmt.Errorf("书里没有可读内容")
	}
	return b.relayout(face, settings), nil
}

// relayoutFromFile reuses only the open book. A transfer may have replaced
// the TXT or updated it in place since the last successful read.
func (b *Book) relayoutFromFile(path string, face *FaceInfo, settings Settings) (*Book, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if old := b.source; old != nil && os.SameFile(old, info) &&
		old.Size() == info.Size() && old.ModTime().Equal(info.ModTime()) {
		return b.relayout(face, settings), nil
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	book, err := BuildBook(b.ID, b.Title, b.Author, raw, face, settings)
	if err != nil {
		return nil, err
	}
	book.source = info
	return book, nil
}

// relayout returns a fresh book sharing the parsed text. Reuse line breaks
// when only spacing changes, without modifying any previously returned pages.
func (b Book) relayout(face *FaceInfo, settings Settings) *Book {
	if b.lines == nil || b.fontSize != settings.FontSize {
		b.fontSize = settings.FontSize
		const textWidth = ScreenW - TextLeft - TextRight
		// Estimate one line per paragraph plus full-width lines of CJK text.
		charsPerLine := textWidth / clampSettings(settings).FontSize
		b.lines = make([]Line, 0, len(b.paragraphs)+b.Chars/charsPerLine)
		for _, p := range b.paragraphs {
			b.lines = wrapParagraph(b.lines, p, face, b.fontSize*2, fixed.I(textWidth))
		}
	}

	// 行距是字体自然行高之外的额外间距。Noto Sans SC 的自然行高本身已经
	// 包含合理的内边距，这样调节行距时能立刻看到变化。
	b.LineHeight = max(1, face.Height+settings.LineGap)
	b.Ascent = face.Ascent
	b.Lines = len(b.lines)
	linesPerPage := max(1, (ScreenH-TextTop-TextBottom)/b.LineHeight)
	b.Pages = make([]Page, 0, (b.Lines+linesPerPage-1)/linesPerPage)
	for i := 0; i < b.Lines; i += linesPerPage {
		end := min(i+linesPerPage, b.Lines)
		b.Pages = append(b.Pages, Page{Start: b.lines[i].Start, Lines: b.lines[i:end:end]})
	}
	return &b
}

// PageForRune returns the page containing the given rune offset.
func (b *Book) PageForRune(runePos int) int {
	if len(b.Pages) == 0 {
		return 0
	}
	if runePos <= b.Pages[0].Start {
		return 0
	}
	lo, hi := 0, len(b.Pages)-1
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if b.Pages[mid].Start <= runePos {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return lo
}

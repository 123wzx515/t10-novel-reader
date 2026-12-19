package reader

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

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
}

var chapterRe = regexp.MustCompile(`^(第[0-9０-９零〇一二三四五六七八九十百千万两]+[章回节卷集部篇]|序章|楔子|引子|尾声|后记|番外)`)

func isHeading(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" || len([]rune(s)) > 32 {
		return false
	}
	return chapterRe.MatchString(s)
}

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
			title = guessTitle(string(raw), id)
			chars := len([]rune(string(raw)))
			extra = append(extra, LibraryEntry{ID: id, Title: title, Author: "", Chars: chars, Bytes: int(info.Size())})
		}
		seen[id] = true
	}
	sort.Slice(extra, func(i, j int) bool { return extra[i].Title < extra[j].Title })
	out = append(out, extra...)
	return out
}

func guessTitle(raw, fallback string) string {
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	for _, ln := range lines {
		t := strings.TrimSpace(ln)
		if t == "" {
			continue
		}
		r := []rune(t)
		if len(r) <= 40 {
			return t
		}
		break
	}
	return fallback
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

type token struct {
	start int
	runes []rune
	width fixed.Int26_6
}

func tokenize(runes []rune, face *FaceInfo) []token {
	var toks []token
	for i := 0; i < len(runes); {
		j := i + 1
		if isASCIIWordRune(runes[i]) {
			for j < len(runes) && isASCIIWordRune(runes[j]) {
				j++
			}
		}
		var w fixed.Int26_6
		for k := i; k < j; k++ {
			w += face.Advance(runes[k])
		}
		toks = append(toks, token{start: i, runes: runes[i:j], width: w})
		i = j
	}
	return toks
}

// wrapParagraph breaks one paragraph into visual lines.
func wrapParagraph(p Paragraph, face *FaceInfo, firstIndent int, maxWidth fixed.Int26_6, heading bool) []Line {
	toks := tokenize(p.Runes, face)
	if len(toks) == 0 {
		return nil
	}
	var lines []Line
	ti := 0
	first := true
	for ti < len(toks) {
		// Do not start a line with ASCII spaces.
		for ti < len(toks) && len(toks[ti].runes) == 1 && toks[ti].runes[0] == ' ' {
			ti++
		}
		if ti >= len(toks) {
			break
		}
		startTi := ti
		indent := 0
		if first && !heading {
			indent = firstIndent
		}
		limit := maxWidth - fixed.I(indent)
		if limit < fixed.I(face.Size*4) {
			limit = fixed.I(face.Size * 4)
		}
		width := fixed.Int26_6(0)
		var lineToks []token
		for ti < len(toks) {
			tok := toks[ti]
			if len(lineToks) > 0 && width+tok.width > limit {
				// Let one closing punctuation mark hang past the margin.
				if isClosingPunct(tok.runes[0]) && width+tok.width <= limit+fixed.I(face.Size*5/4) {
					lineToks = append(lineToks, tok)
					width += tok.width
					ti++
					continue
				}
				break
			}
			lineToks = append(lineToks, tok)
			width += tok.width
			ti++
		}
		// If the line ends with an opening quote/bracket and more text follows,
		// carry it to the next line.
		for len(lineToks) > 1 && ti < len(toks) {
			last := lineToks[len(lineToks)-1]
			if len(last.runes) == 1 && isOpeningPunct(last.runes[0]) {
				lineToks = lineToks[:len(lineToks)-1]
				width -= last.width
				ti--
			} else {
				break
			}
		}
		// Trim trailing ASCII spaces.
		for len(lineToks) > 0 {
			last := lineToks[len(lineToks)-1]
			if len(last.runes) == 1 && last.runes[0] == ' ' {
				lineToks = lineToks[:len(lineToks)-1]
				width -= last.width
			} else {
				break
			}
		}
		if len(lineToks) == 0 {
			// Extremely wide token; make progress so we cannot loop forever.
			tok := toks[ti]
			lineToks = []token{tok}
			width = tok.width
			startTi = ti
			ti++
		}
		var lr []rune
		for _, t := range lineToks {
			lr = append(lr, t.runes...)
		}
		lines = append(lines, Line{
			Runes:   lr,
			Start:   p.Start + toks[startTi].start,
			Indent:  indent,
			Center:  heading,
			Heading: heading,
		})
		first = false
	}
	return lines
}

// BuildBook parses raw UTF-8 text and paginates it for the given face/settings.
func BuildBook(id, title, author string, raw []byte, face *FaceInfo, settings Settings) (*Book, error) {
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	text = strings.TrimPrefix(text, "\ufeff")

	var paras []Paragraph
	total := 0
	for _, line := range strings.Split(text, "\n") {
		t := strings.TrimSpace(line)
		if t == "" {
			continue
		}
		r := []rune(t)
		paras = append(paras, Paragraph{Start: total, Runes: r, Heading: isHeading(t)})
		total += len(r) + 1
	}
	if len(paras) == 0 {
		return nil, fmt.Errorf("书里没有可读内容")
	}
	chars := total - 1
	if chars < 1 {
		chars = 1
	}

	// 行距是字体自然行高之外的额外间距。Noto Sans SC 的自然行高本身已经
	// 包含合理的内边距，这样调节行距时能立刻看到变化。
	lineHeight := face.Height + settings.LineGap
	if lineHeight < 1 {
		lineHeight = 1
	}
	maxWidth := fixed.I(ScreenW - TextLeft - TextRight)
	firstIndent := settings.FontSize * 2

	var allLines []Line
	for _, p := range paras {
		allLines = append(allLines, wrapParagraph(p, face, firstIndent, maxWidth, p.Heading)...)
	}
	if len(allLines) == 0 {
		return nil, fmt.Errorf("书里没有可读内容")
	}

	textH := ScreenH - TextTop - TextBottom
	linesPerPage := textH / lineHeight
	if linesPerPage < 1 {
		linesPerPage = 1
	}
	var pages []Page
	for i := 0; i < len(allLines); i += linesPerPage {
		end := i + linesPerPage
		if end > len(allLines) {
			end = len(allLines)
		}
		lines := allLines[i:end]
		pages = append(pages, Page{Start: lines[0].Start, Lines: lines})
	}
	return &Book{
		ID:         id,
		Title:      title,
		Author:     author,
		Chars:      chars,
		Pages:      pages,
		LineHeight: lineHeight,
		Ascent:     face.Ascent,
		Lines:      len(allLines),
	}, nil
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

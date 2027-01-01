package reader

import (
	"reflect"
	"strings"
	"testing"
)

// Captured with BuildBook at 1e9f5b6 and the embedded font. Keep the
// expected lines independent of both wrapParagraph and relayout.
func TestLayoutGolden(t *testing.T) {
	fonts, err := NewFontSet()
	if err != nil {
		t.Fatal(err)
	}
	face, err := fonts.Face(24)
	if err != nil {
		t.Fatal(err)
	}
	raw := "\ufeff第一章 远行\r\n\r\n  " + strings.Repeat("甲", 34) + "《夜车》到了。\r" +
		strings.Repeat("乙", 35) + "，下一站。\n" +
		strings.Repeat("丙", 34) + "  Don't stop.  \n尾声\n回家。"
	book, err := BuildBook("sample", "", "", []byte(raw), face, Settings{FontSize: 24, LineGap: 1})
	if err != nil {
		t.Fatal(err)
	}
	want := []Page{
		{Start: 0, Lines: []Line{
			{Start: 0, Runes: []rune("第一章 远行"), Center: true, Heading: true},
			{Start: 7, Runes: []rune(strings.Repeat("甲", 34)), Indent: 48},
			{Start: 41, Runes: []rune("《夜车》到了。")},
			{Start: 49, Runes: []rune(strings.Repeat("乙", 35) + "，"), Indent: 48},
			{Start: 85, Runes: []rune("下一站。")},
			{Start: 90, Runes: []rune(strings.Repeat("丙", 34)), Indent: 48},
		}},
		{Start: 126, Lines: []Line{
			{Start: 126, Runes: []rune("Don't stop.")},
			{Start: 138, Runes: []rune("尾声"), Center: true, Heading: true},
			{Start: 141, Runes: []rune("回家。"), Indent: 48},
		}},
	}
	if book.Chars != 144 || book.Lines != 9 || len(book.Pages) != len(want) {
		t.Fatalf("got %d characters, %d lines, %d pages; want 144, 9, 2", book.Chars, book.Lines, len(book.Pages))
	}
	for i, page := range want {
		got := book.Pages[i]
		if got.Start != page.Start || len(got.Lines) != len(page.Lines) {
			t.Fatalf("page %d: got start %d, %d lines; want %d, %d", i+1, got.Start, len(got.Lines), page.Start, len(page.Lines))
		}
		for j, line := range page.Lines {
			if l := got.Lines[j]; !reflect.DeepEqual(l, line) {
				t.Errorf("page %d line %d: got %q at %d (%d,%t,%t), want %q at %d (%d,%t,%t)",
					i+1, j+1, string(l.Runes), l.Start, l.Indent, l.Center, l.Heading,
					string(line.Runes), line.Start, line.Indent, line.Center, line.Heading)
			}
		}
	}
}

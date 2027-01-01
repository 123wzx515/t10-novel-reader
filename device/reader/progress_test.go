package reader

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeLongTestBook(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "books"), 0755); err != nil {
		t.Fatalf("mkdir books: %v", err)
	}
	var b strings.Builder
	for i := 0; i < 90; i++ {
		fmt.Fprintf(&b, "第%d段：%s\n", i, strings.Repeat("这是一段用来检查字号和行距调整后阅读位置是否稳定的测试文字。", 4))
	}
	if err := os.WriteFile(filepath.Join(dir, "books", "b_progress.txt"), []byte(b.String()), 0644); err != nil {
		t.Fatalf("write book: %v", err)
	}
}

func TestRelayoutKeepsReadingAnchor(t *testing.T) {
	dir := t.TempDir()
	writeLongTestBook(t, dir)
	app, err := NewApp(dir, false)
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	if !app.OpenBook("b_progress") {
		t.Fatalf("OpenBook: %s", app.Notice)
	}
	if len(app.Book.Pages) < 8 {
		t.Fatalf("test book has only %d pages, need at least 8", len(app.Book.Pages))
	}

	app.SetPage(4)
	anchor := app.anchor
	if anchor == 0 || anchor != app.Book.Pages[4].Start {
		t.Fatalf("after SetPage(4) anchor = %d, want page start %d", anchor, app.Book.Pages[4].Start)
	}

	steps := []struct {
		name string
		do   func()
	}{
		{"font+", func() { app.ChangeFont(1) }},
		{"font-", func() { app.ChangeFont(-1) }},
		{"gap+", func() { app.ChangeGap(1) }},
		{"gap-", func() { app.ChangeGap(-1) }},
	}
	for _, st := range steps {
		st.do()
		if app.anchor != anchor {
			t.Fatalf("%s moved anchor to %d, want %d", st.name, app.anchor, anchor)
		}
		want := app.Book.PageForRune(anchor)
		if app.Page != want {
			t.Fatalf("%s shows page %d, want page %d containing anchor %d", st.name, app.Page, want, anchor)
		}
		if app.Book.Pages[app.Page].Start > anchor {
			t.Fatalf("%s page start %d is after anchor %d", st.name, app.Book.Pages[app.Page].Start, anchor)
		}
	}
	if app.Page != 4 {
		t.Fatalf("after a full round of font/gap changes page = %d, want 4 (no backwards drift)", app.Page)
	}

	// Page turns move the anchor to the start of the page being shown.
	app.nextPage()
	if app.anchor != app.Book.Pages[5].Start {
		t.Fatalf("nextPage anchor = %d, want page 5 start %d", app.anchor, app.Book.Pages[5].Start)
	}
	app.prevPage()
	if app.anchor != app.Book.Pages[4].Start {
		t.Fatalf("prevPage anchor = %d, want page 4 start %d", app.anchor, app.Book.Pages[4].Start)
	}

	// The anchor survives saving, closing the book and reopening it.
	app.Save()
	reopened, err := NewApp(dir, false)
	if err != nil {
		t.Fatalf("NewApp after save: %v", err)
	}
	if !reopened.OpenBook("b_progress") {
		t.Fatalf("reopen: %s", reopened.Notice)
	}
	if reopened.anchor != anchor {
		t.Fatalf("reopened anchor = %d, want %d", reopened.anchor, anchor)
	}
	if reopened.Page != reopened.Book.PageForRune(anchor) {
		t.Fatalf("reopened page = %d, want %d", reopened.Page, reopened.Book.PageForRune(anchor))
	}
}

func TestShelfRoundTripKeepsReadingPosition(t *testing.T) {
	dir := t.TempDir()
	writeLongTestBook(t, dir)
	app, err := NewApp(dir, false)
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	if !app.OpenBook("b_progress") {
		t.Fatalf("OpenBook: %s", app.Notice)
	}
	app.SetPage(3)
	wantPage := app.Page
	wantAnchor := app.anchor

	app.ShowShelf()
	app.ReturnToReading()
	if app.Page != wantPage || app.anchor != wantAnchor {
		t.Fatalf("shelf round trip moved position: page=%d (want %d) anchor=%d (want %d)",
			app.Page, wantPage, app.anchor, wantAnchor)
	}
}

func TestManualBookShelfUsesReadingOffsets(t *testing.T) {
	// On disk the BOM, padding, blank lines and CRLF take space, but they
	// don't count towards the offsets saved by the reader.
	raw := []byte("\ufeff" + strings.Repeat("    过桥后向左转。  \r\n\r\n", 120))
	app := openRelayoutBook(t, raw)
	app.SetPage(10)
	pos := app.anchor
	want := app.EntryPercent(app.Library[0])
	app.ChangeGap(1)
	app.ShowShelf()
	entry := app.Library[0]
	if entry.Chars != app.Book.Chars || app.EntryPercent(entry) != want {
		t.Fatalf("shelf reports %d%% (%d chars), want %d%% (%d chars)", app.EntryPercent(entry), entry.Chars, want, app.Book.Chars)
	}
	app.ReturnToReading()
	if app.anchor != pos || app.Page != app.Book.PageForRune(pos) {
		t.Fatal("shelf round trip changed the restored position")
	}
}

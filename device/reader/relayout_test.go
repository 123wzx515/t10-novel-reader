package reader

import (
	"bytes"
	"os"
	"reflect"
	"strings"
	"testing"
)

func openRelayoutBook(t *testing.T, raw []byte) *App {
	t.Helper()
	app, err := NewApp(t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bookPath(app.Dir, "mixed"), raw, 0644); err != nil {
		t.Fatal(err)
	}
	app.ReloadLibrary()
	if !app.OpenBook("mixed") {
		t.Fatal(app.Notice)
	}
	return app
}

func TestRelayoutMatchesFreshBook(t *testing.T) {
	text := "第一章 远行\r\n\r\n  “今天  10:30 出发！”（Don't be late.）\r\n" +
		strings.Repeat("过桥后向左转，沿着《旧城地图》上的路线走……", 6) +
		"  " + strings.Repeat("ABC123", 24) + "。\r\n"
	raw := []byte("\ufeff" + strings.Repeat(text, 12))
	app := openRelayoutBook(t, raw)
	app.SetPage(len(app.Book.Pages) / 2)
	anchor := app.anchor

	check := func() {
		t.Helper()
		face, err := app.Fonts.Face(app.Settings.FontSize)
		if err != nil {
			t.Fatal(err)
		}
		got := app.Book
		want, err := BuildBook(got.ID, got.Title, got.Author, raw, face, app.Settings)
		if err != nil {
			t.Fatal(err)
		}
		if got.Chars != want.Chars || got.Lines != want.Lines || got.LineHeight != want.LineHeight ||
			got.Ascent != want.Ascent || len(got.Pages) != len(want.Pages) {
			t.Fatalf("layout metrics differ from a fresh build at %+v", app.Settings)
		}
		for i := range want.Pages {
			if !reflect.DeepEqual(got.Pages[i], want.Pages[i]) {
				t.Fatalf("page %d differs from a fresh build at %+v", i, app.Settings)
			}
		}
		if app.anchor != anchor || ReadProgress(app.Dir, got.ID) != anchor || app.Page != want.PageForRune(anchor) {
			t.Fatalf("lost reading position %d at %+v", anchor, app.Settings)
		}
	}

	app.ChangeGap(MaxLineGap)
	check()
	app.ChangeFont(MinFontSize - app.Settings.FontSize)
	check()
	app.ChangeGap(-MaxLineGap)
	check()
	app.ChangeFont(MaxFontSize - app.Settings.FontSize)
	check()
	app.ChangeGap(1)
	check()
}

func TestRelayoutReloadsChangedBook(t *testing.T) {
	app := openRelayoutBook(t, []byte("第一章\n旧内容"))
	path := bookPath(app.Dir, app.Book.ID)
	// Change the byte count even on filesystems with coarse timestamps.
	if err := os.WriteFile(path, []byte("第一章\n更新后的内容"), 0644); err != nil {
		t.Fatal(err)
	}
	app.ChangeGap(1)
	if got := string(app.Book.Pages[0].Lines[1].Runes); got != "更新后的内容" {
		t.Fatalf("after replacement got %q, want 更新后的内容", got)
	}
}

func TestFailedRelayoutKeepsSettingsAndPosition(t *testing.T) {
	raw := []byte(strings.Repeat("过桥后向左转。\n", 120))
	app := openRelayoutBook(t, raw)
	app.SetPage(10)
	before, book, page, anchor := app.Settings, app.Book, app.Page, app.anchor
	path := bookPath(app.Dir, book.ID)
	if err := SaveSettings(app.Dir, before); err != nil {
		t.Fatal(err)
	}
	app.OpenMenu()
	menu := app.Render()
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	app.ChangeFont(1)
	if app.Notice == "" || bytes.Equal(menu.Pix, app.Render().Pix) {
		t.Error("missing source should show a failure in the menu")
	}
	if app.Settings != before || LoadSettings(app.Dir) != before {
		t.Error("failed font change updated settings")
	}
	if err := os.WriteFile(path, nil, 0644); err != nil {
		t.Fatal(err)
	}
	app.ChangeGap(1)
	if app.Settings != before || LoadSettings(app.Dir) != before {
		t.Error("empty replacement updated settings")
	}
	if app.Book != book || app.Page != page || app.anchor != anchor || ReadProgress(app.Dir, book.ID) != anchor {
		t.Fatal("failed relayout changed the book or reading position")
	}
	if err := os.WriteFile(path, raw, 0644); err != nil {
		t.Fatal(err)
	}
	app.ChangeFont(1)
	if app.Notice != "" || app.Settings.FontSize != before.FontSize+1 || app.Settings.LineGap != before.LineGap ||
		LoadSettings(app.Dir) != app.Settings || app.Page != app.Book.PageForRune(anchor) || app.anchor != anchor {
		t.Fatal("retry did not apply exactly one font step at the original position")
	}
}

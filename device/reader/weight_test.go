package reader

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func findMenuButton(id string) (menuButton, bool) {
	for _, b := range menuButtons() {
		if b.ID == id {
			return b, true
		}
	}
	return menuButton{}, false
}

func TestWeightChangesKeepLayoutAndPosition(t *testing.T) {
	dir := t.TempDir()
	writeLongTestBook(t, dir)
	app, err := NewApp(dir, false)
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	if app.Settings.Weight != DefaultFontWeight {
		t.Fatalf("default weight = %d, want %d", app.Settings.Weight, DefaultFontWeight)
	}
	if !app.OpenBook("b_progress") {
		t.Fatalf("OpenBook: %s", app.Notice)
	}
	app.SetPage(3)
	page := app.Page
	anchor := app.anchor
	pages := len(app.Book.Pages)

	for _, want := range []int{1, 0} {
		app.ChangeWeight(-1)
		if app.Settings.Weight != want {
			t.Fatalf("weight after step = %d, want %d", app.Settings.Weight, want)
		}
		if app.Page != page || app.anchor != anchor || len(app.Book.Pages) != pages {
			t.Fatalf("weight change moved layout: page=%d/%d anchor=%d/%d pages=%d/%d",
				app.Page, page, app.anchor, anchor, len(app.Book.Pages), pages)
		}
	}
	regular := app.Render()

	app.ChangeWeight(2)
	if app.Settings.Weight != 2 {
		t.Fatalf("weight after +2 = %d, want 2", app.Settings.Weight)
	}
	bold := app.Render()
	if bytes.Equal(bold.Pix, regular.Pix) {
		t.Fatal("bold and regular renders are identical; weight is not affecting drawing")
	}

	raw, err := os.ReadFile(filepath.Join(dir, "settings"))
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}
	if !strings.Contains(string(raw), "font_weight=2") {
		t.Fatalf("settings missing font_weight=2: %q", raw)
	}

	// Weight persists across a reload.
	reopened, err := NewApp(dir, false)
	if err != nil {
		t.Fatalf("NewApp after save: %v", err)
	}
	if reopened.Settings.Weight != 2 {
		t.Fatalf("reloaded weight = %d, want 2", reopened.Settings.Weight)
	}
}

func TestWeightMenuButtonsAndBounds(t *testing.T) {
	btns := menuButtons()
	prevEnd := -1
	seen := make(map[string]bool)
	for _, b := range btns {
		if b.Rect.X < 0 || b.Rect.Y < 0 || b.Rect.X+b.Rect.W > ScreenW || b.Rect.Y+b.Rect.H > ScreenH {
			t.Fatalf("menu button %q out of screen: %+v", b.ID, b.Rect)
		}
		if b.Rect.X < prevEnd {
			t.Fatalf("menu button %q overlaps previous button: %+v", b.ID, b.Rect)
		}
		prevEnd = b.Rect.X + b.Rect.W
		seen[b.ID] = true
	}
	for _, id := range []string{"weight-", "weight+"} {
		if !seen[id] {
			t.Fatalf("menu is missing %q", id)
		}
	}

	dir := t.TempDir()
	app, err := NewApp(dir, false)
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	app.Mode = ModeMenu
	tap := func(id string) {
		b, ok := findMenuButton(id)
		if !ok {
			t.Fatalf("menu button %q not found", id)
		}
		app.HandleTap(b.Rect.X+b.Rect.W/2, b.Rect.Y+b.Rect.H/2)
	}
	tap("weight-")
	if app.Settings.Weight != 1 {
		t.Fatalf("tapping weight- left weight at %d, want 1", app.Settings.Weight)
	}
	tap("weight-")
	if app.Settings.Weight != 0 {
		t.Fatalf("tapping weight- again left weight at %d, want 0", app.Settings.Weight)
	}
	tap("weight-")
	if app.Settings.Weight != 0 {
		t.Fatalf("weight- below minimum changed weight to %d", app.Settings.Weight)
	}
	tap("weight+")
	if app.Settings.Weight != 1 {
		t.Fatalf("tapping weight+ left weight at %d, want 1", app.Settings.Weight)
	}
	tap("weight+")
	if app.Settings.Weight != 2 {
		t.Fatalf("tapping weight+ again left weight at %d, want 2", app.Settings.Weight)
	}
	tap("weight+")
	if app.Settings.Weight != 2 {
		t.Fatalf("weight+ above maximum changed weight to %d", app.Settings.Weight)
	}
	if app.Mode != ModeMenu {
		t.Fatalf("weight tap changed mode to %v, want menu", app.Mode)
	}
}

func TestFontChangesPreserveWeight(t *testing.T) {
	dir := t.TempDir()
	app, err := NewApp(dir, false)
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	app.ChangeWeight(-1) // 2 (default bold) -> 1 (medium)
	app.ChangeFont(1)
	if app.Settings.Weight != 1 {
		t.Fatalf("ChangeFont reset weight to %d, want 1", app.Settings.Weight)
	}
	app.ChangeGap(1)
	if app.Settings.Weight != 1 {
		t.Fatalf("ChangeGap reset weight to %d, want 1", app.Settings.Weight)
	}
	app.ToggleNight()
	if app.Settings.Weight != 1 {
		t.Fatalf("ToggleNight reset weight to %d, want 1", app.Settings.Weight)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "settings"))
	if !strings.Contains(string(raw), "font_weight=1") {
		t.Fatalf("settings lost font_weight=1: %q", raw)
	}
}

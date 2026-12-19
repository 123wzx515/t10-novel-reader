package reader

import (
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var (
	testDayPaper   = color.RGBA{0xF6, 0xF0, 0xE3, 0xFF}
	testNightPaper = color.RGBA{0x13, 0x12, 0x10, 0xFF}
)

func TestNightTogglePersistsAndRepaints(t *testing.T) {
	dir := t.TempDir()
	app, err := NewApp(dir, false)
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	if app.Settings.Night {
		t.Fatal("default theme should be daytime")
	}
	if got := app.Render().RGBAAt(4, 4); got != testDayPaper {
		t.Fatalf("daytime paper = %v, want %v", got, testDayPaper)
	}

	app.ToggleNight()
	if !app.Settings.Night {
		t.Fatal("ToggleNight did not enable night mode")
	}
	if !app.Dirty() {
		t.Fatal("ToggleNight should mark the app dirty for repaint")
	}
	if got := app.Render().RGBAAt(4, 4); got != testNightPaper {
		t.Fatalf("night paper = %v, want %v", got, testNightPaper)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "settings"))
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}
	if !strings.Contains(string(raw), "night=1") {
		t.Fatalf("settings file missing night=1: %q", raw)
	}

	reopened, err := NewApp(dir, false)
	if err != nil {
		t.Fatalf("NewApp after toggle: %v", err)
	}
	if !reopened.Settings.Night {
		t.Fatal("night mode did not survive reloading settings")
	}
	if got := reopened.Render().RGBAAt(4, 4); got != testNightPaper {
		t.Fatalf("reloaded night paper = %v, want %v", got, testNightPaper)
	}

	reopened.ToggleNight()
	if reopened.Settings.Night {
		t.Fatal("second ToggleNight should return to daytime")
	}
	if got := reopened.Render().RGBAAt(4, 4); got != testDayPaper {
		t.Fatalf("restored daytime paper = %v, want %v", got, testDayPaper)
	}
}

func TestFontAndGapChangesKeepNightMode(t *testing.T) {
	dir := t.TempDir()
	app, err := NewApp(dir, false)
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	app.ToggleNight()
	app.ChangeFont(2)
	if !app.Settings.Night {
		t.Fatal("ChangeFont reset night mode")
	}
	app.ChangeGap(2)
	if !app.Settings.Night {
		t.Fatal("ChangeGap reset night mode")
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "settings"))
	text := string(raw)
	if !strings.Contains(text, "night=1") {
		t.Fatalf("settings lost night=1 after font/gap changes: %q", text)
	}
	if !strings.Contains(text, "font_size=26") || !strings.Contains(text, "line_gap=3") {
		t.Fatalf("font/gap changes were not saved: %q", text)
	}
}

func TestThemeMenuButtonToggles(t *testing.T) {
	dir := t.TempDir()
	app, err := NewApp(dir, false)
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	app.Mode = ModeMenu
	var theme menuButton
	found := false
	for _, b := range menuButtons() {
		if b.ID == "theme" {
			theme = b
			found = true
		}
	}
	if !found {
		t.Fatal("menu is missing the theme button")
	}
	app.HandleTap(theme.Rect.X+theme.Rect.W/2, theme.Rect.Y+theme.Rect.H/2)
	if !app.Settings.Night {
		t.Fatal("tapping the theme button did not enable night mode")
	}
	if app.Mode != ModeMenu {
		t.Fatalf("theme tap changed mode to %v, want menu", app.Mode)
	}
	app.HandleTap(theme.Rect.X+theme.Rect.W/2, theme.Rect.Y+theme.Rect.H/2)
	if app.Settings.Night {
		t.Fatal("tapping the theme button again did not restore daytime")
	}
}

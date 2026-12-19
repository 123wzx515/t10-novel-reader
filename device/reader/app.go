package reader

import (
	"image"
	"math"
	"os"
	"path/filepath"
)

type Mode int

const (
	ModeShelf Mode = iota
	ModeRead
	ModeMenu
	ModeConfirm
)

// App is the whole reader state machine. It does not touch the framebuffer or
// input device directly, which is what lets the host preview render the exact
// same screens as the device.
type App struct {
	Dir      string
	Fonts    *FontSet
	Settings Settings
	Library  []LibraryEntry

	ShelfPage int
	Mode      Mode
	Book      *Book
	Page      int
	// anchor is the rune offset the reader wants to keep visible. Page turns
	// move it to the start of the new page; font/line-gap changes leave it
	// alone so repeated re-layouts cannot drift backwards through the book.
	anchor int

	Debug         bool
	Notice        string
	ExitRequested bool

	confirmBack Mode
	dirty       bool
}

func NewApp(dir string, debug bool) (*App, error) {
	if err := os.MkdirAll(booksDir(dir), 0755); err != nil {
		return nil, err
	}
	fs, err := NewFontSet()
	if err != nil {
		return nil, err
	}
	a := &App{
		Dir:      dir,
		Fonts:    fs,
		Settings: LoadSettings(dir),
		Debug:    debug,
		dirty:    true,
	}
	a.Library = LoadLibrary(dir)
	a.clampShelf()
	return a, nil
}

func (a *App) MarkDirty()         { a.dirty = true }
func (a *App) Dirty() bool        { return a.dirty }
func (a *App) SetDebug(v bool)    { a.Debug = v }
func (a *App) SetNotice(s string) { a.Notice = s }

func (a *App) clampShelf() {
	pc := shelfPageCount(len(a.Library))
	if a.ShelfPage < 0 {
		a.ShelfPage = 0
	}
	if a.ShelfPage >= pc {
		a.ShelfPage = pc - 1
	}
}

func (a *App) ReloadLibrary() {
	a.Library = LoadLibrary(a.Dir)
	a.clampShelf()
}

// Render draws the current screen into a fresh RGBA image and clears dirty.
func (a *App) Render() *image.RGBA {
	// Keep the palette and stroke weight in step with the saved settings so a
	// toggle only needs a repaint (and the first frame already matches).
	applyPalette(a.Settings.Night)
	a.Fonts.SetWeight(a.Settings.Weight)
	img := image.NewRGBA(image.Rect(0, 0, ScreenW, ScreenH))
	switch a.Mode {
	case ModeShelf:
		a.clampShelf()
		renderShelf(a, img)
	case ModeMenu:
		renderReading(a, img)
		renderMenu(a, img)
	case ModeConfirm:
		if a.confirmBack == ModeShelf {
			a.clampShelf()
			renderShelf(a, img)
		} else {
			renderReading(a, img)
		}
		renderConfirm(a, img)
	default:
		renderReading(a, img)
	}
	a.dirty = false
	return img
}

func (a *App) EntryPercent(e LibraryEntry) int {
	if e.Chars <= 0 {
		return 0
	}
	pos := ReadProgress(a.Dir, e.ID)
	if pos <= 0 {
		return 0
	}
	if pos > e.Chars {
		pos = e.Chars
	}
	pct := int(math.Round(float64(pos) * 100 / float64(e.Chars)))
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	return pct
}

// OpenBook loads a book from the library and restores its saved position.
func (a *App) OpenBook(id string) bool {
	idx := -1
	for i := range a.Library {
		if a.Library[i].ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		a.Notice = "书架上找不到这本书"
		a.MarkDirty()
		return false
	}
	e := a.Library[idx]
	raw, err := os.ReadFile(bookPath(a.Dir, e.ID))
	if err != nil {
		a.Notice = "读取《" + e.Title + "》失败"
		a.MarkDirty()
		return false
	}
	face, err := a.Fonts.Face(a.Settings.FontSize)
	if err != nil {
		a.Notice = "字体加载失败"
		a.MarkDirty()
		return false
	}
	book, err := BuildBook(e.ID, e.Title, e.Author, raw, face, a.Settings)
	if err != nil {
		a.Notice = "《" + e.Title + "》" + err.Error()
		a.MarkDirty()
		return false
	}
	a.Book = book
	a.Library[idx].Chars = book.Chars
	a.Library[idx].Bytes = len(raw)
	a.anchor = ReadProgress(a.Dir, e.ID)
	a.clampAnchor()
	a.Page = book.PageForRune(a.anchor)
	a.clampPage()
	a.Mode = ModeRead
	a.Notice = ""
	a.MarkDirty()
	return true
}

func (a *App) clampPage() {
	if a.Book == nil || len(a.Book.Pages) == 0 {
		a.Page = 0
		return
	}
	if a.Page < 0 {
		a.Page = 0
	}
	if a.Page >= len(a.Book.Pages) {
		a.Page = len(a.Book.Pages) - 1
	}
}

func (a *App) clampAnchor() {
	if a.Book == nil {
		a.anchor = 0
		return
	}
	if a.anchor < 0 {
		a.anchor = 0
	}
	if a.anchor > a.Book.Chars {
		a.anchor = a.Book.Chars
	}
}

func (a *App) savePageProgress() {
	if a.Book == nil || len(a.Book.Pages) == 0 {
		return
	}
	a.clampPage()
	a.clampAnchor()
	_ = SaveProgress(a.Dir, a.Book.ID, a.anchor)
}

func (a *App) prevPage() {
	if a.Book == nil || a.Page <= 0 {
		return
	}
	a.Page--
	a.anchor = a.Book.Pages[a.Page].Start
	a.savePageProgress()
	a.MarkDirty()
}

func (a *App) nextPage() {
	if a.Book == nil || a.Page >= len(a.Book.Pages)-1 {
		return
	}
	a.Page++
	a.anchor = a.Book.Pages[a.Page].Start
	a.savePageProgress()
	a.MarkDirty()
}

func (a *App) SetPage(p int) {
	if a.Book == nil {
		return
	}
	if p < 0 {
		p = 0
	}
	if p >= len(a.Book.Pages) {
		p = len(a.Book.Pages) - 1
	}
	if p == a.Page {
		return
	}
	a.Page = p
	a.anchor = a.Book.Pages[a.Page].Start
	a.savePageProgress()
	a.MarkDirty()
}

// Save persists reading position and settings. It is called on exit.
func (a *App) Save() {
	a.savePageProgress()
	_ = SaveSettings(a.Dir, a.Settings)
}

func (a *App) OpenMenu() {
	if a.Book == nil {
		return
	}
	a.Mode = ModeMenu
	a.MarkDirty()
}

func (a *App) CloseMenu() {
	if a.Mode == ModeMenu {
		a.Mode = ModeRead
		a.MarkDirty()
	}
}

func (a *App) ShowShelf() {
	a.savePageProgress()
	// Keep the open book in memory so the shelf can offer "继续阅读".
	a.Mode = ModeShelf
	a.ReloadLibrary()
	a.MarkDirty()
}

// ReturnToReading closes the shelf and resumes the book that was open before
// the shelf was entered.
func (a *App) ReturnToReading() {
	if a.Book == nil {
		return
	}
	a.anchor = ReadProgress(a.Dir, a.Book.ID)
	a.clampAnchor()
	a.Page = a.Book.PageForRune(a.anchor)
	a.clampPage()
	a.Mode = ModeRead
	a.MarkDirty()
}

// AskExit opens the exit confirmation dialog, remembering which screen to
// return to when the user cancels.
func (a *App) AskExit() {
	if a.Mode == ModeConfirm {
		return
	}
	a.confirmBack = a.Mode
	a.Mode = ModeConfirm
	a.MarkDirty()
}

// CancelConfirm closes the exit confirmation and returns to the previous UI.
func (a *App) CancelConfirm() {
	if a.Mode != ModeConfirm {
		return
	}
	a.Mode = a.confirmBack
	a.MarkDirty()
}

func (a *App) SetShelfPage(p int) {
	pc := shelfPageCount(len(a.Library))
	if p < 0 {
		p = 0
	}
	if p >= pc {
		p = pc - 1
	}
	if p != a.ShelfPage {
		a.ShelfPage = p
		a.MarkDirty()
	}
}

func (a *App) relayout() {
	if a.Book == nil {
		return
	}
	keepRune := a.anchor
	if keepRune == 0 && a.Page > 0 && len(a.Book.Pages) > 0 {
		// Safety net for states assembled without a page turn/open.
		keepRune = a.Book.Pages[a.Page].Start
	}
	raw, err := os.ReadFile(bookPath(a.Dir, a.Book.ID))
	if err != nil {
		a.Notice = "重新排版失败"
		a.MarkDirty()
		return
	}
	face, err := a.Fonts.Face(a.Settings.FontSize)
	if err != nil {
		a.Notice = "字体加载失败"
		a.MarkDirty()
		return
	}
	book, err := BuildBook(a.Book.ID, a.Book.Title, a.Book.Author, raw, face, a.Settings)
	if err != nil {
		a.Notice = "重新排版失败"
		a.MarkDirty()
		return
	}
	a.Book = book
	a.anchor = keepRune
	a.clampAnchor()
	a.Page = book.PageForRune(a.anchor)
	a.clampPage()
	a.savePageProgress()
	a.MarkDirty()
}

func (a *App) ChangeFont(delta int) {
	ns := clampSettings(Settings{FontSize: a.Settings.FontSize + delta, LineGap: a.Settings.LineGap, Weight: a.Settings.Weight, Night: a.Settings.Night})
	if ns.FontSize == a.Settings.FontSize {
		return
	}
	a.Settings = ns
	_ = SaveSettings(a.Dir, a.Settings)
	a.relayout()
}

func (a *App) ChangeGap(delta int) {
	ns := clampSettings(Settings{FontSize: a.Settings.FontSize, LineGap: a.Settings.LineGap + delta, Weight: a.Settings.Weight, Night: a.Settings.Night})
	if ns.LineGap == a.Settings.LineGap {
		return
	}
	a.Settings = ns
	_ = SaveSettings(a.Dir, a.Settings)
	a.relayout()
}

// ToggleNight switches between the daytime paper theme and the dark theme.
// Only colors change, so the page layout and reading position stay put.
func (a *App) ToggleNight() {
	ns := a.Settings
	ns.Night = !ns.Night
	a.Settings = ns
	_ = SaveSettings(a.Dir, a.Settings)
	a.MarkDirty()
}

// ChangeWeight makes the strokes thicker (delta > 0) or lighter (delta < 0).
// Glyph advances are unchanged, so this only needs a repaint, not a re-layout;
// the reading position therefore stays exactly where it was.
func (a *App) ChangeWeight(delta int) {
	ns := a.Settings
	ns.Weight += delta
	ns = clampSettings(ns)
	if ns.Weight == a.Settings.Weight {
		return
	}
	a.Settings = ns
	_ = SaveSettings(a.Dir, a.Settings)
	a.MarkDirty()
}

// RawToLogical converts a touch panel coordinate (x: 0..239 across the pen,
// y: 0..959 along the pen) into the 960x240 landscape screen. On the T10 the
// touch controller's long axis runs opposite to the framebuffer rotation: a
// tap on the visual right side arrives as a large raw Y. So logical X is the
// raw Y directly, and logical Y is the raw X directly.
func RawToLogical(rx, ry int) (int, int) {
	lx := ry
	ly := rx
	if lx < 0 {
		lx = 0
	}
	if lx >= ScreenW {
		lx = ScreenW - 1
	}
	if ly < 0 {
		ly = 0
	}
	if ly >= ScreenH {
		ly = ScreenH - 1
	}
	return lx, ly
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// HandleTap handles a logical tap (screen coordinates).
func (a *App) HandleTap(x, y int) {
	if x < 0 {
		x = 0
	}
	if x >= ScreenW {
		x = ScreenW - 1
	}
	if y < 0 {
		y = 0
	}
	if y >= ScreenH {
		y = ScreenH - 1
	}
	switch a.Mode {
	case ModeShelf:
		if shelfExitHitRect().Contains(x, y) {
			a.AskExit()
			return
		}
		if a.Book != nil && shelfContinueHitRect().Contains(x, y) {
			a.ReturnToReading()
			return
		}
		if len(a.Library) == 0 {
			return
		}
		pc := shelfPageCount(len(a.Library))
		if shelfPrevRect().Contains(x, y) {
			if a.ShelfPage > 0 {
				a.SetShelfPage(a.ShelfPage - 1)
			}
			return
		}
		if shelfNextRect().Contains(x, y) {
			if a.ShelfPage < pc-1 {
				a.SetShelfPage(a.ShelfPage + 1)
			}
			return
		}
		start := a.ShelfPage * shelfRowsPerPage
		for i := 0; i < shelfRowsPerPage && start+i < len(a.Library); i++ {
			if shelfRowRect(i).Contains(x, y) {
				if a.OpenBook(a.Library[start+i].ID) {
					// success
				}
				return
			}
		}
	case ModeRead:
		if x < ScreenW/3 {
			a.prevPage()
		} else if x >= ScreenW*2/3 {
			a.nextPage()
		} else {
			a.OpenMenu()
		}
	case ModeMenu:
		if !menuPanel.Contains(x, y) {
			a.CloseMenu()
			return
		}
		switch menuButtonAt(x, y) {
		case "resume":
			a.CloseMenu()
		case "font-":
			a.ChangeFont(-1)
		case "font+":
			a.ChangeFont(1)
		case "gap-":
			a.ChangeGap(-1)
		case "gap+":
			a.ChangeGap(1)
		case "weight-":
			a.ChangeWeight(-1)
		case "weight+":
			a.ChangeWeight(1)
		case "theme":
			a.ToggleNight()
		case "shelf":
			a.ShowShelf()
		case "exit":
			a.AskExit()
		}
	case ModeConfirm:
		if confirmCancelRect().Contains(x, y) {
			a.CancelConfirm()
			return
		}
		if confirmExitRect().Contains(x, y) {
			a.savePageProgress()
			a.ExitRequested = true
			return
		}
		a.CancelConfirm()
	}
}

// HandleSwipe handles a swipe in logical screen coordinates. dx/dy are
// end-minus-start in pixels.
func (a *App) HandleSwipe(dx, dy int) {
	switch a.Mode {
	case ModeRead:
		if absInt(dx) >= 32 && absInt(dx) > absInt(dy)*5/4 {
			if dx < 0 {
				a.nextPage()
			} else {
				a.prevPage()
			}
		}
	case ModeShelf:
		if len(a.Library) == 0 {
			return
		}
		if absInt(dy) >= 28 && absInt(dy) > absInt(dx)*5/4 {
			if dy < 0 {
				a.SetShelfPage(a.ShelfPage + 1)
			} else {
				a.SetShelfPage(a.ShelfPage - 1)
			}
		}
	}
}

// BookFileInfo is a small helper used by the host tooling/tests.
func BookFileInfo(dir, id string) (int64, bool) {
	st, err := os.Stat(filepath.Join(booksDir(dir), id+".txt"))
	if err != nil || st.IsDir() {
		return 0, false
	}
	return st.Size(), true
}

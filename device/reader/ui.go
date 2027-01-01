package reader

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"

	"golang.org/x/image/math/fixed"
)

// Two palettes: warm paper (day) and a dark, low-glare theme (night). The
// colors live in package variables so switching themes only needs a repaint,
// not a re-layout. The screen is a small LCD, so contrast stays fairly high.
var (
	colPaper        color.RGBA
	colCard         color.RGBA
	colInk          color.RGBA
	colMuted        color.RGBA
	colLine         color.RGBA
	colAccent       color.RGBA
	colAccentDark   color.RGBA
	colButton       color.RGBA
	colButtonHover  color.RGBA
	colDanger       color.RGBA
	colDangerBg     color.RGBA
	colProgress     color.RGBA
	colProgressBase color.RGBA
	colHeading      color.RGBA
	colAuthor       color.RGBA
	colOnAccent     color.RGBA
	colDisabled     color.RGBA
)

func init() { applyPalette(false) }

func applyPalette(night bool) {
	if night {
		colPaper = color.RGBA{0x13, 0x12, 0x10, 0xFF}
		colCard = color.RGBA{0x21, 0x1F, 0x1B, 0xFF}
		colInk = color.RGBA{0xDA, 0xD2, 0xC2, 0xFF}
		colMuted = color.RGBA{0x9C, 0x91, 0x7E, 0xFF}
		colLine = color.RGBA{0x3D, 0x38, 0x30, 0xFF}
		colAccent = color.RGBA{0x7F, 0xA1, 0x8C, 0xFF}
		colAccentDark = color.RGBA{0x6B, 0x8B, 0x78, 0xFF}
		colButton = color.RGBA{0x2D, 0x2A, 0x24, 0xFF}
		colButtonHover = color.RGBA{0x38, 0x34, 0x2D, 0xFF}
		colDanger = color.RGBA{0xE3, 0xA0, 0x8F, 0xFF}
		colDangerBg = color.RGBA{0x3A, 0x27, 0x23, 0xFF}
		colProgress = color.RGBA{0x7F, 0xA1, 0x8C, 0xFF}
		colProgressBase = color.RGBA{0x2E, 0x2A, 0x24, 0xFF}
		colHeading = color.RGBA{0xBF, 0xCD, 0xB9, 0xFF}
		colAuthor = color.RGBA{0x95, 0x8B, 0x79, 0xFF}
		colOnAccent = color.RGBA{0x10, 0x12, 0x0F, 0xFF}
		colDisabled = color.RGBA{0x5D, 0x57, 0x4D, 0xFF}
		return
	}
	colPaper = color.RGBA{0xF6, 0xF0, 0xE3, 0xFF}
	colCard = color.RGBA{0xFF, 0xFB, 0xF2, 0xFF}
	colInk = color.RGBA{0x2C, 0x26, 0x20, 0xFF}
	colMuted = color.RGBA{0x8C, 0x7E, 0x6A, 0xFF}
	colLine = color.RGBA{0xDF, 0xD3, 0xBD, 0xFF}
	colAccent = color.RGBA{0x4D, 0x6F, 0x5D, 0xFF}
	colAccentDark = color.RGBA{0x3C, 0x59, 0x4A, 0xFF}
	colButton = color.RGBA{0xEE, 0xE4, 0xD1, 0xFF}
	colButtonHover = color.RGBA{0xE5, 0xD8, 0xC0, 0xFF}
	colDanger = color.RGBA{0x9F, 0x47, 0x38, 0xFF}
	colDangerBg = color.RGBA{0xF3, 0xE4, 0xDD, 0xFF}
	colProgress = color.RGBA{0x7B, 0x9A, 0x88, 0xFF}
	colProgressBase = color.RGBA{0xE7, 0xDC, 0xC9, 0xFF}
	colHeading = color.RGBA{0x4E, 0x62, 0x53, 0xFF}
	colAuthor = color.RGBA{0x99, 0x8B, 0x75, 0xFF}
	colOnAccent = color.RGBA{0xFF, 0xFB, 0xF2, 0xFF}
	colDisabled = color.RGBA{0xB9, 0xAC, 0x98, 0xFF}
}

type Rect struct {
	X, Y, W, H int
}

func (r Rect) Contains(x, y int) bool {
	return x >= r.X && y >= r.Y && x < r.X+r.W && y < r.Y+r.H
}

func (r Rect) Inset(d int) Rect {
	return Rect{r.X + d, r.Y + d, r.W - 2*d, r.H - 2*d}
}

func fillScreen(img *image.RGBA, c color.RGBA) {
	draw.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
}

func fillRect(img *image.RGBA, r Rect, c color.RGBA) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	draw.Draw(img, image.Rect(r.X, r.Y, r.X+r.W, r.Y+r.H), image.NewUniform(c), image.Point{}, draw.Src)
}

func roundContains(x, y int, r Rect, rad int) bool {
	if x < r.X || y < r.Y || x >= r.X+r.W || y >= r.Y+r.H {
		return false
	}
	if rad <= 0 {
		return true
	}
	if rad > r.W/2 {
		rad = r.W / 2
	}
	if rad > r.H/2 {
		rad = r.H / 2
	}
	cx := 0
	// Only the four corner squares need a distance test.
	if x < r.X+rad {
		cx = r.X + rad - x
	} else if x >= r.X+r.W-rad {
		cx = x - (r.X + r.W - rad - 1)
	} else {
		return true
	}
	cy := 0
	if y < r.Y+rad {
		cy = r.Y + rad - y
	} else if y >= r.Y+r.H-rad {
		cy = y - (r.Y + r.H - rad - 1)
	} else {
		return true
	}
	return cx*cx+cy*cy <= rad*rad
}

func fillRoundRect(img *image.RGBA, r Rect, rad int, c color.RGBA) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	// Clip to the image to avoid SetRGBA bounds checks on every pixel.
	b := img.Bounds()
	x0, y0, x1, y1 := r.X, r.Y, r.X+r.W, r.Y+r.H
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	for y := y0; y < y1; y++ {
		row := img.Pix[(y-b.Min.Y)*img.Stride:]
		for x := x0; x < x1; x++ {
			if roundContains(x, y, r, rad) {
				o := (x - b.Min.X) * 4
				row[o] = c.R
				row[o+1] = c.G
				row[o+2] = c.B
				row[o+3] = 0xFF
			}
		}
	}
}

func strokeRoundRect(img *image.RGBA, r Rect, rad, thickness int, c color.RGBA) {
	if thickness < 1 {
		thickness = 1
	}
	// Draw a slightly rounded outer shape. This is only used for a subtle
	// outline, so a rectangular inner cut-out is acceptable and keeps the
	// corners clean enough at this resolution.
	fillRoundRect(img, r, rad, c)
	if r.W > 2*thickness && r.H > 2*thickness {
		// Nothing to do here: callers that need a hollow outline use
		// fillRoundRect(outer, border); fillRoundRect(inner, background).
	}
}

func drawTextLeft(img *image.RGBA, f *FaceInfo, x, baseline int, s string, c color.RGBA) {
	f.DrawFixed(img, fixed.I(x), baseline, s, c)
}

func drawTextCenter(img *image.RGBA, f *FaceInfo, centerX, baseline int, s string, c color.RGBA) {
	w := f.Measure(s)
	f.DrawFixed(img, fixed.I(centerX)-w/2, baseline, s, c)
}

func drawTextRight(img *image.RGBA, f *FaceInfo, rightX, baseline int, s string, c color.RGBA) {
	w := f.Measure(s)
	f.DrawFixed(img, fixed.I(rightX)-w, baseline, s, c)
}

func drawLabelCentered(img *image.RGBA, f *FaceInfo, r Rect, s string, c color.RGBA) {
	baseline := r.Y + (r.H-f.Height)/2 + f.Ascent
	drawTextCenter(img, f, r.X+r.W/2, baseline, s, c)
}

const (
	btnNormal = iota
	btnPrimary
	btnDanger
	btnGhost
	btnDisabled
)

func drawButton(img *image.RGBA, f *FaceInfo, r Rect, label string, style int) {
	var bg, fg color.RGBA
	rad := 10
	switch style {
	case btnPrimary:
		bg, fg = colAccent, colOnAccent
	case btnDanger:
		bg, fg = colDangerBg, colDanger
	case btnGhost:
		bg, fg = colCard, colInk
	case btnDisabled:
		bg, fg = colCard, colDisabled
	default:
		bg, fg = colButton, colInk
	}
	if style == btnGhost || style == btnDisabled {
		fillRoundRect(img, r, rad, colLine)
		fillRoundRect(img, r.Inset(1), rad-1, bg)
	} else {
		fillRoundRect(img, r, rad, bg)
	}
	drawLabelCentered(img, f, r, label, fg)
}

// ---- Geometry shared by rendering and hit testing ----

var menuPanel = Rect{20, 20, 920, 200}

type menuButton struct {
	ID    string
	Label string
	Rect  Rect
}

func weightName(weight int) string {
	switch {
	case weight <= 0:
		return "常规"
	case weight == 1:
		return "中粗"
	default:
		return "加粗"
	}
}

func menuButtons() []menuButton {
	labels := []struct {
		id, label string
	}{
		{"resume", "继续"},
		{"font-", "字号 −"},
		{"font+", "字号 +"},
		{"gap-", "行距 −"},
		{"gap+", "行距 +"},
		{"weight-", "粗细 −"},
		{"weight+", "粗细 +"},
		{"theme", "夜间"},
		{"shelf", "书架"},
		{"exit", "退出"},
	}
	const w, h, gap, y = 80, 54, 7, 94
	x0 := (ScreenW - (len(labels)*w + (len(labels)-1)*gap)) / 2
	out := make([]menuButton, 0, len(labels))
	for i, l := range labels {
		out = append(out, menuButton{
			ID:    l.id,
			Label: l.label,
			Rect:  Rect{x0 + i*(w+gap), y, w, h},
		})
	}
	return out
}

func menuButtonAt(x, y int) string {
	for _, b := range menuButtons() {
		if b.Rect.Contains(x, y) {
			return b.ID
		}
	}
	return ""
}

const (
	shelfRowsPerPage = 3
	shelfRowW        = 912
	shelfRowH        = 46
	shelfRowGap      = 6
	shelfRowX        = 24
	shelfRowY0       = 52
	shelfFooterY     = 206
	shelfFooterH     = 28
)

func shelfRowRect(i int) Rect {
	return Rect{shelfRowX, shelfRowY0 + i*(shelfRowH+shelfRowGap), shelfRowW, shelfRowH}
}

// The header buttons are drawn fairly large, and their tap targets are even
// larger (especially downwards): a physical finger often lands a little low
// on the small top edge of the screen, which used to make “继续阅读” feel
// unresponsive. The padded hit areas still stop before the first book row.
func shelfContinueRect() Rect    { return Rect{704, 6, 136, 40} }
func shelfExitRect() Rect        { return Rect{848, 6, 90, 40} }
func shelfContinueHitRect() Rect { return Rect{684, 0, 156, 52} }
func shelfExitHitRect() Rect     { return Rect{840, 0, 120, 52} }
func shelfPrevRect() Rect        { return Rect{24, shelfFooterY, 104, shelfFooterH} }
func shelfNextRect() Rect        { return Rect{832, shelfFooterY, 104, shelfFooterH} }
func readingProgressRect() Rect {
	return Rect{0, ScreenH - 3, ScreenW, 3}
}

var confirmPanel = Rect{180, 48, 600, 144}

func confirmCancelRect() Rect { return Rect{340, 132, 132, 42} }
func confirmExitRect() Rect   { return Rect{488, 132, 132, 42} }

// ---- Reading screen ----

func renderReading(a *App, img *image.RGBA) {
	fillScreen(img, colPaper)
	if a.Book == nil || len(a.Book.Pages) == 0 {
		return
	}
	face, err := a.Fonts.Face(a.Settings.FontSize)
	if err != nil {
		return
	}
	pg := a.Book.Pages[a.Page]
	for i, ln := range pg.Lines {
		baseline := TextTop + i*a.Book.LineHeight + a.Book.Ascent
		text := string(ln.Runes)
		if ln.Center {
			w := face.Measure(text)
			x := fixed.I(ScreenW/2) - w/2
			face.DrawFixed(img, x, baseline, text, colHeading)
		} else {
			x := fixed.I(TextLeft + ln.Indent)
			face.DrawFixed(img, x, baseline, text, colInk)
		}
	}
	// Thin progress bar along the bottom edge.
	pr := readingProgressRect()
	fillRect(img, pr, colProgressBase)
	n := len(a.Book.Pages)
	if n > 0 {
		fill := (a.Page + 1) * pr.W / n
		if fill < 2 {
			fill = 2
		}
		fillRect(img, Rect{pr.X, pr.Y, fill, pr.H}, colProgress)
	}
}

// ---- Bookshelf screen ----

func shelfPageCount(n int) int {
	if n <= 0 {
		return 1
	}
	return (n + shelfRowsPerPage - 1) / shelfRowsPerPage
}

func renderShelf(a *App, img *image.RGBA) {
	fillScreen(img, colPaper)
	fTitle, _ := a.Fonts.Face(24)
	fMeta, _ := a.Fonts.Face(14)
	f15, _ := a.Fonts.Face(15)
	f18, _ := a.Fonts.Face(18)
	f13, _ := a.Fonts.Face(13)
	f12, _ := a.Fonts.Face(12)
	if fTitle == nil || fMeta == nil || f18 == nil {
		return
	}

	// Header.
	drawTextLeft(img, fTitle, 28, 37, "我的书架", colInk)
	drawTextLeft(img, fMeta, 156, 36, fmt.Sprintf("共 %d 本", len(a.Library)), colMuted)
	if a.Book != nil {
		drawButton(img, fMeta, shelfContinueRect(), "继续阅读", btnPrimary)
	}
	drawButton(img, fMeta, shelfExitRect(), "退出阅读器", btnGhost)

	if len(a.Library) == 0 {
		fEmpty, _ := a.Fonts.Face(22)
		if fEmpty != nil {
			drawTextCenter(img, fEmpty, ScreenW/2, 118, "书架里还没有书", colInk)
		}
		drawTextCenter(img, fMeta, ScreenW/2, 150, "在电脑上打开传书工具，导入 TXT 并推送到词典笔。", colMuted)
		if a.Notice != "" && f13 != nil {
			drawTextCenter(img, f13, ScreenW/2, 186, a.Notice, colDanger)
		}
		return
	}

	pageCount := shelfPageCount(len(a.Library))
	page := a.ShelfPage
	if page < 0 {
		page = 0
	}
	if page >= pageCount {
		page = pageCount - 1
	}
	start := page * shelfRowsPerPage
	end := start + shelfRowsPerPage
	if end > len(a.Library) {
		end = len(a.Library)
	}
	for i, e := range a.Library[start:end] {
		r := shelfRowRect(i)
		// Soft card with a hairline border.
		fillRoundRect(img, r, 10, colLine)
		fillRoundRect(img, r.Inset(1), 9, colCard)

		// Reading progress, right aligned on the title line.
		pct := a.EntryPercent(e)
		progress := "未读"
		progressCol := colMuted
		if pct > 0 {
			progress = fmt.Sprintf("已读 %d%%", pct)
			progressCol = colAccent
		}
		pw := f13.Measure(progress)
		titleMax := fixed.I(r.W-36) - pw - fixed.I(14)
		title := f18.Truncate(e.Title, titleMax, "…")
		drawTextLeft(img, f18, r.X+18, r.Y+25, title, colInk)
		drawTextRight(img, f13, r.X+r.W-18, r.Y+24, progress, progressCol)

		// Author line.
		author := e.Author
		if author == "" {
			author = "作者未注明"
		}
		drawTextLeft(img, f12, r.X+18, r.Y+41, "作者："+author, colAuthor)
	}

	// Footer paging.
	prev := shelfPrevRect()
	next := shelfNextRect()
	prevStyle, nextStyle := btnGhost, btnGhost
	if page <= 0 {
		prevStyle = btnDisabled
	}
	if page >= pageCount-1 {
		nextStyle = btnDisabled
	}
	drawButton(img, f15, prev, "‹ 上一页", prevStyle)
	drawButton(img, f15, next, "下一页 ›", nextStyle)
	if f13 != nil {
		drawTextCenter(img, f13, ScreenW/2, 225, fmt.Sprintf("%d / %d", page+1, pageCount), colMuted)
	}
	if a.Notice != "" && f13 != nil {
		// Notice sits between header and cards only if there is room; show it
		// in the footer center over the page indicator area is too cramped, so
		// use a small banner at the top right of the header.
		drawTextRight(img, f12, 856, 36, a.Notice, colDanger)
	}
}

// ---- Menu overlay ----

func renderMenu(a *App, img *image.RGBA) {
	// Dim the reading page behind the panel.
	draw.Draw(img, img.Bounds(), image.NewUniform(color.NRGBA{0x1D, 0x17, 0x10, 0x8C}), image.Point{}, draw.Over)

	// Panel with a one-pixel border.
	fillRoundRect(img, menuPanel, 18, colLine)
	fillRoundRect(img, menuPanel.Inset(1), 17, colCard)

	fTitle, _ := a.Fonts.Face(22)
	f16, _ := a.Fonts.Face(16)
	f13, _ := a.Fonts.Face(13)
	f17, _ := a.Fonts.Face(17)
	f12, _ := a.Fonts.Face(12)
	title := ""
	if a.Book != nil {
		title = a.Book.Title
	}
	if fTitle != nil {
		title = fTitle.Truncate(title, fixed.I(600), "…")
		drawTextLeft(img, fTitle, 44, 55, title, colInk)
	}
	if a.Book != nil && f16 != nil {
		drawTextRight(img, f16, 916, 52, fmt.Sprintf("第 %d / %d 页", a.Page+1, len(a.Book.Pages)), colMuted)
	}
	sub := fmt.Sprintf("字号 %d · 行距 %d · 粗细 %s", a.Settings.FontSize, a.Settings.LineGap, weightName(a.Settings.Weight))
	if a.Book != nil && a.Book.Author != "" {
		sub = "作者 " + a.Book.Author + "  ·  " + sub
	}
	if f13 != nil {
		ink := colMuted
		if a.Notice != "" {
			sub, ink = a.Notice, colDanger
		}
		sub = f13.Truncate(sub, fixed.I(800), "…")
		drawTextLeft(img, f13, 44, 79, sub, ink)
	}

	for _, b := range menuButtons() {
		style := btnNormal
		switch b.ID {
		case "resume":
			style = btnPrimary
		case "exit":
			style = btnDanger
		}
		label := b.Label
		if b.ID == "theme" {
			// The button names the theme it will switch to.
			if a.Settings.Night {
				label = "白天"
			} else {
				label = "夜间"
			}
		}
		if f17 != nil {
			drawButton(img, f17, b.Rect, label, style)
		}
	}
	if f12 != nil {
		drawTextCenter(img, f12, ScreenW/2, 180, "轻点面板外或“继续”回到正文", colMuted)
	}
}

// ---- Exit confirmation dialog ----

func renderConfirm(a *App, img *image.RGBA) {
	// Dim whatever screen is behind the dialog.
	draw.Draw(img, img.Bounds(), image.NewUniform(color.NRGBA{0x1D, 0x17, 0x10, 0xB8}), image.Point{}, draw.Over)

	fillRoundRect(img, confirmPanel, 18, colLine)
	fillRoundRect(img, confirmPanel.Inset(1), 17, colCard)

	fTitle, _ := a.Fonts.Face(22)
	f14, _ := a.Fonts.Face(14)
	f16, _ := a.Fonts.Face(16)
	if fTitle != nil {
		drawTextCenter(img, fTitle, ScreenW/2, 86, "退出阅读器？", colInk)
	}
	if f14 != nil {
		drawTextCenter(img, f14, ScreenW/2, 112, "阅读进度已保存，退出后将回到词典笔原系统。", colMuted)
	}
	if f16 != nil {
		drawButton(img, f16, confirmCancelRect(), "取消", btnNormal)
		drawButton(img, f16, confirmExitRect(), "退出", btnDanger)
	}
}

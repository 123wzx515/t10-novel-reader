package reader

import (
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// The font is an open-source Noto Sans SC variable font (SIL Open Font License).
// It is embedded so the reader only needs one file on the dictionary pen.
//
//go:embed assets/NotoSansSC-VF.ttf
var embeddedFont []byte

// FaceInfo is a bitmap font face at one pixel size, with a small advance cache.
type FaceInfo struct {
	Size     int
	Face     font.Face
	Ascent   int
	Descent  int
	Height   int // glyph box height, not including extra line gap
	Weight   int // 0 thin/regular, 1 medium, 2 bold
	advances map[rune]fixed.Int26_6
}

// FontSet owns the parsed font and cached faces at different sizes.
type FontSet struct {
	parsed *opentype.Font
	mu     sync.Mutex
	faces  map[int]*FaceInfo
	weight int
}

func NewFontSet() (*FontSet, error) {
	f, err := opentype.Parse(embeddedFont)
	if err != nil {
		return nil, fmt.Errorf("解析字体失败: %w", err)
	}
	return &FontSet{
		parsed: f,
		faces:  make(map[int]*FaceInfo),
		weight: DefaultFontWeight,
	}, nil
}

// SetWeight selects the stroke thickness used when drawing text. It only
// affects drawing: glyph advances and line breaks stay the same, so changing
// weight never needs a re-layout.
func (fs *FontSet) SetWeight(weight int) {
	if weight < MinFontWeight {
		weight = MinFontWeight
	}
	if weight > MaxFontWeight {
		weight = MaxFontWeight
	}
	fs.mu.Lock()
	defer fs.mu.Unlock()
	fs.weight = weight
	for _, f := range fs.faces {
		f.Weight = weight
	}
}

// weightShift is the extra horizontal offset used for the second drawing pass.
// The bundled Noto Sans SC is a variable font, but Go's opentype package only
// renders its default instance, so thicker weights are produced by drawing the
// glyphs a second time with a small sub-pixel shift. That widens the strokes
// without touching the metrics used for wrapping.
func weightShift(weight int) fixed.Int26_6 {
	switch {
	case weight <= 0:
		return 0
	case weight == 1:
		return fixed.Int26_6(32) // 0.5px
	default:
		return fixed.Int26_6(64) // 1px
	}
}

func (fs *FontSet) Face(size int) (*FaceInfo, error) {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	if f, ok := fs.faces[size]; ok {
		return f, nil
	}
	face, err := opentype.NewFace(fs.parsed, &opentype.FaceOptions{
		Size:    float64(size),
		DPI:     72,
		Hinting: font.HintingNone,
	})
	if err != nil {
		return nil, fmt.Errorf("创建 %dpx 字体失败: %w", size, err)
	}
	m := face.Metrics()
	fi := &FaceInfo{
		Size:     size,
		Face:     face,
		Ascent:   m.Ascent.Round(),
		Descent:  m.Descent.Round(),
		Height:   m.Height.Round(),
		Weight:   fs.weight,
		advances: make(map[rune]fixed.Int26_6, 256),
	}
	if fi.Ascent <= 0 {
		fi.Ascent = size
	}
	if fi.Height <= 0 {
		fi.Height = size
	}
	fs.faces[size] = fi
	return fi, nil
}

// Advance returns the advance width of r. Unknown glyphs fall back to one em.
func (f *FaceInfo) Advance(r rune) fixed.Int26_6 {
	if w, ok := f.advances[r]; ok {
		return w
	}
	w, ok := f.Face.GlyphAdvance(r)
	if !ok || w <= 0 {
		w = fixed.I(f.Size)
	}
	f.advances[r] = w
	return w
}

// Measure returns the sum of glyph advances for s (no kerning).
func (f *FaceInfo) Measure(s string) fixed.Int26_6 {
	var w fixed.Int26_6
	for _, r := range s {
		w += f.Advance(r)
	}
	return w
}

// drawPass draws one coverage pass of s starting at fixed-point x.
func (f *FaceInfo) drawPass(dst *image.RGBA, x fixed.Int26_6, baseline int, s string, c color.RGBA) {
	d := font.Drawer{
		Dst:  dst,
		Src:  image.NewUniform(c),
		Face: f.Face,
		Dot:  fixed.Point26_6{X: x, Y: fixed.I(baseline)},
	}
	for _, r := range s {
		d.Dot.X = x
		d.DrawString(string(r))
		x += f.Advance(r)
	}
}

// Draw draws s at integer x and baseline, one rune at a time, using the same
// advances as layout so wrapping and drawing agree.
func (f *FaceInfo) Draw(dst *image.RGBA, x, baseline int, s string, c color.RGBA) {
	f.DrawFixed(dst, fixed.I(x), baseline, s, c)
}

// DrawFixed draws s with a known starting x in fixed point. It is used for
// centered headings and for glyphs whose subpixel position matters. Medium
// and bold weights add a second pass shifted slightly to the right.
func (f *FaceInfo) DrawFixed(dst *image.RGBA, x fixed.Int26_6, baseline int, s string, c color.RGBA) {
	f.drawPass(dst, x, baseline, s, c)
	if dx := weightShift(f.Weight); dx > 0 {
		f.drawPass(dst, x+dx, baseline, s, c)
	}
}

// Truncate shortens s so its width is at most max. If it had to cut s, ellipsis
// is appended.
func (f *FaceInfo) Truncate(s string, max fixed.Int26_6, ellipsis string) string {
	if max <= 0 {
		return ""
	}
	if f.Measure(s) <= max {
		return s
	}
	ew := f.Measure(ellipsis)
	if ew >= max {
		return ellipsis
	}
	avail := max - ew
	var w fixed.Int26_6
	var out []rune
	for _, r := range s {
		a := f.Advance(r)
		if w+a > avail {
			break
		}
		out = append(out, r)
		w += a
	}
	return string(out) + ellipsis
}

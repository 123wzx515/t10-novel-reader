package reader

import (
	"fmt"
	"os"
	"testing"
)

// Synthetic UTF-8 novel, including headings, dialogue and mixed-width text.
// The length counts all runes, including punctuation and newlines.
func benchmarkBookText() []byte {
	const size = 980_000
	text := make([]rune, 0, size+512)
	for i := 0; len(text) < size; i++ {
		if i%30 == 0 {
			text = append(text, []rune(fmt.Sprintf("第%d章 夜班列车\n\n", i/30+1))...)
		}
		text = append(text, []rune("“下一站还有多远？”她抬头看了一眼站牌。")...)
		for j := 0; j < i%5; j++ {
			text = append(text, []rune("风吹过站台，远处的灯一盏接着一盏亮起来，雾里传来了列车进站的声音。")...)
		}
		text = append(text, []rune(fmt.Sprintf("车票上印着 K%d 次，出发时间 21:30。\n", i+1))...)
	}
	return []byte(string(text[:size]))
}

func BenchmarkBuildBook(b *testing.B) {
	raw := benchmarkBookText()
	fonts, err := NewFontSet()
	if err != nil {
		b.Fatal(err)
	}
	settings := Settings{FontSize: DefaultFontSize, LineGap: DefaultLineGap}
	face, err := fonts.Face(settings.FontSize)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := BuildBook("bench", "夜班列车", "", raw, face, settings); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkChangeFont(b *testing.B) { benchmarkRelayout(b, (*App).ChangeFont) }
func BenchmarkChangeGap(b *testing.B)  { benchmarkRelayout(b, (*App).ChangeGap) }

func benchmarkRelayout(b *testing.B, change func(*App, int)) {
	dir := b.TempDir()
	if err := os.MkdirAll(booksDir(dir), 0755); err != nil {
		b.Fatal(err)
	}
	if err := os.WriteFile(bookPath(dir, "bench"), benchmarkBookText(), 0644); err != nil {
		b.Fatal(err)
	}
	app, err := NewApp(dir, false)
	if err != nil {
		b.Fatal(err)
	}
	if !app.OpenBook("bench") {
		b.Fatal(app.Notice)
	}
	app.SetPage(len(app.Book.Pages) / 2)
	anchor := app.anchor

	// One tap per iteration. Alternate +/- so the setting never hits its limit.
	delta := 1
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		before := app.Settings
		change(app, delta)
		if app.Settings == before || app.Notice != "" || app.anchor != anchor {
			b.Fatalf("relayout failed at step %d: %s", i, app.Notice)
		}
		delta = -delta
	}
}

package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"novelreader/reader"
)

func savePNG(img *image.RGBA, dir, name string) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		fmt.Println("mkdir:", err)
		return
	}
	path := filepath.Join(dir, name)
	f, err := os.Create(path)
	if err != nil {
		fmt.Println("create:", err)
		return
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		fmt.Println("encode:", err)
		return
	}
	fmt.Println("wrote", path)
}

func render(app *reader.App, dir, name string) {
	app.MarkDirty()
	savePNG(app.Render(), dir, name)
}

func main() {
	dir := flag.String("dir", "preview_data", "preview data directory")
	out := flag.String("out", "previews", "output directory")
	flag.Parse()

	app, err := reader.NewApp(*dir, false)
	if err != nil {
		fmt.Println("new app:", err)
		os.Exit(1)
	}
	// Always start from the default daytime theme and weight so preview runs
	// are repeatable.
	if app.Settings.Night {
		app.ToggleNight()
	}
	if app.Settings.Weight != reader.DefaultFontWeight {
		app.ChangeWeight(reader.DefaultFontWeight - app.Settings.Weight)
	}

	app.ShowShelf()
	render(app, *out, "01-shelf.png")
	app.SetShelfPage(1)
	render(app, *out, "02-shelf-page2.png")
	app.ShowShelf()

	if len(app.Library) > 0 {
		if app.OpenBook(app.Library[0].ID) {
			render(app, *out, "03-reading.png")
			app.SetPage(1)
			render(app, *out, "04-reading-page2.png")
			app.SetPage(0)
			app.OpenMenu()
			render(app, *out, "05-menu.png")
			app.AskExit()
			render(app, *out, "05b-confirm-exit.png")
			app.CancelConfirm()
			app.CloseMenu()
			app.ChangeFont(2)
			render(app, *out, "06-reading-font22.png")
			app.OpenMenu()
			render(app, *out, "07-menu-font22.png")
			app.CloseMenu()
			app.ChangeFont(-2)
			app.ChangeGap(2)
			render(app, *out, "08-reading-gap3.png")
			app.ChangeGap(-2)

			// Stroke weight variants (default is bold, weight 2): medium and
			// regular, then back to the default.
			app.ChangeWeight(-1)
			render(app, *out, "08b-reading-weight1.png")
			app.ChangeWeight(-1)
			render(app, *out, "08c-reading-weight0.png")
			app.ChangeWeight(2)

			app.ShowShelf()
			render(app, *out, "09-shelf-after.png")

			// Same screens again in the night theme, then switch back so the
			// preview data directory stays in its daytime state.
			app.ToggleNight()
			render(app, *out, "10-shelf-night.png")
			app.AskExit()
			render(app, *out, "11-confirm-night.png")
			app.CancelConfirm()
			app.ReturnToReading()
			render(app, *out, "12-reading-night.png")
			app.OpenMenu()
			render(app, *out, "13-menu-night.png")
			app.CloseMenu()
			app.ToggleNight()
			app.ShowShelf()
		} else {
			fmt.Println("open book failed:", app.Notice)
		}
	}
}

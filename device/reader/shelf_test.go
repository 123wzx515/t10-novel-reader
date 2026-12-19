package reader

import "testing"

func rectContains(outer, inner Rect) bool {
	return inner.X >= outer.X && inner.Y >= outer.Y &&
		inner.X+inner.W <= outer.X+outer.W &&
		inner.Y+inner.H <= outer.Y+outer.H
}

func TestShelfHeaderButtonsHavePaddedHitAreas(t *testing.T) {
	cont, contHit := shelfContinueRect(), shelfContinueHitRect()
	exit, exitHit := shelfExitRect(), shelfExitHitRect()
	if !rectContains(contHit, cont) {
		t.Fatalf("continue hit area %+v does not cover its visible button %+v", contHit, cont)
	}
	if !rectContains(exitHit, exit) {
		t.Fatalf("exit hit area %+v does not cover its visible button %+v", exitHit, exit)
	}
	if contHit.X+contHit.W > exitHit.X {
		t.Fatalf("continue and exit hit areas overlap: %+v / %+v", contHit, exitHit)
	}
	if cont.X+cont.W > exit.X {
		t.Fatalf("continue and exit buttons overlap: %+v / %+v", cont, exit)
	}
	// The padded targets must stop before the first book row so a tap on a
	// book never gets stolen by the header.
	row0 := shelfRowRect(0)
	if contHit.Y+contHit.H > row0.Y || exitHit.Y+exitHit.H > row0.Y {
		t.Fatalf("header hit areas overlap first row: continue=%+v exit=%+v row0=%+v", contHit, exitHit, row0)
	}
	last := shelfRowRect(shelfRowsPerPage - 1)
	if last.Y+last.H > shelfFooterY {
		t.Fatalf("last book row %+v overlaps footer at y=%d", last, shelfFooterY)
	}
	if shelfFooterY+shelfFooterH > ScreenH {
		t.Fatalf("shelf footer extends past screen: %d > %d", shelfFooterY+shelfFooterH, ScreenH)
	}
}

func TestShelfContinueAcceptsLowTap(t *testing.T) {
	dir := t.TempDir()
	writeLongTestBook(t, dir)
	app, err := NewApp(dir, false)
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	if !app.OpenBook("b_progress") {
		t.Fatalf("OpenBook: %s", app.Notice)
	}
	app.SetPage(2)
	app.ShowShelf()
	if app.Mode != ModeShelf || app.Book == nil {
		t.Fatalf("ShowShelf state: mode=%v book=%v", app.Mode, app.Book)
	}

	// A tap that lands below the visible button (y=49, button ends at y=46)
	// but inside the padded target must still resume the open book.
	app.HandleTap(800, 49)
	if app.Mode != ModeRead {
		t.Fatalf("low tap on continue left mode=%v, want reading", app.Mode)
	}
	if app.Page != 2 {
		t.Fatalf("low tap on continue restored page %d, want 2", app.Page)
	}

	// The same vertical padding applies to the shelf exit button and still
	// opens the confirmation dialog instead of exiting directly.
	app.ShowShelf()
	app.HandleTap(900, 49)
	if app.Mode != ModeConfirm {
		t.Fatalf("low tap on shelf exit left mode=%v, want confirm", app.Mode)
	}
	app.CancelConfirm()
	if app.Mode != ModeShelf {
		t.Fatalf("cancel from shelf exit left mode=%v, want shelf", app.Mode)
	}

	// Normal centre taps keep working too.
	ctr := shelfContinueRect()
	app.HandleTap(ctr.X+ctr.W/2, ctr.Y+ctr.H/2)
	if app.Mode != ModeRead {
		t.Fatalf("centre tap on continue left mode=%v, want reading", app.Mode)
	}
}

func TestShelfTapOnBookRowStillOpensBook(t *testing.T) {
	dir := t.TempDir()
	writeLongTestBook(t, dir)
	app, err := NewApp(dir, false)
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	if !app.OpenBook("b_progress") {
		t.Fatalf("OpenBook: %s", app.Notice)
	}
	app.ShowShelf()
	row := shelfRowRect(0)
	app.HandleTap(row.X+row.W/2, row.Y+row.H/2)
	if app.Mode != ModeRead {
		t.Fatalf("tapping a book row left mode=%v, want reading", app.Mode)
	}
}

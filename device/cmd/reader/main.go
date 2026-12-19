package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"novelreader/reader"
)

const version = "1.2.2"

func main() {
	debug := flag.Bool("debug", false, "log taps and raw touch coordinates")
	dir := flag.String("dir", "/mnt/app/novel", "data directory")
	ver := flag.Bool("version", false, "print version and exit")
	daemon := flag.Bool("daemon", false, "detach a supervisor and launch the reader")
	supervise := flag.Bool("supervise", false, "internal: supervise one reader run")
	run := flag.Bool("run", false, "internal: run the UI")
	stop := flag.Bool("stop", false, "stop the reader and restore the stock app")
	flag.Parse()
	bookID := flag.Arg(0)

	if *ver {
		fmt.Println("novelreader", version)
		return
	}
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	switch {
	case *stop:
		stopExisting(*dir)
		return
	case *supervise:
		os.Exit(superviseRun(*dir, bookID, *debug))
	case *run:
		runUI(*dir, bookID, *debug)
		return
	case *daemon:
		os.Exit(daemonize(*dir, bookID, *debug))
	default:
		// The default mode is the detached supervisor, so "reader <book>"
		// behaves like the PC tool's launch action.
		os.Exit(daemonize(*dir, bookID, *debug))
	}
}

func runUI(dir, bookID string, debug bool) {
	app, err := reader.NewApp(dir, debug)
	if err != nil {
		log.Fatalf("init app: %v", err)
	}
	if bookID != "" {
		if !app.OpenBook(bookID) {
			log.Printf("open book %q failed, showing shelf: %s", bookID, app.Notice)
		}
	}

	fb, err := openFB()
	if err != nil {
		log.Fatalf("open framebuffer: %v", err)
	}
	defer fb.close()

	touch, err := openTouch()
	if err != nil {
		log.Fatalf("open touch: %v", err)
	}
	defer touch.close()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
	signal.Ignore(syscall.SIGHUP)

	log.Printf("run start version=%s dir=%s book=%q", version, dir, bookID)
	img := app.Render()
	if err := fb.present(img); err != nil {
		log.Fatalf("present initial frame: %v", err)
	}

	for {
		select {
		case <-sigCh:
			log.Printf("signal, saving and exiting")
			app.Save()
			return
		case act, ok := <-touch.Actions():
			if !ok {
				log.Printf("touch input closed, exiting")
				app.Save()
				return
			}
			if debug {
				if act.kind == touchTap {
					log.Printf("tap raw=(%d,%d) logical=(%d,%d)", act.rawX, act.rawY, act.x, act.y)
				} else {
					log.Printf("swipe raw=(%d,%d) logical=(%d,%d) delta=(%d,%d)", act.rawX, act.rawY, act.x, act.y, act.dx, act.dy)
				}
			}
			if act.kind == touchTap {
				app.HandleTap(act.x, act.y)
			} else {
				app.HandleSwipe(act.dx, act.dy)
			}
			if app.ExitRequested {
				log.Printf("exit requested from UI")
				app.Save()
				return
			}
			if app.Dirty() {
				img = app.Render()
				if err := fb.present(img); err != nil {
					log.Printf("present frame: %v", err)
				}
			}
		}
	}
}

package main

import (
	"encoding/binary"
	"os"
	"time"

	"novelreader/reader"
)

type touchKind int

const (
	touchTap touchKind = iota
	touchSwipe
)

type touchAction struct {
	kind       touchKind
	x, y       int // logical tap position, or swipe start
	dx, dy     int // logical swipe delta
	rawX, rawY int
}

// touchDev reads /dev/input/event0 in a dedicated goroutine. Using a blocking
// read in a goroutine (rather than O_NONBLOCK on an os.File) is important:
// Go's runtime poller turns non-blocking reads into blocking waits, which made
// the first version hang before the UI could appear.
type touchDev struct {
	f       *os.File
	actions chan touchAction
	done    chan struct{}

	sawBTN   bool
	btnDown  bool
	tracking int
	curX     int
	curY     int
	havePos  bool

	pressing bool
	startX   int
	startY   int
	lastX    int
	lastY    int
	downAt   time.Time
}

func openTouch() (*touchDev, error) {
	f, err := os.OpenFile("/dev/input/event0", os.O_RDONLY, 0)
	if err != nil {
		return nil, err
	}
	t := &touchDev{
		f:        f,
		actions:  make(chan touchAction, 32),
		done:     make(chan struct{}),
		tracking: -1,
	}
	go t.loop()
	return t, nil
}

func (t *touchDev) Actions() <-chan touchAction { return t.actions }

func (t *touchDev) close() {
	select {
	case <-t.done:
	default:
		close(t.done)
	}
	_ = t.f.Close()
}

func touchAbs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func (t *touchDev) loop() {
	defer close(t.actions)
	buf := make([]byte, 16*64)
	for {
		n, err := t.f.Read(buf)
		if err != nil || n <= 0 {
			return
		}
		for off := 0; off+16 <= n; off += 16 {
			ev := buf[off : off+16]
			typ := binary.LittleEndian.Uint16(ev[8:10])
			code := binary.LittleEndian.Uint16(ev[10:12])
			val := int32(binary.LittleEndian.Uint32(ev[12:16]))
			switch typ {
			case 3: // EV_ABS
				switch code {
				case 53: // ABS_MT_POSITION_X
					t.curX = int(val)
					t.havePos = true
				case 54: // ABS_MT_POSITION_Y
					t.curY = int(val)
					t.havePos = true
				case 57: // ABS_MT_TRACKING_ID
					t.tracking = int(val)
				}
			case 1: // EV_KEY
				if code == 330 { // BTN_TOUCH
					t.btnDown = val != 0
					t.sawBTN = true
				}
			case 0: // EV_SYN
				if code == 0 {
					for _, act := range t.onSync() {
						select {
						case t.actions <- act:
						case <-t.done:
							return
						}
					}
				}
			}
		}
	}
}

func (t *touchDev) onSync() []touchAction {
	down := t.btnDown
	if !t.sawBTN {
		down = t.tracking >= 0
	}
	if down {
		if !t.havePos {
			return nil
		}
		if !t.pressing {
			t.pressing = true
			t.startX, t.startY = t.curX, t.curY
			t.lastX, t.lastY = t.curX, t.curY
			t.downAt = time.Now()
		} else {
			t.lastX, t.lastY = t.curX, t.curY
		}
		return nil
	}
	if !t.pressing {
		return nil
	}
	t.pressing = false

	sx, sy := reader.RawToLogical(t.startX, t.startY)
	ex, ey := reader.RawToLogical(t.lastX, t.lastY)
	dx, dy := ex-sx, ey-sy
	dur := time.Since(t.downAt)

	if touchAbs(dx) >= 32 && touchAbs(dx) > touchAbs(dy)*5/4 {
		return []touchAction{{kind: touchSwipe, x: sx, y: sy, dx: dx, dy: dy, rawX: t.startX, rawY: t.startY}}
	}
	if touchAbs(dy) >= 32 && touchAbs(dy) > touchAbs(dx)*5/4 {
		return []touchAction{{kind: touchSwipe, x: sx, y: sy, dx: dx, dy: dy, rawX: t.startX, rawY: t.startY}}
	}
	if touchAbs(dx) <= 24 && touchAbs(dy) <= 24 && dur < 1200*time.Millisecond {
		return []touchAction{{kind: touchTap, x: sx, y: sy, rawX: t.startX, rawY: t.startY}}
	}
	return nil
}

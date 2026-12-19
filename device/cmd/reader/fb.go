package main

import (
	"fmt"
	"image"
	"os"
)

const (
	fbW        = 480
	fbH        = 960
	fbPageSize = fbW * fbH * 4
	fbXOffset  = 120
)

type fbDev struct {
	f   *os.File
	buf []byte
}

func openFB() (*fbDev, error) {
	f, err := os.OpenFile("/dev/fb0", os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	return &fbDev{f: f, buf: make([]byte, fbPageSize)}, nil
}

func (d *fbDev) close() {
	if d.f != nil {
		_ = d.f.Close()
	}
}

// present converts the 960x240 RGBA canvas into the pen's portrait
// framebuffer. The visible screen is the middle 240 columns of the
// 480x960 framebuffer, rotated 90 degrees clockwise. We fill that region
// with BGRA pixels and write the frame to both halves of the virtual
// framebuffer (the display may flip between them).
func (d *fbDev) present(img *image.RGBA) error {
	if img == nil || img.Bounds().Dx() != 960 || img.Bounds().Dy() != 240 {
		return fmt.Errorf("unexpected canvas size")
	}
	buf := d.buf
	// The area outside the visible middle strip stays zero (black/transparent),
	// matching the stock app's framebuffer.
	for yf := 0; yf < fbH; yf++ {
		// fb row yf is logical column (959-yf), read from top to bottom
		// (logical y = 0..239).
		lx := 959 - yf
		dst := buf[yf*fbW*4+fbXOffset*4:]
		for ly := 0; ly < 240; ly++ {
			so := ly*img.Stride + lx*4
			do := ly * 4
			dst[do] = img.Pix[so+2]
			dst[do+1] = img.Pix[so+1]
			dst[do+2] = img.Pix[so]
			dst[do+3] = 0xFF
		}
	}
	if _, err := d.f.WriteAt(buf, 0); err != nil {
		return err
	}
	// Second half of fb0's virtual 480x1920 area. If the active buffer is the
	// first half this write is harmless; if it flips, both halves are current.
	if _, err := d.f.WriteAt(buf, fbPageSize); err != nil {
		return err
	}
	return nil
}

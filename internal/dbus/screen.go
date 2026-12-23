package dbus

import (
	"fmt"
	"image"
	"image/color"
)

const (
	scr         = 0x6d
	stride      = 240 / 8
	screenBytes = stride * 128
)

// Screenshot returns the visible monochrome display.
func (l *Link) Screenshot() (image.Image, error) {
	data, err := l.receiveData(scr)
	if err != nil {
		return nil, err
	}

	// All models send the same framebuffer, including the TI-89's hidden pixels.
	if len(data) != screenBytes {
		return nil, fmt.Errorf("invalid screen size: got %d bytes, want %d", len(data), screenBytes)
	}
	width, height := 240, 128
	if l.ID() == 0x98 {
		width, height = 160, 100
	}
	img := image.NewPaletted(image.Rect(0, 0, width, height), color.Palette{color.White, color.Black})
	for y := range height {
		for x := range width {
			b := data[y*stride+x/8]
			img.SetColorIndex(x, y, (b>>(7-x%8))&1)
		}
	}
	return img, nil
}

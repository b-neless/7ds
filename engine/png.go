package engine

import (
	"image"
	"image/color"
	"image/png"
	"os"
)

// SavePNG writes an image to disk (used for screenshots and headless tests).
func SavePNG(m *Image, path string) error {
	out := image.NewNRGBA(image.Rect(0, 0, m.W, m.H))
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			c := m.Pix[y*m.W+x]
			out.SetNRGBA(x, y, color.NRGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), uint8(c >> 24)})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, out)
}

package viz

import (
	"image"
	"image/color"
)

// Icon renders a square icon (size x size): dark tile with glowing bars.
func Icon(size int) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, size, size))
	hs := []float64{.35, .7, .5, .9, .6}
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			fx, fy := float64(x)/float64(size), float64(y)/float64(size)
			c := color.RGBA{10, 10, 20, 255}
			bi := int(fx * 5.0)
			frac := fx*5 - float64(bi)
			if bi < 5 && frac > 0.18 && frac < 0.82 && fy > 0.9-hs[bi]*0.75 && fy < 0.9 && fy > 0.1 {
				c = mix(themes[Neon].lo, themes[Neon].hi, hs[bi])
			}
			out.SetRGBA(x, y, c)
		}
	}
	return out
}

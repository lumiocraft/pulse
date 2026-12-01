package viz

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
)

// NewStageRenderer makes a 360 x 640 portrait canvas for external capture.
// It does not record video or access the screen.
func NewStageRenderer(n int, mode int, captions bool) *Renderer {
	scale := 1.4
	if n >= 3 {
		scale = 1.2
	}
	return &Renderer{W: 360, H: 640, N: n, Stage: mode, Captions: captions, stageInner: NewRenderer(1, scale), img: image.NewRGBA(image.Rect(0, 0, 360, 640))}
}

func (r *Renderer) stageRender(sc Scene) *image.RGBA {
	bg := color.RGBA{0x1c, 0x1b, 0x19, 255}
	ink := color.RGBA{0xf4, 0xef, 0xe6, 255}
	switch r.Stage {
	case 2:
		bg = color.RGBA{0, 0, 0, 255}
	case 3:
		bg = color.RGBA{0, 255, 0, 255}
	case 4:
		bg = color.RGBA{}
	}
	draw.Draw(r.img, r.img.Bounds(), &image.Uniform{bg}, image.Point{}, draw.Src)
	// stack one panel per theme down the frame
	n := len(sc.Panels)
	if n < 1 {
		return r.img
	}
	if n > 3 {
		n = 3
	}
	inner := r.stageInner
	ph := inner.H
	y := (640 - (n*ph + (n-1)*14)) / 2
	if n >= 3 {
		y = 85
	}
	for i := 0; i < n; i++ {
		one := Scene{Panels: sc.Panels[i : i+1], Beat: sc.Beat, Col: sc.Col, Zs: sc.Zs, T: sc.T}
		src := inner.Render(one)
		off := image.Pt((360-src.Bounds().Dx())/2, y)
		draw.Draw(r.img, src.Bounds().Add(off), src, image.Point{}, draw.Over)
		y += src.Bounds().Dy() + 14
	}
	if r.Captions {
		label := "LOCKED IN"
		if sc.Beat > .6 {
			label = "DROP"
		}
		if sc.Zs > .6 {
			label = "STANDBY"
		}
		stageText(r.img, label, 30, 5, ink)
		stageText(r.img, fmt.Sprintf("COMBO %d", r.Combo), 596, 3, ink)
	}
	w := int(260 * sc.Beat)
	if w < 2 {
		w = 2
	}
	draw.Draw(r.img, image.Rect(50, 624, 50+w, 630), &image.Uniform{ink}, image.Point{}, draw.Src)
	return r.img
}

var stageGlyph = map[rune][]string{
	'A': {"010", "101", "111", "101", "101"}, 'B': {"110", "101", "110", "101", "110"}, 'C': {"011", "100", "100", "100", "011"}, 'D': {"110", "101", "101", "101", "110"}, 'E': {"111", "100", "110", "100", "111"}, 'F': {"111", "100", "110", "100", "100"}, 'G': {"011", "100", "101", "101", "011"}, 'H': {"101", "101", "111", "101", "101"}, 'I': {"111", "010", "010", "010", "111"}, 'K': {"101", "101", "110", "101", "101"}, 'L': {"100", "100", "100", "100", "111"}, 'M': {"10001", "11011", "10101", "10001", "10001"}, 'N': {"1001", "1101", "1011", "1001", "1001"}, 'O': {"010", "101", "101", "101", "010"}, 'P': {"110", "101", "110", "100", "100"}, 'Q': {"010", "101", "101", "111", "011"}, 'R': {"110", "101", "110", "101", "101"}, 'S': {"011", "100", "010", "001", "110"}, 'T': {"111", "010", "010", "010", "010"}, 'U': {"101", "101", "101", "101", "111"}, 'V': {"101", "101", "101", "101", "010"}, 'Y': {"101", "101", "010", "010", "010"},
	'0': {"111", "101", "101", "101", "111"}, '1': {"010", "110", "010", "010", "111"}, '2': {"110", "001", "010", "100", "111"}, '3': {"110", "001", "010", "001", "110"}, '4': {"101", "101", "111", "001", "001"}, '5': {"111", "100", "110", "001", "110"}, '6': {"011", "100", "111", "101", "111"}, '7': {"111", "001", "010", "010", "010"}, '8': {"111", "101", "111", "101", "111"}, '9': {"111", "101", "111", "001", "110"},
}

func stageText(im *image.RGBA, text string, y, s int, c color.RGBA) {
	w := 0
	for _, ch := range text {
		g := stageGlyph[ch]
		if len(g) == 0 {
			w += 3 * s
		} else {
			w += (len(g[0]) + 1) * s
		}
	}
	x := (im.Bounds().Dx() - w) / 2
	for _, ch := range text {
		g := stageGlyph[ch]
		if len(g) == 0 {
			x += 3 * s
			continue
		}
		for yy, row := range g {
			for xx, v := range row {
				if v == '1' {
					draw.Draw(im, image.Rect(x+xx*s, y+yy*s, x+(xx+1)*s, y+(yy+1)*s), &image.Uniform{c}, image.Point{}, draw.Src)
				}
			}
		}
		x += (len(g[0]) + 1) * s
	}
}

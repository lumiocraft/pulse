package viz

import (
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"io"
	"sort"

	"github.com/lumiocraft/lumio-pulse/internal/beat"
)

// DemoFrames renders a scripted dance to a synthetic beat (used for the README GIF and --export-gif).
func DemoFrames(scale float64, bpm float64, seconds float64, bg color.RGBA, kinds ...Kind) []*image.RGBA {
	m := NewModel(11, kinds...)
	m.Style = Auto
	r := NewRenderer(len(kinds), scale)
	d := beat.New()
	const fps = 25.0
	dt := 1 / fps
	period := 60 / bpm
	var out []*image.RGBA
	// warm up at 60 fps so the tempo locks before the first captured frame
	t := 0.0
	step := func(dt float64) {
		ph := t - period*float64(int(t/period))
		peak := 0.1 + 0.65*expf(-ph/0.09)
		o := d.Feed(peak, dt)
		m.Update(dt, o)
		t += dt
	}
	for i := 0; i < 60*8; i++ {
		step(1.0 / 60)
	}
	for n := 0; n < int(seconds*fps); n++ {
		for k := 0; k < 2; k++ {
			step(dt / 2)
		}
		fr := image.NewRGBA(image.Rect(0, 0, r.W, r.H))
		draw.Draw(fr, fr.Bounds(), &image.Uniform{bg}, image.Point{}, draw.Src)
		draw.Draw(fr, fr.Bounds(), r.Render(m.Scene()), image.Point{}, draw.Over)
		out = append(out, fr)
	}
	return out
}

func expf(x float64) float64 {
	// small exp for x <= 0 without importing math twice in this file
	r, term := 1.0, 1.0
	for i := 1; i < 30; i++ {
		term *= x / float64(i)
		r += term
	}
	if x < -6 {
		return 0
	}
	return r
}

// WriteGIF encodes frames as a looping GIF with a palette built from the frames themselves.
func WriteGIF(w io.Writer, frames []*image.RGBA, delayCS int) error {
	counts := map[uint32]int{}
	for _, f := range frames {
		for i := 0; i+3 < len(f.Pix); i += 4 {
			k := uint32(f.Pix[i])<<16 | uint32(f.Pix[i+1])<<8 | uint32(f.Pix[i+2])
			counts[k]++
		}
	}
	keys := make([]uint32, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if counts[keys[i]] != counts[keys[j]] {
			return counts[keys[i]] > counts[keys[j]]
		}
		return keys[i] < keys[j]
	})
	if len(keys) > 255 {
		keys = keys[:255]
	}
	pal := color.Palette{}
	for _, k := range keys {
		pal = append(pal, color.RGBA{uint8(k >> 16), uint8(k >> 8), uint8(k), 255})
	}
	g := &gif.GIF{LoopCount: 0}
	for _, f := range frames {
		p := image.NewPaletted(f.Bounds(), pal)
		draw.Draw(p, p.Bounds(), f, image.Point{}, draw.Src)
		g.Image = append(g.Image, p)
		g.Delay = append(g.Delay, delayCS)
	}
	return gif.EncodeAll(w, g)
}

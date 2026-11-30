// Lumio Pulse: dark, glowing audio visualizer themes for your desktop.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"

	"github.com/botyoiu852/lumio-pulse/internal/viz"
)

var version = "1.0.0"

func main() {
	var (
		gifOut  = flag.String("export-gif", "", "write a demo to this .gif file and exit")
		sheet   = flag.String("export-sheet", "", "write a PNG sheet of every theme and exit")
		scale   = flag.Float64("scale", 0, "panel size multiplier (0.6 tiny .. 1.4 large); default uses your saved size")
		selftst = flag.Bool("selftest", false, "run a short automatic check of the window and exit")
		showVer = flag.Bool("version", false, "print the version and exit")
	)
	flag.Parse()
	switch {
	case *showVer:
		fmt.Println("Lumio Pulse", version)
	case *gifOut != "":
		s := *scale
		if s <= 0 {
			s = 0.8
		}
		bg := color.RGBA{0x05, 0x05, 0x0a, 0xff}
		var frames []*image.RGBA
		for i, k := range [][]viz.Kind{{viz.Neon}, {viz.Aura, viz.Void}, {viz.Glitch, viz.Synthwave, viz.Matrix}} {
			_ = i
			frames = append(frames, viz.DemoFrames(s, 124, 3.2, bg, k...)...)
		}
		frames = pad(frames, bg)
		f, err := os.Create(*gifOut)
		check(err)
		defer f.Close()
		check(viz.WriteGIF(f, frames, 4))
	case *sheet != "":
		check(writeSheet(*sheet))
	default:
		if err := run(*scale, *selftst); err != nil {
			fmt.Fprintln(os.Stderr, "lumio-pulse:", err)
			os.Exit(1)
		}
	}
}

// pad centres every frame on the largest canvas so the GIF has one size.
func pad(fr []*image.RGBA, bg color.RGBA) []*image.RGBA {
	w, h := 0, 0
	for _, f := range fr {
		if f.Bounds().Dx() > w {
			w = f.Bounds().Dx()
		}
		if f.Bounds().Dy() > h {
			h = f.Bounds().Dy()
		}
	}
	out := make([]*image.RGBA, len(fr))
	for i, f := range fr {
		o := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.Draw(o, o.Bounds(), &image.Uniform{bg}, image.Point{}, draw.Src)
		off := image.Pt((w-f.Bounds().Dx())/2, 0)
		draw.Draw(o, f.Bounds().Add(off), f, image.Point{}, draw.Src)
		out[i] = o
	}
	return out
}

func writeSheet(path string) error {
	bg := color.RGBA{0x05, 0x05, 0x0a, 0xff}
	r := viz.NewRenderer(int(viz.NumKinds), 0.75)
	var kinds []viz.Kind
	for k := viz.Kind(0); k < viz.NumKinds; k++ {
		kinds = append(kinds, k)
	}
	m := viz.NewModel(5, kinds...)
	m.Style = viz.Bars
	for i := 0; i < 40; i++ {
		m.Update(1.0/30, beatOut(i))
	}
	img := image.NewRGBA(image.Rect(0, 0, r.W, r.H))
	draw.Draw(img, img.Bounds(), &image.Uniform{bg}, image.Point{}, draw.Src)
	draw.Draw(img, img.Bounds(), r.Render(m.Scene()), image.Point{}, draw.Over)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

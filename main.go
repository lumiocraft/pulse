// Pulse: flat, warm audio visualizer themes for your desktop.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"

	"github.com/lumiocraft/pulse/internal/viz"
)

var version = "1.2.0"

func main() {
	var (
		gifOut  = flag.String("export-gif", "", "write a demo to this .gif file and exit")
		sheet   = flag.String("export-sheet", "", "write a PNG sheet of every theme and exit")
		scale   = flag.Float64("scale", 0, "panel size multiplier (0.6 tiny .. 1.4 large); default uses your saved size")
		selftst = flag.Bool("selftest", false, "run a short automatic check of the window and exit")
		showVer = flag.Bool("version", false, "print the version and exit")
	)
	flag.Parse()
	if *scale != 0 && (*scale < 0.6 || *scale > 1.4) {
		fmt.Fprintln(os.Stderr, "pulse: -scale must be between 0.6 and 1.4 (0 uses your saved size)")
		os.Exit(2)
	}
	switch {
	case *showVer:
		fmt.Println("Pulse", version)
	case *gifOut != "":
		s := *scale
		if s <= 0 {
			s = 0.8
		}
		bg := color.RGBA{0x1c, 0x1b, 0x19, 0xff}
		var frames []*image.RGBA
		for i, k := range [][]viz.Kind{{viz.Flame}, {viz.Honey, viz.Void}, {viz.Cut, viz.Sunset, viz.Fern}} {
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
			fmt.Fprintln(os.Stderr, "pulse:", err)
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
	bg := color.RGBA{0x1c, 0x1b, 0x19, 0xff}
	half := int(viz.NumKinds) / 2
	var rows []*image.RGBA
	for row := 0; row < 2; row++ {
		r := viz.NewRenderer(half, 0.75)
		var kinds []viz.Kind
		for k := viz.Kind(row * half); k < viz.Kind((row+1)*half); k++ {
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
		rows = append(rows, img)
	}
	w, h := rows[0].Bounds().Dx(), rows[0].Bounds().Dy()
	out := image.NewRGBA(image.Rect(0, 0, w, h*2+8))
	draw.Draw(out, out.Bounds(), &image.Uniform{bg}, image.Point{}, draw.Src)
	draw.Draw(out, image.Rect(0, 0, w, h), rows[0], image.Point{}, draw.Src)
	draw.Draw(out, image.Rect(0, h+8, w, 2*h+8), rows[1], image.Point{}, draw.Src)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, out)
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

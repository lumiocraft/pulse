package viz

import (
	"image"
	"image/color"
	"image/draw"
	"math"
)

// Design units: every panel is PanelW x PanelH, the real size is units * scale.
const (
	PanelW = 240
	PanelH = 130
)

type theme struct {
	lo, hi, bg, accent color.RGBA
}

func rgb(r, g, b uint8) color.RGBA { return color.RGBA{r, g, b, 255} }

var themes = [NumKinds]theme{
	Flame:  {rgb(0xb8, 0x3a, 0x12), rgb(0xff, 0x8a, 0x3d), rgb(0x1c, 0x1b, 0x19), rgb(0xe8, 0x74, 0x3b)},
	Honey:  {rgb(0xa6, 0x6a, 0x00), rgb(0xff, 0xd1, 0x66), rgb(0x1c, 0x1b, 0x19), rgb(0xe6, 0xa5, 0x32)},
	Void:   {rgb(0x66, 0x66, 0x66), rgb(0xff, 0xff, 0xff), rgb(0x00, 0x00, 0x00), rgb(0xff, 0xff, 0xff)},
	Cut:    {rgb(0xd6, 0x28, 0x39), rgb(0xf4, 0xef, 0xe6), rgb(0x1c, 0x1b, 0x19), rgb(0xd6, 0x28, 0x39)},
	Sunset: {rgb(0xe5, 0x48, 0x6b), rgb(0xff, 0xb3, 0x47), rgb(0x22, 0x1a, 0x18), rgb(0xe8, 0x74, 0x3b)},
	Fern:   {rgb(0x2f, 0x6b, 0x2a), rgb(0x9c, 0xd0, 0x6a), rgb(0x16, 0x1a, 0x14), rgb(0x8d, 0xb2, 0x55)},
	Coal:   {rgb(0xb3, 0x12, 0x00), rgb(0xff, 0xd1, 0x4d), rgb(0x1a, 0x14, 0x12), rgb(0xff, 0x5a, 0x1f)},
	Sand:   {rgb(0x8f, 0x7d, 0x5a), rgb(0xf2, 0xe6, 0xc9), rgb(0x1c, 0x1b, 0x19), rgb(0xd9, 0xc9, 0xa8)},
	Phonk:  {rgb(0x6b, 0x00, 0x10), rgb(0xff, 0x2a, 0x2a), rgb(0x0a, 0x08, 0x08), rgb(0xff, 0x2a, 0x2a)},
	Rose:   {rgb(0xb0, 0x44, 0x62), rgb(0xf7, 0xa8, 0xb8), rgb(0x1f, 0x1a, 0x1b), rgb(0xe5, 0x78, 0x8f)},
	Lime:   {rgb(0x5c, 0x8a, 0x1e), rgb(0xd4, 0xe1, 0x57), rgb(0x16, 0x19, 0x12), rgb(0xb5, 0xd0, 0x3a)},
	Gold:   {rgb(0x8a, 0x5a, 0x00), rgb(0xff, 0xe0, 0x7a), rgb(0x1c, 0x1b, 0x19), rgb(0xff, 0xc2, 0x2e)},
}

// Renderer draws scenes. It reuses one image, so the result is only valid until the next Render.
type Renderer struct {
	Stage, Combo int
	Captions     bool
	stageInner   *Renderer
	Scale        float64
	N            int
	W, H         int
	img          *image.RGBA
}

// NewRenderer makes a renderer for n panels at the given scale (1.0 = 240x130 px per panel).
func NewRenderer(n int, scale float64) *Renderer {
	if n > 16 {
		n = 16
	}
	if n < 1 {
		n = 1
	}
	if math.IsNaN(scale) || math.IsInf(scale, 0) {
		scale = 1
	}
	scale = math.Max(0.3, math.Min(4, scale))
	w := int(math.Round(PanelW * float64(n) * scale))
	h := int(math.Round(PanelH * scale))
	return &Renderer{Scale: scale, N: n, W: w, H: h, img: image.NewRGBA(image.Rect(0, 0, w, h))}
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	t = math.Max(0, math.Min(1, t))
	f := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t) }
	return color.RGBA{f(a.R, b.R), f(a.G, b.G), f(a.B, b.B), 255}
}

// blend composites c with extra opacity a over the premultiplied pixel.
func (r *Renderer) blend(x, y int, c color.RGBA, a float64) {
	if x < 0 || y < 0 || x >= r.W || y >= r.H || a <= 0 {
		return
	}
	if a > 1 {
		a = 1
	}
	a *= float64(c.A) / 255
	i := r.img.PixOffset(x, y)
	p := r.img.Pix[i : i+4 : i+4]
	ia := 1 - a
	p[0] = uint8(float64(c.R)*a + float64(p[0])*ia)
	p[1] = uint8(float64(c.G)*a + float64(p[1])*ia)
	p[2] = uint8(float64(c.B)*a + float64(p[2])*ia)
	p[3] = uint8(255*a + float64(p[3])*ia)
}

func (r *Renderer) rect(x0, y0, x1, y1 float64, c color.RGBA, a float64) {
	for y := int(math.Floor(y0)); y < int(math.Ceil(y1)); y++ {
		for x := int(math.Floor(x0)); x < int(math.Ceil(x1)); x++ {
			r.blend(x, y, c, a)
		}
	}
}

// disc paints a flat, hard-edged circle (one pixel of anti-aliasing).
func (r *Renderer) disc(cx, cy, rad float64, c color.RGBA, a float64) {
	for y := int(cy - rad - 1); y <= int(cy+rad+1); y++ {
		for x := int(cx - rad - 1); x <= int(cx+rad+1); x++ {
			d := math.Hypot(float64(x)-cx, float64(y)-cy)
			if d <= rad+0.5 {
				r.blend(x, y, c, a*math.Min(1, rad+0.5-d))
			}
		}
	}
}

// line draws a segment as hard-edged round dots (design units already scaled to pixels).
func (r *Renderer) line(x0, y0, x1, y1, w float64, c color.RGBA, a float64) {
	n := int(math.Max(1, math.Hypot(x1-x0, y1-y0)/(w*0.5+0.5)))
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		x, y := x0+(x1-x0)*t, y0+(y1-y0)*t
		for dy := -w; dy <= w; dy++ {
			for dx := -w; dx <= w; dx++ {
				d := math.Hypot(dx, dy)
				if d <= w {
					r.blend(int(x+dx), int(y+dy), c, a*math.Min(1, (w+0.5-d)))
				}
			}
		}
	}
}

// roundedBG fills the panel with the theme background.
func (r *Renderer) roundedBG(ox, w, h float64, th theme, alpha, pulse float64) {
	rad := 14 * r.Scale
	for y := 0; y < int(h); y++ {
		for x := int(ox); x < int(ox+w); x++ {
			lx, ly := float64(x)-ox, float64(y)
			dx := math.Max(rad-lx, lx-(w-rad))
			dy := math.Max(rad-ly, ly-(h-rad))
			if dx > 0 && dy > 0 && math.Hypot(dx, dy) > rad {
				continue
			}
			r.blend(x, y, th.bg, alpha)
			edge := math.Min(math.Min(lx, w-lx), math.Min(ly, h-ly))
			if edge < 1.5*r.Scale {
				r.blend(x, y, th.accent, 0.35+0.55*pulse)
			}
		}
	}
}

// Render draws a scene.
func (r *Renderer) Render(sc Scene) *image.RGBA {
	if r.Stage > 0 {
		return r.stageRender(sc)
	}
	draw.Draw(r.img, r.img.Bounds(), image.Transparent, image.Point{}, draw.Src)
	for i := 0; i < r.N && i < len(sc.Panels); i++ {
		r.panel(sc.Panels[i], float64(i)*PanelW*r.Scale, sc)
	}
	return r.img
}

func (r *Renderer) panel(p Panel, ox float64, sc Scene) {
	th := themes[p.Kind%NumKinds]
	s := r.Scale
	w, h := PanelW*s, PanelH*s
	dim := 1 - 0.65*sc.Zs
	r.roundedBG(ox, w, h, th, 1, p.Pulse*dim)
	cx, cy := ox+w/2, h/2
	// backdrops: flat shapes only
	switch p.Kind {
	case Sunset:
		r.synthBackdrop(ox, w, h, th, p, sc.T, dim)
	case Fern:
		r.matrixRain(ox, w, h, th, p, sc.T, dim)
	}
	switch p.Style {
	case Mirror:
		r.drawBars(p, ox, w, h, th, dim, true)
	case Radial:
		r.drawRadial(p, cx, cy, h, th, dim)
	case Wave:
		r.drawWave(p, ox, w, h, th, sc.T, dim)
	case Rings:
		r.drawRings(p, cx, cy, w, h, th, dim)
	case Dots:
		r.drawDots(p, ox, w, h, th, dim)
	default:
		r.drawBars(p, ox, w, h, th, dim, false)
	}
	if p.Kind == Cut && p.Pulse > 0.45 {
		r.glitchSlices(ox, w, h, sc.T, p.Pulse)
	}
}

func (r *Renderer) drawBars(p Panel, ox, w, h float64, th theme, dim float64, mirror bool) {
	s := r.Scale
	pad := 12 * s
	bw := (w - 2*pad) / NBars
	base := h - 14*s
	maxH := h - 34*s
	if mirror {
		base = h / 2
		maxH = h/2 - 14*s
	}
	for i := 0; i < NBars; i++ {
		v := p.Bars[i]
		bh := math.Max(2*s, v*maxH)
		x0 := ox + pad + float64(i)*bw
		x1 := x0 + bw*0.72
		col := mix(th.lo, th.hi, v)
		if p.Kind == Void {
			col = mix(th.lo, th.hi, 0.3+0.7*v)
		}
		r.rect(x0, base-bh, x1, base, col, 0.95*dim)
		r.rect(x0, base-bh, x1, base-bh+2*s, th.hi, dim)
		if mirror {
			r.rect(x0, base, x1, base+bh, col, 0.55*dim)
		}
	}
}

func (r *Renderer) drawRadial(p Panel, cx, cy, h float64, th theme, dim float64) {
	s := r.Scale
	r0 := (h*0.2 + p.Pulse*6*s)
	n := NBars * 2
	for i := 0; i < n; i++ {
		a := float64(i) / float64(n) * 2 * math.Pi
		idx := i % NBars
		if i >= NBars {
			idx = NBars - 1 - i%NBars // mirror so the ring is symmetric
		}
		v := p.Bars[idx]
		l := 3*s + v*h*0.32
		ca, sa := math.Cos(a), math.Sin(a)
		col := mix(th.lo, th.hi, v)
		r.line(cx+ca*r0, cy+sa*r0, cx+ca*(r0+l), cy+sa*(r0+l), 1.2*s, col, 0.9*dim)
	}
	for k := 0; k < 56; k++ {
		a := float64(k) / 56 * 2 * math.Pi
		r.blend(int(cx+math.Cos(a)*r0), int(cy+math.Sin(a)*r0), th.accent, 0.8*dim)
	}
}

func (r *Renderer) drawWave(p Panel, ox, w, h float64, th theme, t, dim float64) {
	s := r.Scale
	cy := h / 2
	amp := h * 0.38
	px, py := 0.0, 0.0
	for i := 0; i < NBars; i++ {
		x := ox + 12*s + float64(i)/(NBars-1)*(w-24*s)
		sg := math.Sin(float64(i)*0.7 + t*3)
		y := cy + sg*p.Bars[i]*amp
		if i > 0 {
			col := mix(th.lo, th.hi, p.Bars[i])
			r.line(px, py, x, y, 1.1*s, col, 0.95*dim)
		}
		px, py = x, y
	}
}

func (r *Renderer) synthBackdrop(ox, w, h float64, th theme, p Panel, t, dim float64) {
	hor := h * 0.62
	r.sun(ox+w/2, hor, h*(0.2+0.04*p.Pulse), th.hi, dim)
	for k := 0; k < 7; k++ {
		f := math.Mod(float64(k)/7+t*0.25, 1)
		y := hor + (h-hor)*f*f
		r.rect(ox+8*r.Scale, y, ox+w-8*r.Scale, y+1, th.accent, 0.8*dim)
	}
	r.rect(ox+8*r.Scale, hor, ox+w-8*r.Scale, hor+1.5, th.accent, 0.8*dim)
}

// sun is a flat half disc sitting on the horizon line.
func (r *Renderer) sun(cx, hor, rad float64, c color.RGBA, a float64) {
	for y := int(hor - rad - 1); y < int(hor); y++ {
		for x := int(cx - rad - 1); x <= int(cx+rad+1); x++ {
			d := math.Hypot(float64(x)-cx, float64(y)-hor)
			if d <= rad+0.5 {
				r.blend(x, y, c, a*math.Min(1, rad+0.5-d))
			}
		}
	}
}

func (r *Renderer) matrixRain(ox, w, h float64, th theme, p Panel, t, dim float64) {
	s := r.Scale
	cols := int(w / (9 * s))
	for c := 0; c < cols; c++ {
		sp := 18 + 30*float64((c*37)%11)/11 + 60*p.Level
		y := math.Mod(t*sp*s+float64(c*53%97)*s, h+40*s) - 20*s
		x := ox + (float64(c)+0.5)*9*s
		for k := 0; k < 6; k++ {
			col := th.lo
			if k == 0 {
				col = th.hi
			}
			r.rect(x, y-float64(k)*5*s, x+2*s, y-float64(k)*5*s+3*s, col, dim)
		}
	}
}

// glitchSlices shifts a few bands of rows sideways on a beat.
func (r *Renderer) glitchSlices(ox, w, h, t, pulse float64) {
	rows := 4
	for k := 0; k < rows; k++ {
		y0 := int(math.Mod(t*977+float64(k)*131, h-8))
		hh := 3 + (k*5)%9
		dx := int((pulse - 0.4) * 30 * math.Sin(t*50+float64(k)))
		if dx == 0 {
			continue
		}
		for y := y0; y < y0+hh && y < r.H; y++ {
			row := make([]byte, int(w)*4)
			src := r.img.PixOffset(int(ox), y)
			copy(row, r.img.Pix[src:src+len(row)])
			for x := 0; x < int(w); x++ {
				sx := x - dx
				if sx < 0 || sx >= int(w) {
					continue
				}
				copy(r.img.Pix[src+x*4:src+x*4+4], row[sx*4:sx*4+4])
			}
		}
	}
}

// drawRings sends solid rings outward on every beat.
func (r *Renderer) drawRings(p Panel, cx, cy, w, h float64, th theme, dim float64) {
	s := r.Scale
	maxR := h * 0.46
	for k := 0; k < 4; k++ {
		f := math.Mod(p.Phase+float64(k)/4, 1)
		rad := (0.12 + 0.88*f) * maxR
		a := dim
		col := mix(th.hi, th.lo, f)
		steps := int(2 * math.Pi * rad / (1.2 * s))
		if steps < 24 {
			steps = 24
		}
		for i := 0; i < steps; i++ {
			an := float64(i) / float64(steps) * 2 * math.Pi
			x, y := cx+math.Cos(an)*rad*1.6, cy+math.Sin(an)*rad
			r.line(x, y, x, y, (0.5+1.8*(1-f))*s, col, a)
		}
	}
	r.disc(cx, cy, maxR*(0.06+0.08*p.Pulse), th.hi, dim)
}

// drawDots lights a grid of round LEDs, one column per pair of bands.
func (r *Renderer) drawDots(p Panel, ox, w, h float64, th theme, dim float64) {
	s := r.Scale
	cols, rows := NBars/2, 7
	gx := (w - 24*s) / float64(cols)
	gy := (h - 28*s) / float64(rows)
	for c := 0; c < cols; c++ {
		v := (p.Bars[c*2] + p.Bars[c*2+1]) / 2
		lit := int(v*float64(rows) + 0.5)
		for k := 0; k < rows; k++ {
			x := ox + 12*s + (float64(c)+0.5)*gx
			y := h - 14*s - (float64(k)+0.5)*gy
			if k < lit {
				col := mix(th.lo, th.hi, float64(k)/float64(rows-1))
				r.line(x, y, x, y, gx*0.28, col, dim)
			} else {
				r.line(x, y, x, y, gx*0.12, th.accent, 0.35*dim)
			}
		}
	}
}

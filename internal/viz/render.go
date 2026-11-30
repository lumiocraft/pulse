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
	Neon:      {rgb(0x00, 0xe5, 0xff), rgb(0xff, 0x2d, 0xd2), rgb(0x0a, 0x0a, 0x14), rgb(0x7c, 0x4d, 0xff)},
	Aura:      {rgb(0x7c, 0x4d, 0xff), rgb(0xff, 0xd1, 0x66), rgb(0x08, 0x06, 0x12), rgb(0xb3, 0x88, 0xff)},
	Void:      {rgb(0x66, 0x66, 0x70), rgb(0xff, 0xff, 0xff), rgb(0x00, 0x00, 0x00), rgb(0xff, 0xff, 0xff)},
	Glitch:    {rgb(0xff, 0x1f, 0x4b), rgb(0x00, 0xff, 0xd5), rgb(0x0b, 0x0b, 0x0f), rgb(0xff, 0x1f, 0x4b)},
	Synthwave: {rgb(0xff, 0x3d, 0x9a), rgb(0xff, 0xb3, 0x47), rgb(0x14, 0x07, 0x2b), rgb(0x2d, 0xe2, 0xe6)},
	Matrix:    {rgb(0x00, 0x7a, 0x2e), rgb(0x7a, 0xff, 0x9c), rgb(0x00, 0x08, 0x02), rgb(0x00, 0xff, 0x66)},
	Ember:     {rgb(0xb3, 0x12, 0x00), rgb(0xff, 0xd1, 0x4d), rgb(0x10, 0x04, 0x02), rgb(0xff, 0x5a, 0x1f)},
	Ice:       {rgb(0x2a, 0x7b, 0xff), rgb(0xd6, 0xf6, 0xff), rgb(0x04, 0x0c, 0x1a), rgb(0x7a, 0xe7, 0xff)},
	Phonk:     {rgb(0x6b, 0x00, 0x10), rgb(0xff, 0x2a, 0x2a), rgb(0x05, 0x00, 0x00), rgb(0xff, 0x2a, 0x2a)},
	Vapor:     {rgb(0x5a, 0xd8, 0xff), rgb(0xff, 0x8a, 0xe6), rgb(0x1a, 0x0b, 0x33), rgb(0xc7, 0x9b, 0xff)},
	Toxic:     {rgb(0x2a, 0x9d, 0x00), rgb(0xcc, 0xff, 0x00), rgb(0x03, 0x0a, 0x00), rgb(0xa0, 0xff, 0x00)},
	Gold:      {rgb(0x8a, 0x5a, 0x00), rgb(0xff, 0xe0, 0x7a), rgb(0x0a, 0x08, 0x02), rgb(0xff, 0xc2, 0x2e)},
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

// glow paints a soft round light.
func (r *Renderer) glow(cx, cy, rad float64, c color.RGBA, a float64) {
	for y := int(cy - rad); y <= int(cy+rad); y++ {
		for x := int(cx - rad); x <= int(cx+rad); x++ {
			d := math.Hypot(float64(x)-cx, float64(y)-cy) / rad
			if d < 1 {
				r.blend(x, y, c, a*(1-d)*(1-d))
			}
		}
	}
}

// line stamps soft dots along a segment (design units already scaled to pixels).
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
	r.roundedBG(ox, w, h, th, 0.82, p.Pulse*dim)
	cx, cy := ox+w/2, h/2
	// backdrops
	switch p.Kind {
	case Aura:
		r.glow(cx, cy, h*0.95, th.lo, (0.18+0.35*p.Level+0.3*p.Pulse)*dim)
		r.glow(cx, cy, h*0.55, th.hi, (0.08+0.25*p.Pulse)*dim)
	case Synthwave:
		r.synthBackdrop(ox, w, h, th, p, sc.T, dim)
	case Matrix:
		r.matrixRain(ox, w, h, th, p, sc.T, dim)
	case Neon, Ice, Ember, Phonk, Gold, Toxic, Vapor:
		r.glow(cx, h, h*1.1, th.accent, (0.10+0.22*p.Level)*dim)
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
	if p.Kind == Glitch && p.Pulse > 0.45 {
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
		for k := 3.0; k >= 1; k-- { // halo
			r.rect(x0-k*s, base-bh-k*s, x1+k*s, base+0.5, col, 0.05*dim*(1+p.Pulse))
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
	r.glow(cx, cy, r0*1.1, th.accent, (0.2+0.5*p.Pulse)*dim)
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
			r.line(px, py, x, y, 2.2*s, col, 0.25*dim)
			r.line(px, py, x, y, 1.1*s, col, 0.95*dim)
		}
		px, py = x, y
	}
}

func (r *Renderer) synthBackdrop(ox, w, h float64, th theme, p Panel, t, dim float64) {
	hor := h * 0.62
	r.glow(ox+w/2, hor-8*r.Scale, h*0.5, th.hi, (0.35+0.3*p.Pulse)*dim)
	for k := 0; k < 7; k++ {
		f := math.Mod(float64(k)/7+t*0.25, 1)
		y := hor + (h-hor)*f*f
		r.rect(ox+8*r.Scale, y, ox+w-8*r.Scale, y+1, th.accent, 0.5*f*dim)
	}
	r.rect(ox+8*r.Scale, hor, ox+w-8*r.Scale, hor+1.5, th.accent, 0.8*dim)
}

func (r *Renderer) matrixRain(ox, w, h float64, th theme, p Panel, t, dim float64) {
	s := r.Scale
	cols := int(w / (9 * s))
	for c := 0; c < cols; c++ {
		sp := 18 + 30*float64((c*37)%11)/11 + 60*p.Level
		y := math.Mod(t*sp*s+float64(c*53%97)*s, h+40*s) - 20*s
		x := ox + (float64(c)+0.5)*9*s
		for k := 0; k < 8; k++ {
			r.rect(x, y-float64(k)*5*s, x+2*s, y-float64(k)*5*s+3*s, th.hi, (0.45-float64(k)*0.05)*dim)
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

// drawRings sends glowing rings outward on every beat.
func (r *Renderer) drawRings(p Panel, cx, cy, w, h float64, th theme, dim float64) {
	s := r.Scale
	maxR := h * 0.46
	for k := 0; k < 4; k++ {
		f := math.Mod(p.Phase+float64(k)/4, 1)
		rad := (0.12 + 0.88*f) * maxR
		a := (1 - f) * (0.35 + 0.65*p.Level) * dim
		col := mix(th.hi, th.lo, f)
		steps := int(2 * math.Pi * rad / (1.2 * s))
		if steps < 24 {
			steps = 24
		}
		for i := 0; i < steps; i++ {
			an := float64(i) / float64(steps) * 2 * math.Pi
			x, y := cx+math.Cos(an)*rad*1.6, cy+math.Sin(an)*rad
			r.line(x, y, x, y, (0.9+1.6*p.Pulse*(1-f))*s, col, a)
		}
	}
	r.glow(cx, cy, maxR*0.5, th.hi, (0.25+0.55*p.Pulse)*dim)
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
				r.glow(x, y, gx*0.75, col, 0.35*dim)
				r.line(x, y, x, y, gx*0.28, col, dim)
			} else {
				r.line(x, y, x, y, gx*0.12, th.accent, 0.18*dim)
			}
		}
	}
}

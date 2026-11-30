// Package viz holds the platform independent part of Lumio Pulse: the
// beat-driven motion model and the software renderer for the visualizer themes.
package viz

import (
	"math"
	"math/rand"

	"github.com/botyoiu852/lumio-pulse/internal/beat"
)

// Kind picks the colour theme.
type Kind int

const (
	Neon Kind = iota
	Aura
	Void
	Glitch
	Synthwave
	Matrix
	Ember
	Ice
	Phonk
	Vapor
	Toxic
	Gold
	NumKinds
)

// Names are the menu labels.
var Names = [NumKinds]string{"Neon", "Aura", "Void", "Glitch", "Synthwave", "Matrix", "Ember", "Ice", "Phonk", "Vapor", "Toxic", "Gold"}

// Style is a drawing mode.
type Style int

const (
	Bars Style = iota
	Mirror
	Radial
	Wave
	Rings
	Dots
	NumStyles
	Auto Style = -1 // change mode every 16 beats
)

// StyleNames are the menu labels.
var StyleNames = [NumStyles]string{"Bars", "Mirror", "Radial", "Wave", "Rings", "Dots"}

// NBars is the number of bands every panel draws.
const NBars = 32

// Panel is everything the renderer needs for one visualizer panel.
type Panel struct {
	Kind  Kind
	Style Style
	Bars  [NBars]float64 // 0..1
	Pulse float64        // 1 on the beat, decays
	Level float64
	Phase float64 // 0..1 position inside the current beat
}

// Scene is a full frame.
type Scene struct {
	Panels []Panel
	Glow   float64
	Col    int
	Zs     float64 // 0..1, how idle the visualizer is (renders dim)
	T      float64
}

// Model is the motion engine. Feed it the detector output each frame.
// The detector gives loudness and beats, not a frequency spectrum, so the
// bands are an energy-shaped motion model, not a true FFT. See the README.
type Model struct {
	rng     *rand.Rand
	Kinds   []Kind
	Style   Style
	cur     Style
	phase   float64
	bpm     float64
	beats   int
	energy  float64
	glow    float64
	t       float64
	silence float64
	idle    float64
	bars    [NBars]float64
	seed    [NBars]float64
	kick    float64
}

// NewModel starts a model with the given themes (default Neon).
func NewModel(seed int64, kinds ...Kind) *Model {
	m := &Model{rng: rand.New(rand.NewSource(seed)), Style: Auto, bpm: 120}
	m.Kinds = validKinds(kinds)
	for i := range m.seed {
		m.seed[i] = m.rng.Float64() * 6.28
	}
	return m
}

// SetCrew changes the themes shown.
func (m *Model) SetCrew(kinds ...Kind) { m.Kinds = validKinds(kinds) }

// Pet gives the panel a manual kick (click on it).
func (m *Model) Pet() { m.kick = 1; m.glow = 1 }

// Busy reports whether a fast frame rate is useful.
func (m *Model) Busy() bool { return m.energy > 0.02 || m.glow > 0.02 || m.kick > 0.02 || m.idle < 1 }

// Asleep reports a long silence.
func (m *Model) Asleep() bool { return m.idle >= 1 }

// Beats counts beats since start.
func (m *Model) Beats() int { return m.beats }

func (m *Model) Update(dt float64, in beat.Output) {
	if dt <= 0 || math.IsNaN(dt) || math.IsInf(dt, 0) {
		return
	}
	if dt > 1 {
		dt = 1
	}
	if math.IsNaN(in.Level) || math.IsInf(in.Level, 0) {
		in.Level = 0
	}
	in.Level = math.Max(0, math.Min(1, in.Level))
	if math.IsNaN(in.BPM) || math.IsInf(in.BPM, 0) || in.BPM < 0 || in.BPM > 300 {
		in.BPM = 0
	}
	m.t += dt
	if in.BPM > 0 {
		m.bpm = in.BPM
	}
	if in.Playing {
		m.silence = 0
		m.idle = math.Max(0, m.idle-dt*2)
	} else {
		m.silence += dt
		if m.silence > 3 {
			m.idle = math.Min(1, m.idle+dt/6)
		}
	}
	target := 0.0
	if in.Playing {
		target = in.Level
	}
	m.energy += (target - m.energy) * (1 - math.Exp(-dt/0.12))
	if in.Beat {
		err := m.phase
		if err > 0.5 {
			err--
		}
		m.phase -= err * 0.75
		m.glow = 1
		m.kick = 1
		if in.Strong {
			m.kick = 1.4
		}
	}
	if in.Playing {
		m.phase += dt * m.bpm / 60
	}
	for m.phase >= 1 {
		m.phase--
		m.beats++
		if m.Style == Auto && m.beats%16 == 0 {
			m.cur = Style(m.rng.Intn(int(NumStyles)))
		}
	}
	for m.phase < 0 {
		m.phase++
	}
	m.glow = math.Max(0, m.glow-dt*3)
	m.kick = math.Max(0, m.kick-dt*4)
	for i := range m.bars {
		x := float64(i) / (NBars - 1)
		// bass on the left lifts with the kick, highs flutter faster
		wob := 0.5 + 0.5*math.Sin(m.t*(2.5+7*x)+m.seed[i])
		wob = 0.25 + 0.75*wob
		tilt := 1 - 0.55*x
		tgt := m.energy*tilt*wob + m.kick*0.35*math.Pow(1-x, 2)
		if tgt > 1 {
			tgt = 1
		}
		if tgt > m.bars[i] {
			m.bars[i] += (tgt - m.bars[i]) * (1 - math.Exp(-dt/0.03))
		} else {
			m.bars[i] += (tgt - m.bars[i]) * (1 - math.Exp(-dt/0.14))
		}
	}
}

// IntervalMS suggests the delay until the next frame.
func (m *Model) IntervalMS() int {
	switch {
	case m.Busy() && m.idle < 0.5:
		return 16
	case m.idle > 0:
		return 66
	}
	return 100
}

// Scene builds the current frame.
func (m *Model) Scene() Scene {
	sc := Scene{Glow: m.glow * (0.3 + 0.7*m.energy), Col: m.beats, Zs: m.idle, T: m.t}
	st := m.Style
	if st == Auto {
		st = m.cur
	}
	for i, k := range m.Kinds {
		s := st
		if m.Style == Auto {
			s = Style((int(st) + i) % int(NumStyles))
		}
		sc.Panels = append(sc.Panels, Panel{Kind: k, Style: s, Bars: m.bars, Pulse: math.Min(1, m.kick), Level: m.energy, Phase: m.phase})
	}
	return sc
}

// CalmScene removes flashing and fast movement (reduced-motion).
func CalmScene(sc Scene) Scene {
	sc.Panels = append([]Panel(nil), sc.Panels...)
	sc.Glow = 0
	for i := range sc.Panels {
		p := &sc.Panels[i]
		p.Pulse = 0
		for j := range p.Bars {
			p.Bars[j] *= 0.5
		}
	}
	return sc
}

func validKinds(in []Kind) []Kind {
	var out []Kind
	for _, k := range in {
		if k >= 0 && k < NumKinds {
			out = append(out, k)
		}
	}
	if len(out) == 0 {
		out = []Kind{Neon}
	}
	if len(out) > 16 {
		out = out[:16]
	}
	return out
}

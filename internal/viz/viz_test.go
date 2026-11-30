package viz

import (
	"testing"

	"github.com/botyoiu852/lumio-pulse/internal/beat"
)

func play(m *Model, n int) {
	for i := 0; i < n; i++ {
		m.Update(1.0/30, beat.Output{Level: 0.8, Playing: true, Beat: i%15 == 0, Strong: i%30 == 0, BPM: 120})
	}
}

func visible(pix []byte) int {
	n := 0
	for i := 3; i < len(pix); i += 4 {
		if pix[i] > 0 {
			n++
		}
	}
	return n
}

func TestEveryThemeAndModeRenders(t *testing.T) {
	for k := Kind(0); k < NumKinds; k++ {
		for s := Style(0); s < NumStyles; s++ {
			m := NewModel(1, k)
			m.Style = s
			play(m, 90)
			r := NewRenderer(1, 1)
			if n := visible(r.Render(m.Scene()).Pix); n < 6000 {
				t.Errorf("%s/%s: only %d visible pixels", Names[k], StyleNames[s], n)
			}
		}
	}
}

func TestSilenceIsDimAndBarsStayBounded(t *testing.T) {
	m := NewModel(2, Neon)
	play(m, 60)
	for i := 0; i < 400; i++ {
		m.Update(1.0/30, beat.Output{})
	}
	if !m.Asleep() {
		t.Fatal("model should idle after long silence")
	}
	for _, b := range m.Scene().Panels[0].Bars {
		if b < 0 || b > 1 {
			t.Fatalf("bar out of range: %v", b)
		}
	}
}

func TestBadInputIsSafe(t *testing.T) {
	m := NewModel(3, Kind(99), Glitch)
	nan := 0.0
	nan = nan / nan
	m.Update(nan, beat.Output{Level: nan, BPM: nan, Playing: true})
	m.Update(5, beat.Output{Level: 7, Playing: true, BPM: 9999})
	r := NewRenderer(0, nan)
	_ = r.Render(m.Scene())
	_ = CalmScene(m.Scene())
}

func TestStageSizes(t *testing.T) {
	for mode := 1; mode <= 4; mode++ {
		r := NewStageRenderer(3, mode, true)
		m := NewModel(4, Neon, Aura, Void)
		play(m, 60)
		img := r.Render(m.Scene())
		if img.Bounds().Dx() != 360 || img.Bounds().Dy() != 640 {
			t.Fatalf("stage size %v", img.Bounds())
		}
	}
}

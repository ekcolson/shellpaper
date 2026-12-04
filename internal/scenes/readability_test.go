package scenes

import (
	"math"
	"sort"
	"testing"
	"time"
)

// The text over a scene is usually the terminal's light default foreground,
// and it covers a cell's glyph but keeps its background. So what decides
// whether text stays readable is how bright the backgrounds are. These
// limits are set from the forest, which reads well behind a shell at full
// opacity: no background may be brighter than maxLum, and nearly all of them
// must stay below quietLum.
const (
	// The forest measures max 0.024, p95 0.015, glyphs 0.32 (the owl's eyes).
	//
	// A candle's halo may be brighter in a few cells, up to peakLum, which
	// still gives the gruvbox foreground (#EBDBB2) better than 5.5:1.
	peakLum     = 0.080 // relative luminance; about rgb(80,80,80)
	maxLum      = 0.036 // for 99% of the cells; about rgb(54,54,54)
	quietLum    = 0.020 // for 95% of the cells; about rgb(38,38,38)
	maxGlyphLum = 0.36  // a lone accent glyph, an eye or a flame
)

func channelLum(v uint8) float64 {
	c := float64(v) / 255
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

func relLum(r, g, b uint8) float64 {
	return 0.2126*channelLum(r) + 0.7152*channelLum(g) + 0.0722*channelLum(b)
}

type lumStats struct {
	max, p99, p95, glyphMax float64
}

func sceneLum(name string) lumStats {
	s := New(name)
	b := newBuf(120, 40)
	var all []float64
	var st lumStats
	for at := time.Duration(0); at <= 90*time.Second; at += 1500 * time.Millisecond {
		s.Render(b, at)
		for _, c := range b.Content {
			r, g, bl := c.Style.Bg.RGB()
			l := relLum(r, g, bl)
			all = append(all, l)
			st.max = math.Max(st.max, l)
			if c.Content != ' ' && c.Content != '▀' && c.Content != '▄' {
				fr, fg, fb := c.Style.Fg.RGB()
				st.glyphMax = math.Max(st.glyphMax, relLum(fr, fg, fb))
			}
		}
	}
	sort.Float64s(all)
	st.p95 = all[int(float64(len(all))*0.95)]
	st.p99 = all[int(float64(len(all))*0.99)]
	return st
}

func TestScenesKeepTextReadable(t *testing.T) {
	for _, name := range Names() {
		st := sceneLum(name)
		t.Logf("%-12s max %.3f  p99 %.3f  p95 %.3f  glyph max %.3f", name, st.max, st.p99, st.p95, st.glyphMax)
		if st.max > peakLum {
			t.Errorf("%s: a background reaches luminance %.3f (limit %.3f)", name, st.max, peakLum)
		}
		if st.p99 > maxLum {
			t.Errorf("%s: 99%% of backgrounds should stay under %.3f, the line is at %.3f", name, maxLum, st.p99)
		}
		if st.p95 > quietLum {
			t.Errorf("%s: 95%% of backgrounds should stay under %.3f, the line is at %.3f", name, quietLum, st.p95)
		}
		if st.glyphMax > maxGlyphLum {
			t.Errorf("%s: a glyph reaches luminance %.3f (limit %.3f)", name, st.glyphMax, maxGlyphLum)
		}
	}
}

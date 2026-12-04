package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	bogSkyTop  = rgb{4, 7, 8}
	bogSkyLow  = rgb{10, 15, 15}
	bogTrees   = rgb{5, 9, 7}
	bogWater   = rgb{5, 9, 10}
	bogWaterHi = rgb{9, 14, 15}
	bogReed    = rgb{14, 20, 10}
	bogReedHi  = rgb{20, 27, 13}
	bogTrunk   = rgb{9, 8, 7}
	bogPad     = rgb{10, 20, 11}
	bogHut     = rgb{12, 10, 8}
	bogWindow  = rgb{38, 26, 10}
	bogGlow    = rgb{18, 12, 4}
	bogMist    = rgb{24, 30, 30}
	bogFrog    = rgb{100, 120, 50}
	bogWisp    = rgb{100, 170, 150}
	bogHeron   = rgb{26, 28, 30}
	bogBubble  = rgb{50, 64, 64}
	bogStar    = rgb{70, 80, 84}
)

var bogHeronStand = []string{
	".##.",
	"..#.",
	"..#.",
	".###",
	"####",
	".##.",
	"..#.",
	"..#.",
	"..#.",
}

var bogHeronFly = [2][]string{
	{"#.....#", ".#...#.", "..###..", "...###"},
	{"..###..", ".#####.", "#..#..#", "...###"},
}

// Bog is a marsh at midnight: black water under a dark sky, dead trees
// standing in it with their reflections, reeds and lily pads, mist lying
// low, and a hut on stilts on the far bank with one window lit. Ripples
// spread where something moves under the surface, and frogs blink on the
// pads. Now and then a will-o'-wisp floats over the water and splits in
// two, a heron lifts off from the reeds, or bubbles rise in a line toward
// the hut.
func Bog() compose.Backdrop { return &bog{} }

type bog struct {
	pix
	shore  int
	window [2]int
	pads   [6][2]int
	heron  [2]int
}

func (g *bog) Interval() time.Duration { return time.Second / 10 }

func (g *bog) build() {
	b, W, H := g.base, g.pw, g.ph
	g.shore = H * 47 / 100
	g.vgrad(b, 0, 0, W, g.shore, bogSkyTop, bogSkyLow)

	// The far bank: a ragged line of trees.
	for x := 0; x < W; x++ {
		top := g.shore - 2 - int(float64(H)*0.12*noise(float64(x)/6, 3, 111))
		g.rect(b, x, top, x+1, g.shore, bogTrees)
	}

	// The hut on stilts, far right.
	hx := W * 76 / 100
	hw, hh := max(6, W/14), max(4, H/10)
	hy := g.shore - hh - 3
	g.rect(b, hx, hy, hx+hw, hy+hh, bogHut)
	for i := 0; i < hw/2+2; i++ { // the roof
		g.rect(b, hx-1+i, hy-i, hx+hw+1-i, hy-i+1, bogHut.scale(0.8))
	}
	for _, sx := range []int{hx + 1, hx + hw - 2} {
		g.rect(b, sx, hy+hh, sx+1, g.shore+3, bogTrunk)
	}
	g.window = [2]int{hx + hw/2, hy + hh/2}
	g.rect(b, hx+hw/2-1, hy+hh/2-1, hx+hw/2+1, hy+hh/2+1, bogWindow)

	// Water, reflecting the bank faintly.
	g.vgrad(b, 0, g.shore, W, H, bogWaterHi, bogWater)
	for y := g.shore; y < H; y++ {
		my := 2*g.shore - y // the mirrored row
		if my < 0 {
			continue
		}
		for x := 0; x < W; x++ {
			if p := g.get(b, x, my); p.r > 10 && p.r < 20 && p.g < p.r+2 {
				g.set(b, x, y, bogWater.mix(p, 0.3))
			}
		}
	}
	g.tex(b, 0, g.shore, W, H, 0.15, 12, 1, 112)

	// Dead trees standing in the water, with their reflections.
	for i, tx := range []float64{0.14, 0.38, 0.6, 0.9} {
		x := int(tx * float64(W))
		base := g.shore + 4 + int(unit(i, 113)*float64(H)/6)
		top := int(float64(H) * (0.1 + 0.15*unit(i, 114)))
		g.rect(b, x, top, x+2, base, bogTrunk)
		for k := 0; k < 3; k++ {
			y := top + (base-top)*(k+1)/5
			dir := 1.0
			if (i+k)%2 == 0 {
				dir = -1
			}
			l := float64(H) * (0.06 + 0.05*unit(i*3+k, 115))
			g.line(b, float64(x), float64(y), float64(x)+dir*l, float64(y)-l*0.7, bogTrunk)
		}
		for y := base; y < base+(base-g.shore) && y < H; y++ { // reflection
			g.rect(b, x, y, x+2, y+1, bogWater.scale(0.6))
		}
	}

	// Lily pads.
	for i := range g.pads {
		x := int((0.08 + 0.84*unit(i, 116)) * float64(W))
		y := g.shore + int((0.25+0.65*unit(i, 117))*float64(H-g.shore))
		r := 2 + float64(y-g.shore)/float64(H-g.shore)*3
		g.ellipse(b, float64(x), float64(y), r, r*0.45, bogPad)
		g.set(b, x+int(r*0.5), y, bogWater)
		g.pads[i] = [2]int{x, y}
	}

	// Reeds in front, thick at the sides.
	for x := 0; x < W; x++ {
		side := math.Abs(float64(x)-float64(W)/2) / (float64(W) / 2)
		if hash(x, 118)%100 > uint32(15+70*side*side) {
			continue
		}
		h := int(float64(H) * (0.08 + 0.25*side*unit(x, 119)))
		c := bogReed
		if x%3 == 0 {
			c = bogReedHi
		}
		g.rect(b, x, H-h, x+1, H, c)
		if hash(x, 120)%4 == 0 {
			g.rect(b, x, H-h-2, x+1, H-h+1, rgb{18, 12, 8}) // a bulrush head
		}
	}

	g.heron = [2]int{W * 22 / 100, H - len(bogHeronStand) - max(2, H/14)}
}

func (g *bog) Render(dst *buffer.Buffer, t time.Duration) {
	if g.prepare(dst) {
		g.build()
	}
	if g.w == 0 || g.h == 0 {
		return
	}
	g.begin()
	px, s, W, H := g.px, t.Seconds(), g.pw, g.ph
	kind, in := episode(t, 30, 4, 281)

	// A few stars.
	for i := 0; i < W/7; i++ {
		x, y := int(unit(i, 280)*float64(W)), int(unit(i, 281)*float64(g.shore)*0.6)
		if k := quantize(noise(s*0.4, float64(i), 6), 3); k > 0 && g.get(g.base, x, y).g < 12 {
			g.glyph(g.gl, x, y, '·', bogStar.scale(0.3+0.5*k))
		}
	}

	// The lit window.
	w := g.window
	g.light(px, float64(w[0]), float64(w[1]), float64(max(5, H/10)), bogGlow, glow(t, 282))

	// Ripples: a ring spreading where something moved, every four seconds
	// somewhere new.
	c := int(s / 4)
	rp := math.Mod(s, 4) / 4
	rx := (0.15 + 0.7*unit(c, 283)) * float64(W)
	ry := float64(g.shore) + (0.2+0.7*unit(c, 284))*float64(H-g.shore)
	rr := 1 + quantize(rp, 8)*float64(W)/14
	g.ring(px, rx, ry, rr, rr*0.35, 1, bogWaterHi.scale(1.6-rp))

	// Mist lying on the water, drifting left.
	shift := math.Floor(s * 0.8)
	y0 := g.shore - 3
	mh := max(4, H/8)
	for y := y0; y < y0+mh && y < H; y++ {
		edge := 1 - math.Abs(float64(y-y0)-float64(mh)/2)/(float64(mh)/2)
		for x := 0; x < W; x++ {
			n := noise((float64(x)+shift)/16, float64(y)/5, 285)
			a := quantize(clamp01((n-0.3)*1.5)*edge, 3) * 0.5
			if a > 0 {
				g.blend(px, x, y, bogMist, a)
			}
		}
	}

	// Frogs on the pads, blinking.
	for i, p := range g.pads {
		if i%2 == 1 {
			continue
		}
		if int(s+unit(i, 286)*7)%7 != 0 {
			g.glyph(g.gl, p[0], p[1]-1, '°', bogFrog)
		}
	}

	// The heron, standing in the reeds unless it has flown.
	hx, hy := g.heron[0], g.heron[1]
	flying := kind == 1 && in > 6 && in < 18
	gone := kind == 1 && in >= 18
	if !flying && !gone {
		g.sprite(px, hx, hy, bogHeronStand, map[byte]rgb{'#': bogHeron}, false)
	}

	switch kind {
	case 0: // a will-o'-wisp, splitting in two
		if in > 2 && in < 24 {
			p := (in - 2) / 22
			x := float64(W) * (0.2 + 0.5*p + 0.06*math.Sin(in*0.9))
			y := float64(g.shore) + float64(H-g.shore)*(0.3+0.1*math.Sin(in*0.7)) - 4
			k := flicker(t, 287, 0.6)
			if in < 13 {
				g.glyph(g.gl, int(x), int(y), '•', bogWisp.scale(k))
			} else {
				d := math.Min(1, (in-13)/5) * float64(W) / 10
				g.glyph(g.gl, int(x-d), int(y-d/3), '•', bogWisp.scale(k))
				g.glyph(g.gl, int(x+d), int(y+d/4), '•', bogWisp.scale(flicker(t, 288, 0.6)))
			}
		}
	case 1: // the heron lifts off and flaps away over the water
		if flying {
			p := (in - 6) / 12
			x := hx + int(p*float64(W)*0.9)
			y := hy - int(math.Sin(p*math.Pi*0.5)*float64(H)*0.4)
			g.sprite(px, x, y, bogHeronFly[int(in*3)%2], map[byte]rgb{'#': bogHeron}, false)
		}
	case 2: // bubbles rise in a line toward the hut
		if in > 4 && in < 20 {
			for i := 0; i < 8; i++ {
				f := float64(i) / 8
				if in-4 < float64(i)*1.2 || math.Mod(in-4-float64(i)*1.2, 4) > 1.2 {
					continue
				}
				x := lerp(float64(W)*0.3, float64(w[0]), f)
				y := lerp(float64(H)*0.9, float64(g.shore)+3, f)
				g.glyph(g.gl, int(x), int(y), 'o', bogBubble)
			}
		}
	}
	g.compose(dst)
}

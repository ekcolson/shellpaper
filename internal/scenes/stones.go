package scenes

import (
	"math"
	"sort"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	stnSkyTop  = rgb{3, 4, 9}
	stnSkyLow  = rgb{10, 12, 20}
	stnMoon    = rgb{44, 46, 50}
	stnHill    = rgb{6, 8, 9}
	stnMoor    = rgb{9, 12, 9}
	stnMoorLo  = rgb{6, 8, 6}
	stnGrass   = rgb{15, 19, 12}
	stnGrassHi = rgb{22, 26, 16}
	stnStone   = rgb{16, 17, 19}
	stnStoneHi = rgb{28, 29, 32}
	stnStoneLo = rgb{9, 10, 12}
	stnStar    = rgb{110, 116, 130}
	stnArchGlw = rgb{6, 10, 16}
	stnOther1  = rgb{16, 6, 22}
	stnOther2  = rgb{4, 18, 20}
	stnOStarA  = rgb{170, 90, 150}
	stnOStarB  = rgb{90, 170, 140}
	stnStag    = rgb{14, 14, 16}
	stnAntler  = rgb{58, 62, 70}
	stnRune    = rgb{40, 110, 120}
)

var stnStagRows = []string{
	"a.a.a.....",
	".aaa......",
	"..a.......",
	"..##......",
	"..###.....",
	"...#######",
	"...#######",
	"...##...##",
	"...#.....#",
	"...#.....#",
}

// Stones is a ring of standing stones on a moor under the stars. Two of
// them carry a lintel to make an arch, at the back of the ring, and a faint
// glow hangs in it. The grass ripples in the wind and the stars twinkle.
// Now and then the arch opens on another sky full of strange-coloured
// stars, a stag with silver antlers walks between the stones, or runes
// light around the ring one stone at a time.
func Stones() compose.Backdrop { return &stones{} }

type stone struct {
	x, y, w, h int // foot centre x, foot y, width, height
}

type stones struct {
	pix
	horizon int
	ring    [9]stone
	order   [9]int // drawn back to front
	arch    [4]int // the gap: x0, y0, x1, y1
	n       int
}

func (s *stones) Interval() time.Duration { return time.Second / 10 }

func (s *stones) build() {
	b, W, H := s.base, s.pw, s.ph
	s.n = s.scaleN()
	s.horizon = H * 56 / 100
	s.vgrad(b, 0, 0, W, s.horizon, stnSkyTop, stnSkyLow)
	s.disc(b, float64(W)*0.82, float64(H)*0.14, math.Max(2, float64(H)/22), stnMoon)
	// Far hills, then the moor.
	for x := 0; x < W; x++ {
		top := s.horizon - int(float64(H)*0.06*noise(float64(x)/18, 1, 320)) - 1
		s.rect(b, x, top, x+1, s.horizon, stnHill)
	}
	s.vgrad(b, 0, s.horizon, W, H, stnMoorLo, stnMoor)
	s.tex(b, 0, s.horizon, W, H, 0.2, 6, 2, 321)

	// The ring, in perspective: an ellipse on the ground.
	cx, cy := float64(W)/2, float64(H)*0.7
	rx, ry := float64(W)*0.36, float64(H)*0.1
	for i := range s.ring {
		a := float64(i)/float64(len(s.ring))*2*math.Pi + math.Pi/2 // stone 0 at the back
		x := cx + math.Cos(a)*rx
		y := cy - math.Sin(a)*ry
		depth := (y - (cy - ry)) / (2 * ry) // 0 at the back, 1 at the front
		sc := 0.6 + 0.6*depth
		w := int(float64(W) / 15 * sc * (0.8 + 0.4*unit(i, 322)))
		h := int(float64(H) / 7 * sc * (0.75 + 0.45*unit(i, 323)))
		s.ring[i] = stone{int(x), int(y), max(2, w), max(3, h)}
	}
	for i := range s.order {
		s.order[i] = i
	}
	sort.Slice(s.order[:], func(a, b int) bool { return s.ring[s.order[a]].y < s.ring[s.order[b]].y })

	// The arch stands at the back, behind stone 0's place: two uprights and
	// a lintel.
	aw, ah := W/6, H/4
	ax0 := int(cx) - aw/2
	ay1 := int(cy-ry) - 1
	pw := max(3, W/20)
	lt := max(2, H/22) // the lintel's thickness
	s.arch = [4]int{ax0 + pw, ay1 - ah + lt, ax0 + aw - pw, ay1}
	for _, st := range s.order {
		if st == 0 {
			for k, ux := range []int{ax0 + pw/2, ax0 + aw - pw/2} {
				for i := 0; i < pw; i++ {
					c := stnStone
					if i >= pw-max(1, pw/4) {
						c = stnStoneHi
					} else if i < max(1, pw/5) {
						c = stnStoneLo
					}
					x := ux - pw/2 + i
					s.rect(b, x, ay1-ah+lt-1, x+1, ay1, c)
				}
				s.tex(b, ux-pw/2, ay1-ah, ux+pw-pw/2, ay1, 0.25, 2, 3, 324+k)
			}
			s.rect(b, ax0-2, ay1-ah, ax0+aw+2, ay1-ah+lt, stnStone)
			s.rect(b, ax0-2, ay1-ah, ax0+aw+2, ay1-ah+1, stnStoneHi)
			s.tex(b, ax0-2, ay1-ah, ax0+aw+2, ay1-ah+lt, 0.25, 3, 2, 327)
			continue
		}
		r := s.ring[st]
		s.drawStone(b, r.x, r.y, r.w, r.h, 330+st)
	}
}

// drawStone draws a weathered standing stone with its foot at (x, y), lit
// by the moon from the right.
func (s *stones) drawStone(b []rgb, x, y, w, h, seed int) {
	// A rough slab: sides that bulge and taper a little, and a top that
	// slants, with a chipped corner.
	slope := (unit(seed, 326) - 0.5) * 0.8
	for i := 0; i < w; i++ {
		fx := float64(i)/float64(max(1, w-1)) - 0.5
		top := float64(h) * (1 - 0.12*math.Abs(fx)*2 + slope*fx)
		if i == 0 || i == w-1 {
			top -= float64(h) * 0.08 // the corners are worn
		}
		top -= unit(i, seed) * 1.2
		x0 := x - w/2 + i
		c := stnStone
		switch {
		case i >= w-max(1, w/4):
			c = stnStoneHi // the moonlit side
		case i < max(1, w/5):
			c = stnStoneLo
		}
		s.rect(b, x0, y-int(top), x0+1, y, c)
	}
	s.tex(b, x-w/2, y-h, x+(w+1)/2, y, 0.25, 2, 3, seed)
	s.rect(b, x-w/2-1, y, x+(w+1)/2+1, y+1, stnMoorLo) // its shadow
}

func (s *stones) Render(dst *buffer.Buffer, t time.Duration) {
	if s.prepare(dst) {
		s.build()
	}
	if s.w == 0 || s.h == 0 {
		return
	}
	s.begin()
	px, sec, W, H := s.px, t.Seconds(), s.pw, s.ph
	kind, in := episode(t, 30, 4, 340)

	// Stars, twinkling.
	for i := 0; i < W/5; i++ {
		x, y := int(unit(i, 341)*float64(W)), int(unit(i, 342)*float64(s.horizon)*0.85)
		if s.get(s.base, x, y).r > 20 {
			continue // not over the moon
		}
		if k := quantize(noise(sec*0.5, float64(i), 343), 3); k > 0.2 {
			s.glyph(s.gl, x, y, '·', stnStar.scale(0.3+0.6*k))
		}
	}

	// The faint glow that hangs in the arch, and, as an episode, another sky.
	a := s.arch
	gx, gy := float64(a[0]+a[2])/2, float64(a[1]+a[3])/2
	s.light(px, gx, gy, float64(a[2]-a[0]), stnArchGlw, glow(t, 344))
	if kind == 0 && in > 3 && in < 24 {
		open := quantize(math.Min(1, math.Min(in-3, 24-in)/3), 3)
		for y := a[1]; y < a[3]; y++ {
			c := stnOther1.mix(stnOther2, float64(y-a[1])/float64(a[3]-a[1]))
			for x := a[0]; x < a[2]; x++ {
				s.blend(px, x, y, c, open)
			}
		}
		if open > 0.6 {
			for i := 0; i < 6; i++ {
				x := a[0] + int(unit(i, 345)*float64(a[2]-a[0]))
				y := a[1] + int(unit(i, 346)*float64(a[3]-a[1]))
				c := stnOStarA
				if i%2 == 1 {
					c = stnOStarB
				}
				if hash(i+int(sec*2), 347)%5 != 0 {
					s.glyph(s.gl, x, y, '·', c)
				}
			}
		}
	}

	// Grass in front, leaning with the wind in gusts that roll across.
	step := math.Floor(sec * 2)
	for x := 0; x < W; x += 2 {
		if hash(x, 348)%3 == 0 {
			continue
		}
		y := H - 1 - int(unit(x, 349)*float64(H)*0.12)
		h := 2 + int(unit(x, 350)*3)
		gust := noise(float64(x)/20-step*0.6, 0, 351)
		lean := 0
		if gust > 0.55 {
			lean = 1
		}
		c := stnGrass
		if gust > 0.7 {
			c = stnGrassHi
		}
		s.line(px, float64(x), float64(y), float64(x+lean), float64(y-h), c)
	}

	switch kind {
	case 1: // a stag walks between the stones, left to right
		if in > 3 && in < 25 {
			p := (in - 3) / 22
			x := int(lerp(-12, float64(W)+2, p))
			y := int(float64(H)*0.7) - len(stnStagRows)*s.n + s.n
			rows := stnStagRows
			s.spriteN(px, x, y, rows, map[byte]rgb{'#': stnStag, 'a': stnAntler}, true, s.n)
			if int(in*3)%2 == 0 { // its legs step
				s.rect(px, x+3*s.n, y+8*s.n, x+4*s.n, y+10*s.n, stnMoor)
			}
		}
	case 2: // runes light around the ring, one stone at a time
		if in > 2 && in < 26 {
			for i, r := range s.ring {
				if i == 0 {
					continue
				}
				lit := in - 2 - float64(i)*1.6
				if lit < 0 || lit > 14 {
					continue
				}
				k := quantize(math.Min(1, math.Min(lit, 14-lit)/2), 3)
				c := stnStone.mix(stnRune, k)
				rx, ry := r.x, r.y-r.h/2
				s.rect(px, rx, ry-2, rx+1, ry+2, c)
				s.set(px, rx-1, ry-1, c)
				s.set(px, rx+1, ry, c)
				if k > 0.6 {
					s.glyph(s.gl, rx, ry-3, '·', stnRune.scale(1.6))
				}
			}
		}
	}
	s.compose(dst)
}

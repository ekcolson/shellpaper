package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	sprSkyTop  = rgb{5, 6, 10}
	sprSkyLow  = rgb{9, 10, 16}
	sprCloud   = rgb{14, 15, 22}
	sprCloudHi = rgb{20, 21, 30}
	sprCrag    = rgb{3, 3, 5}
	sprCragHi  = rgb{10, 10, 14}
	sprTower   = rgb{13, 12, 15}
	sprTowerHi = rgb{22, 21, 27}
	sprRoof    = rgb{3, 3, 6}
	sprWindow  = rgb{72, 50, 18}
	sprWinGlow = rgb{12, 8, 3}
	sprBolt    = rgb{150, 150, 190}
	sprSpellA  = rgb{30, 10, 40}
	sprSpellB  = rgb{8, 30, 34}
	sprSpark   = rgb{170, 120, 200}
	sprOwl     = rgb{20, 17, 14}
	sprOwlEye  = rgb{160, 130, 40}
)

var sprOwlRows = [3][]string{
	{"#.....#", "##...##", ".#####.", "..###..", "...#..."},         // wings up
	{".......", "..###..", "#######", "#.###.#", "...#..."},         // wings down
	{".#.#.", ".###.", "#e#e#", "#####", ".###.", ".###.", "..#.."}, // perched
}

// Spire is a wizard's tower on a crag in a storm: clouds rolling past, the
// tower's windows lit, lightning flickering far off. Now and then a spell
// flashes from the top window and lights the clouds in colour, an owl flies
// in to the sill, or every window goes dark and then lights again from the
// bottom up.
func Spire() compose.Backdrop { return &spire{} }

type spire struct {
	pix
	tx, tw   int // the tower's centre and width
	top, low int // the tower's top (under the roof) and its foot on the crag
	windows  [6][2]int
	n        int
}

func (s *spire) Interval() time.Duration { return time.Second / 10 }

func (s *spire) build() {
	b, W, H := s.base, s.pw, s.ph
	s.n = s.scaleN()
	s.vgrad(b, 0, 0, W, H, sprSkyTop, sprSkyLow)

	// The crag: a jagged hill rising to a peak right of centre.
	s.tx = W * 60 / 100
	peak := float64(H) * 0.62
	for x := 0; x < W; x++ {
		d := math.Abs(float64(x-s.tx)) / float64(W)
		top := peak + d*float64(H)*0.45 + (noise(float64(x)/5, 0, 430)-0.5)*float64(H)*0.08
		s.rect(b, x, int(top), x+1, H, sprCrag)
		if x > s.tx && hash(x, 431)%3 != 0 {
			s.set(b, x, int(top), sprCragHi)
		}
	}
	s.tex(b, 0, int(peak), W, H, 0.25, 3, 3, 432)

	// The tower: tall and narrow, a little wider at the foot, with a steep
	// conical roof and a balcony under the top window.
	s.tw = max(6, W/14)
	s.low = int(peak) + 2
	s.top = H * 20 / 100
	for y := s.top; y < s.low; y++ {
		f := float64(y-s.top) / float64(s.low-s.top)
		w := float64(s.tw)/2 + f*float64(s.tw)*0.2
		s.rect(b, s.tx-int(w), y, s.tx+int(w)+1, y+1, sprTower)
		s.set(b, s.tx+int(w), y, sprTowerHi)
	}
	s.tex(b, s.tx-s.tw, s.top, s.tx+s.tw, s.low, 0.25, 2, 3, 433)
	rh := H / 7
	for i := 0; i < rh; i++ {
		w := int(float64(s.tw)*0.75*float64(i)/float64(rh)) + 1
		s.rect(b, s.tx-w, s.top-rh+i, s.tx+w+1, s.top-rh+i+1, sprRoof)
		s.set(b, s.tx+w, s.top-rh+i, sprTowerHi) // the roof's lit edge
	}
	s.rect(b, s.tx-s.tw/2-2, s.top+4, s.tx+s.tw/2+3, s.top+5, sprTowerHi) // the sill
	// Windows, the top one larger.
	s.windows[0] = [2]int{s.tx, s.top + 2}
	for i := 1; i < len(s.windows); i++ {
		y := s.top + 6 + (s.low-s.top-8)*i/len(s.windows)
		x := s.tx - s.tw/4
		if i%2 == 0 {
			x = s.tx + s.tw/4
		}
		s.windows[i] = [2]int{x, y}
	}
	for _, w := range s.windows {
		s.rect(b, w[0], w[1], w[0]+1, w[1]+2, sprTower.scale(0.4))
	}
}

func (s *spire) Render(dst *buffer.Buffer, t time.Duration) {
	if s.prepare(dst) {
		s.build()
	}
	if s.w == 0 || s.h == 0 {
		return
	}
	s.begin()
	px, sec, W, H := s.px, t.Seconds(), s.pw, s.ph
	kind, in := episode(t, 30, 4, 440)

	// Clouds rolling past, a pixel a step.
	shift := math.Floor(sec * 1.5)
	ch := H * 48 / 100
	for y := 0; y < ch; y++ {
		fade := 1 - float64(y)/float64(ch)
		for x := 0; x < W; x++ {
			n := noise((float64(x)+shift)/22, float64(y)/7, 441)*0.7 + noise((float64(x)+shift*2)/9, float64(y)/4, 442)*0.3
			if n < 0.5 {
				continue
			}
			c := sprCloud
			if n > 0.66 {
				c = sprCloudHi
			}
			if s.get(s.base, x, y) == s.get(px, x, y) { // only over the sky
				s.blend(px, x, y, c, quantize(clamp01((n-0.5)*4), 2)*fade)
			}
		}
	}

	// Lightning, far off: a short forked bolt now and then.
	if c := int(sec / 5); hash(c, 443)%2 == 0 {
		at := 5*float64(c) + unit(c, 444)*3
		if sec > at && sec < at+0.3 {
			x := int((0.05 + 0.4*unit(c, 445)) * float64(W))
			y := int(float64(H) * 0.15)
			for j := 0; j < 5; j++ {
				x += int(hash(c*7+j, 446)%3) - 1
				r := '│'
				if j%2 == 1 {
					r = '╱'
				}
				s.glyph(s.gl, x, y+j*2, r, sprBolt)
			}
		}
	}

	// The windows: lit, unless they have gone dark, and the top one's glow.
	dark := kind == 2 && in > 4 && in < 22
	for i, w := range s.windows {
		lit := !dark
		if dark && in > 9 { // relighting from the bottom up
			lit = in-9 > float64(len(s.windows)-1-i)*1.6
		}
		if lit {
			s.rect(px, w[0], w[1], w[0]+1, w[1]+2, sprWindow.scale(flicker(t, 447+i, 0.75)))
		}
	}
	if !dark {
		w := s.windows[0]
		s.light(px, float64(w[0]), float64(w[1]), float64(H)/8, sprWinGlow, glow(t, 453))
	}

	switch kind {
	case 0: // a spell flashes from the top window and lights the clouds
		if in > 4 && in < 12 {
			k := quantize(math.Max(0, 1-math.Abs(in-6)/4), 3)
			w := s.windows[0]
			c := sprSpellA
			if int(in)%2 == 1 {
				c = sprSpellB
			}
			s.light(px, float64(w[0]), float64(w[1])-float64(H)/6, float64(W)/3, c, k)
			for j := 0; j < 8 && k > 0.3; j++ {
				a := float64(j)/8*2*math.Pi + in
				d := (in - 4) * float64(H) / 10
				s.glyph(s.gl, w[0]+int(math.Cos(a)*d), w[1]+int(math.Sin(a)*d*0.6), '·', sprSpark)
			}
		}
	case 1: // an owl flies in to the sill
		if in > 3 {
			sill := [2]float64{float64(s.tx + s.tw/2 + 1), float64(s.top + 4 - 7*s.n)}
			pal := map[byte]rgb{'#': sprOwl, 'e': sprOwlEye}
			if in < 11 {
				p := (in - 3) / 8
				x := lerp(-8, sill[0], p)
				y := lerp(float64(H)*0.1, sill[1]+float64(2*s.n), p) + math.Sin(p*9)*2
				s.spriteN(px, int(x), int(y), sprOwlRows[int(in*5)%2], pal, false, s.n)
			} else if in < 27 {
				s.spriteN(px, int(sill[0]), int(sill[1]), sprOwlRows[2], pal, false, s.n)
				if int(in*2)%9 != 0 { // blinking
					s.glyph(s.gl, int(sill[0])+s.n, int(sill[1])+2*s.n, '·', sprOwlEye)
				}
			}
		}
	}
	s.compose(dst)
}

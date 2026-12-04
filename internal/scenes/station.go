package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	staGlass   = rgb{9, 11, 14}
	staGlassHi = rgb{13, 15, 19}
	staIron    = rgb{16, 16, 18}
	staIronHi  = rgb{26, 25, 26}
	staBrick   = rgb{14, 9, 8}
	staBrickLo = rgb{9, 6, 6}
	staArch    = rgb{5, 5, 7}
	staBed     = rgb{7, 7, 8}
	staRail    = rgb{24, 24, 26}
	staSleeper = rgb{11, 9, 8}
	staPlat    = rgb{13, 12, 12}
	staPlatLo  = rgb{9, 9, 9}
	staEdge    = rgb{30, 28, 22}
	staFace    = rgb{48, 46, 40}
	staHand    = rgb{8, 7, 7}
	staBrass   = rgb{40, 30, 14}
	staFlame   = rgb{200, 160, 90}
	staGlow    = rgb{18, 14, 7}
	staFog     = rgb{20, 21, 24}
	staWood    = rgb{18, 12, 8}
	staTrunk   = rgb{26, 14, 9}
	staTrain   = rgb{16, 15, 18}
	staTrainHi = rgb{30, 28, 30}
	staWindow  = rgb{60, 44, 18}
	staRed     = rgb{180, 40, 30}
	staGreen   = rgb{40, 170, 80}
	staSteam   = rgb{30, 31, 34}
	staPorter  = rgb{6, 6, 8}
)

var staLocoRows = []string{
	"....###.........",
	"....###.....####",
	"..#######...####",
	"################",
	"################",
	"################",
	".oo..oo..oo..oo.",
}

var staPorterRows = []string{
	".##.",
	".##.",
	"####",
	"####",
	".##.",
	".#.#",
	"#..#",
}

// Station is a Victorian railway platform at night in fog, under an iron
// and glass roof: gas lamps along the platform, a great clock hanging from
// the girders, a trunk on a bench, brick arches across the tracks. Fog
// drifts through the lamplight and the clock's hands move. Now and then a
// steam train pulls in with its carriage windows lit and pulls out again, a
// porter wheels a trolley along the platform, or the signal at the end of
// the line changes from red to green.
func Station() compose.Backdrop { return &station{} }

type station struct {
	pix
	roof, wall, bed, plat int
	lamps                 [3]int
	clock                 [3]float64
	signal                [2]int
	n                     int
}

func (s *station) Interval() time.Duration { return time.Second / 10 }

func (s *station) build() {
	b, W, H := s.base, s.pw, s.ph
	s.n = s.scaleN()
	s.roof = H * 24 / 100
	s.wall = H * 56 / 100
	s.bed = H * 72 / 100
	s.plat = s.bed + 1

	// The roof: glass panes between arched iron ribs.
	s.vgrad(b, 0, 0, W, s.roof, staGlassHi, staGlass)
	for x := 0; x < W; x += max(4, W/24) {
		s.rect(b, x, 0, x+1, s.roof, staIron)
	}
	for i := 0; i < 3; i++ { // the great arched girders
		y0 := float64(s.roof) * (0.25 + 0.3*float64(i))
		for x := 0; x < W; x++ {
			f := float64(x)/float64(W)*2 - 1
			y := y0 - (1-f*f)*float64(s.roof)*0.2
			s.set(b, x, int(y), staIronHi)
		}
	}
	s.rect(b, 0, s.roof-2, W, s.roof, staIron)

	// The far wall: brick, with dark arches.
	s.rect(b, 0, s.roof, W, s.wall, staBrick)
	for y := s.roof + 2; y < s.wall; y += 2 {
		s.rect(b, 0, y, W, y+1, staBrickLo)
	}
	aw := max(6, W/9)
	for x := aw / 2; x+aw < W; x += aw * 3 / 2 {
		top := s.roof + (s.wall-s.roof)/4
		for y := top; y < s.wall; y++ {
			w := float64(aw) / 2
			if f := float64(y-top) / (float64(aw) / 2); f < 1 {
				w *= math.Sqrt(1 - (1-f)*(1-f))
			}
			s.rect(b, x+aw/2-int(w), y, x+aw/2+int(w), y+1, staArch)
		}
	}

	// The track bed and rails.
	s.rect(b, 0, s.wall, W, s.bed, staBed)
	for x := 0; x < W; x += 3 {
		s.rect(b, x, s.wall+(s.bed-s.wall)/3, x+2, s.bed-2, staSleeper)
	}
	for _, f := range []int{2, 5} {
		y := s.wall + (s.bed-s.wall)*f/7
		s.rect(b, 0, y, W, y+1, staRail)
	}
	// The signal, far right, on a post.
	s.signal = [2]int{W * 94 / 100, s.roof + 4}
	s.rect(b, s.signal[0], s.signal[1], s.signal[0]+1, s.wall, staIron)
	s.rect(b, s.signal[0]-1, s.signal[1]-1, s.signal[0]+2, s.signal[1]+3, staIron)

	// The platform, its edge picked out, flagstones.
	s.vgrad(b, 0, s.plat, W, H, staPlat, staPlatLo)
	s.rect(b, 0, s.plat, W, s.plat+1, staEdge)
	for x := 0; x < W; x += max(6, W/12) {
		s.line(b, float64(W)/2+(float64(x)-float64(W)/2)*0.7, float64(s.plat+1), float64(x), float64(H), staPlatLo)
	}

	// Gas lamps on posts.
	for i, f := range []float64{0.14, 0.5, 0.86} {
		s.lamps[i] = int(f * float64(W)) // drawn each frame, in front of the train
	}

	// The clock, hanging from the girders on two rods.
	cr := math.Max(3, float64(H)/12)
	s.clock = [3]float64{float64(W) * 0.32, float64(s.roof) + cr - 1, cr}
	s.line(b, s.clock[0]-cr*0.6, 0, s.clock[0]-cr*0.6, s.clock[1]-cr, staIron)
	s.line(b, s.clock[0]+cr*0.6, 0, s.clock[0]+cr*0.6, s.clock[1]-cr, staIron)
	s.disc(b, s.clock[0], s.clock[1], cr+1, staBrass)
	s.disc(b, s.clock[0], s.clock[1], cr, staFace)
	for k := 0; k < 12; k++ { // hour marks
		a := float64(k) / 12 * 2 * math.Pi
		s.set(b, int(s.clock[0]+math.Sin(a)*(cr-1)), int(s.clock[1]-math.Cos(a)*(cr-1)), staHand.scale(2))
	}

	// A bench with a trunk on it, right.
	bx, bw := W*66/100, max(8, W/9)
	by := H - (H-s.plat)/3
	s.rect(b, bx, by, bx+bw, by+1, staWood)
	s.rect(b, bx, by-4, bx+bw, by-3, staWood)
	s.rect(b, bx+1, by, bx+2, by+3, staIron)
	s.rect(b, bx+bw-2, by, bx+bw-1, by+3, staIron)
	s.rect(b, bx+2, by-3, bx+bw/2, by, staTrunk)
	s.rect(b, bx+2, by-2, bx+bw/2, by-1, staBrass.scale(0.7))
}

func (s *station) Render(dst *buffer.Buffer, t time.Duration) {
	if s.prepare(dst) {
		s.build()
	}
	if s.w == 0 || s.h == 0 {
		return
	}
	s.begin()
	px, sec, W, H := s.px, t.Seconds(), s.pw, s.ph
	kind, in := episode(t, 30, 4, 480)

	// The clock's hands: the minute hand steps every few seconds.
	c := s.clock
	m := math.Floor(sec/4) / 60 * 2 * math.Pi
	h := m/12 + 2.2
	s.line(px, c[0], c[1], c[0]+math.Sin(m)*(c[2]-1), c[1]-math.Cos(m)*(c[2]-1), staHand)
	s.line(px, c[0], c[1], c[0]+math.Sin(h)*(c[2]-2)*0.6, c[1]-math.Cos(h)*(c[2]-2)*0.6, staHand)

	// The train: in, stopping, out again.
	if kind == 0 && in > 2 && in < 26 {
		var x float64
		stop := float64(W) * 0.1
		switch {
		case in < 8: // slowing in from the right
			p := (in - 2) / 6
			x = lerp(float64(W)+2, stop, 1-(1-p)*(1-p))
		case in < 18:
			x = stop
		default: // pulling out to the left
			p := (in - 18) / 8
			x = stop - p*p*float64(W)*1.6
		}
		x = math.Round(x)
		n := s.n
		ty := s.bed - 1 - len(staLocoRows)*n
		s.spriteN(px, int(x), ty, staLocoRows, map[byte]rgb{'#': staTrain, 'o': staTrainHi}, false, n)
		// Carriages behind it, with lit windows.
		cw := max(14, W/5)
		for k := 0; k < 4; k++ {
			x0 := int(x) + 16*n + 1 + k*(cw+1)
			s.rect(px, x0, ty+1*n, x0+cw, s.bed-1-n, staTrain)
			s.rect(px, x0, ty+1*n, x0+cw, ty+1*n+1, staTrainHi)
			for wx := x0 + 2; wx < x0+cw-2; wx += 4 {
				s.rect(px, wx, ty+3*n, wx+2, ty+5*n, staWindow)
			}
		}
		// Steam from the funnel.
		if in < 22 {
			q := math.Floor(in*4) / 4
			for j := 0; j < 5; j++ {
				age := math.Mod(q+float64(j)*0.5, 2.5) / 2.5
				r := 1 + age*float64(H)/18
				cx := x + 5*float64(n) + age*float64(W)*0.06
				cy := float64(ty) - 1 - age*float64(H)/7
				for y := int(cy - r); y <= int(cy+r); y++ {
					for xx := int(cx - r); xx <= int(cx+r); xx++ {
						d := math.Hypot(float64(xx)+0.5-cx, (float64(y)+0.5-cy)*1.3) / r
						if d < 1 && noise(float64(xx)/2, float64(y)/2+q, 489) > 0.3 {
							s.blend(px, xx, y, staSteam, (1-d)*(1-age))
						}
					}
				}
			}
		}
	}

	// Fog drifting through, low and in bands.
	shift := math.Floor(sec * 1)
	for y := s.wall; y < H; y++ {
		for x := 0; x < W; x++ {
			n := noise((float64(x)+shift)/18, float64(y)/6, 481)
			if a := quantize(clamp01((n-0.45)*3), 2) * 0.4; a > 0 {
				s.blend(px, x, y, staFog, a)
			}
		}
	}

	// The gas lamps, over the fog.
	for i, x := range s.lamps {
		top := s.plat + (H-s.plat)/3 - H/4 - 1
		s.rect(px, x, top+1, x+1, s.plat+(H-s.plat)/3, staIron)
		s.rect(px, x-1, top-1, x+2, top+1, staBrass)
		s.light(px, float64(x), float64(top), float64(H)/6, staGlow, glow(t, 482+i))
		s.glyph(s.gl, x, top-1, '•', staFlame.scale(flicker(t, 485+i, 0.8)))
	}

	// The signal: red, unless the episode turns it green.
	sg := staRed
	if kind == 2 && in > 8 && in < 26 {
		sg = staGreen
	}
	s.glyph(s.gl, s.signal[0], s.signal[1], '•', sg)

	if kind == 1 && in > 3 && in < 23 { // a porter wheels a trolley across
		p := (in - 3) / 20
		x := int(lerp(-14, float64(W)+2, p))
		y := H - len(staPorterRows)*s.n - 1
		s.spriteN(px, x, y, staPorterRows, map[byte]rgb{'#': staPorter}, false, s.n)
		tx := x + 5*s.n
		s.rect(px, tx, y+3*s.n, tx+8*s.n, y+5*s.n, staTrunk)
		s.rect(px, tx, y+5*s.n, tx+8*s.n, y+5*s.n+1, staIron)
		s.set(px, tx+1, y+6*s.n, staIronHi)
		s.set(px, tx+7*s.n, y+6*s.n, staIronHi)
	}
	s.compose(dst)
}

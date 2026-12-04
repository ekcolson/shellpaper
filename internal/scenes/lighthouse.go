package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	lhsSkyTop  = rgb{6, 8, 11}
	lhsSkyLow  = rgb{13, 16, 20}
	lhsCloud   = rgb{17, 20, 25}
	lhsSea     = rgb{5, 9, 13}
	lhsSeaHi   = rgb{10, 16, 21}
	lhsIron    = rgb{16, 12, 11}
	lhsIronHi  = rgb{24, 18, 15}
	lhsWall    = rgb{20, 10, 9}
	lhsFloor   = rgb{12, 10, 9}
	lhsGlass   = rgb{18, 24, 22}
	lhsPrism   = rgb{26, 33, 29}
	lhsBrass   = rgb{44, 34, 14}
	lhsGlow    = rgb{30, 24, 10}
	lhsFlame   = rgb{205, 150, 60}
	lhsBeam    = rgb{120, 116, 84}
	lhsRain    = rgb{44, 54, 66}
	lhsCrest   = rgb{52, 62, 70}
	lhsPage    = rgb{40, 37, 29}
	lhsShip    = rgb{180, 120, 50}
	lhsGull    = rgb{44, 44, 46}
	lhsLantern = rgb{200, 140, 60}
)

// Lighthouse is the lamp room at the top of a lighthouse on a stormy
// night: the great glass lens on its clockwork drive, turning, its beam
// sweeping out over a black sea, rain running down the windows, and the
// keeper's logbook open on the sill by an oil can. Now and then a ship's
// lights struggle past on the horizon, a gull is thrown against the glass,
// or the lamp gutters and the keeper's lantern climbs up through the hatch.
func Lighthouse() compose.Backdrop { return &lighthouse{} }

type lighthouse struct {
	pix
	horizon, sill int
	lens          [4]float64 // cx, cy, rx, ry
	hatch         [2]int
}

func (l *lighthouse) Interval() time.Duration { return time.Second / 10 }

func (l *lighthouse) build() {
	b, W, H := l.base, l.pw, l.ph
	l.sill = H * 70 / 100
	l.horizon = H * 42 / 100

	// Storm sky and sea, behind the glass.
	l.vgrad(b, 0, 0, W, l.horizon, lhsSkyTop, lhsSkyLow)
	for y := 0; y < l.horizon; y++ {
		for x := 0; x < W; x++ {
			n := noise(float64(x)/18, float64(y)/5, 121)
			if n > 0.55 {
				l.set(b, x, y, l.get(b, x, y).mix(lhsCloud, (n-0.55)*2))
			}
		}
	}
	l.vgrad(b, 0, l.horizon, W, l.sill, lhsSea.scale(1.3), lhsSea)
	l.tex(b, 0, l.horizon, W, l.sill, 0.2, 10, 1, 122)

	// The window frame: astragals, a transom, a deep sill.
	step := max(8, W/6)
	for x := step / 2; x < W; x += step {
		l.rect(b, x, 0, x+2, l.sill, lhsIron)
		l.rect(b, x, 0, x+1, l.sill, lhsIronHi)
	}
	l.rect(b, 0, l.sill*30/100, W, l.sill*30/100+1, lhsIron)
	l.rect(b, 0, 0, W, 2, lhsIron)
	l.rect(b, 0, l.sill, W, l.sill+2, lhsIronHi)
	l.vgrad(b, 0, l.sill+2, W, H*86/100, lhsWall, lhsWall.scale(0.6))
	l.vgrad(b, 0, H*86/100, W, H, lhsFloor, lhsFloor.scale(0.6))
	l.tex(b, 0, l.sill+2, W, H, 0.15, 5, 2, 123)

	// The hatch in the floor, right.
	l.hatch = [2]int{W * 84 / 100, H * 93 / 100}
	l.rect(b, l.hatch[0]-5, H*88/100, l.hatch[0]+6, H, rgb{3, 3, 3})

	// The lens: a beehive of glass rings on a brass pedestal.
	cx, cy := float64(W)/2, float64(H)*0.4
	rx, ry := math.Max(4, float64(W)*0.075), math.Max(5, float64(H)*0.26)
	l.lens = [4]float64{cx, cy, rx, ry}
	l.rect(b, int(cx-rx*0.6), int(cy+ry), int(cx+rx*0.6)+1, H*90/100, lhsBrass.scale(0.7))
	l.rect(b, int(cx-rx*0.9), int(cy+ry), int(cx+rx*0.9)+1, int(cy+ry)+2, lhsBrass)
	l.rect(b, int(cx-rx*1.1), H*90/100-2, int(cx+rx*1.1)+1, H*90/100, lhsBrass)
	for y := int(cy - ry); y < int(cy+ry); y++ {
		f := (float64(y) + 0.5 - cy) / ry
		half := rx * math.Sqrt(math.Max(0, 1-f*f*f*f))
		c := lhsGlass
		if (y-int(cy-ry))%3 == 0 {
			c = lhsPrism
		}
		l.rect(b, int(cx-half), y, int(cx+half)+1, y+1, c)
	}
	l.rect(b, int(cx-rx*0.5), int(cy-ry)-2, int(cx+rx*0.5)+1, int(cy-ry), lhsBrass) // its cap

	// The logbook and the oil can on the sill, left.
	bx := W * 12 / 100
	l.rect(b, bx, l.sill-2, bx+9, l.sill, lhsPage)
	l.rect(b, bx+4, l.sill-2, bx+5, l.sill, lhsPage.scale(0.6))
	ox := W * 22 / 100
	l.rect(b, ox, l.sill-5, ox+4, l.sill, rgb{24, 22, 18})
	l.line(b, float64(ox+4), float64(l.sill-4), float64(ox+7), float64(l.sill-7), rgb{24, 22, 18})
}

func (l *lighthouse) Render(dst *buffer.Buffer, t time.Duration) {
	if l.prepare(dst) {
		l.build()
	}
	if l.w == 0 || l.h == 0 {
		return
	}
	l.begin()
	px, s, W, H := l.px, t.Seconds(), l.pw, l.ph
	kind, in := episode(t, 30, 4, 291)
	cx, cy, rx, ry := l.lens[0], l.lens[1], l.lens[2], l.lens[3]

	// The lamp, guttering as an episode.
	k := 1.0
	if kind == 2 && in > 4 && in < 16 {
		k = 0.4 + 0.6*quantize(math.Abs(math.Sin(in*1.3)), 2)*math.Min(1, math.Abs(in-10)/6)
	}
	l.light(px, cx, cy, ry*1.3, lhsGlow, glow(t, 292)*k)
	l.glyph(l.gl, int(cx), int(cy), '◆', lhsFlame.scale(flicker(t, 293, 0.8)*k))

	// The lens turns: the bull's-eye panels pass across it, a step at a
	// time. One turn every twelve seconds.
	ang := math.Floor(s*8) / 8 * 2 * math.Pi / 12
	for p := 0; p < 4; p++ {
		a := ang + float64(p)*math.Pi/2
		if math.Cos(a) < 0 { // on the far side
			continue
		}
		x := int(cx + math.Sin(a)*rx*0.8)
		for y := int(cy - ry*0.6); y < int(cy+ry*0.6); y++ {
			l.set(px, x, y, lhsPrism.scale(1.35))
		}
		if math.Cos(a) > 0.97 {
			l.glyph(l.gl, x, int(cy-ry*0.3), '✶', lhsFlame.scale(0.8*k))
		}
	}

	// The beam: a narrow sweep of glyphs across the glass, long when it
	// points along the window and short as it turns toward us or away.
	for p := 0; p < 2; p++ {
		a := ang + float64(p)*math.Pi
		dir := math.Sin(a)
		reach := math.Abs(dir) * float64(W) / 2
		if reach < rx+2 {
			continue
		}
		sign := 1.0
		if dir < 0 {
			sign = -1
		}
		y := int(cy) - 2
		for d := rx + 2; d < reach; d += 1 {
			x := int(cx + sign*d)
			if l.get(l.base, x, y).r > 15 { // not over an astragal
				continue
			}
			f := 1 - d/reach
			r := '─'
			if int(d)%4 == 0 {
				r = '·'
			}
			l.glyph(l.gl, x, y, r, lhsBeam.scale((0.35+0.65*f)*k*(0.4+0.6*math.Cos(a)*math.Cos(a))))
		}
	}

	// Waves rolling in toward the tower.
	for i := 0; i < W/6; i++ {
		p := math.Mod(s*0.08+unit(i, 294), 1)
		x := int(unit(i, 295)*float64(W)) + int(p*6)
		y := l.horizon + 2 + int(p*float64(l.sill-l.horizon-3))
		if math.Abs(float64(x)-cx) < rx+2 {
			continue
		}
		l.glyph(l.gl, x, y, '~', lhsCrest.scale(0.4+0.5*p))
	}

	// Rain running down the panes.
	for i := 0; i < W/3; i++ {
		x := int(unit(i, 296) * float64(W))
		sp := 0.3 + unit(i, 297)*0.4
		y := int(math.Mod(s*sp+unit(i, 298), 1) * float64(l.sill))
		if math.Abs(float64(x)-cx) < rx+2 && float64(y) > cy-ry-3 {
			continue
		}
		l.glyph(l.gl, x, y, '╎', lhsRain.scale(0.6+0.4*unit(i, 299)))
	}

	switch kind {
	case 0: // a ship's lights struggle past on the horizon
		if in > 2 && in < 28 {
			x := int((1 - (in-2)/26) * float64(W))
			y := l.horizon - 1 + int(quantize(0.5+0.5*math.Sin(in*1.4), 2)*2)
			l.glyph(l.gl, x, y, '•', lhsShip.scale(flicker(t, 300, 0.5)))
			l.glyph(l.gl, x+3, y, '·', lhsShip.scale(0.6))
		}
	case 1: // a gull thrown against the glass
		if in > 6 && in < 10 {
			gx := W/4 + W/12
			gy := l.sill/3 + int(math.Max(0, in-7.5)*6)
			span := 3
			if in < 6.4 {
				span = 1
			}
			l.rect(px, gx-span, gy, gx+span+1, gy+1, lhsGull)
			l.rect(px, gx-1, gy+1, gx+2, gy+2, lhsGull)
		}
	case 2: // the keeper's lantern climbs up through the hatch
		if in > 8 && in < 26 {
			p := math.Min(1, math.Floor((in-8)*2)/12)
			x := l.hatch[0]
			y := H - int(p*float64(H-l.sill)*0.7)
			l.light(px, float64(x), float64(y), float64(max(5, H/10)), lhsGlow.scale(0.7), 1)
			l.glyph(l.gl, x, y, '•', lhsLantern.scale(flicker(t, 301, 0.7)))
		}
	}
	l.compose(dst)
}

package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	blfDark    = rgb{7, 6, 6}
	blfWall    = rgb{13, 11, 10}
	blfBeam    = rgb{24, 15, 9}
	blfBeamHi  = rgb{32, 21, 12}
	blfBeamLo  = rgb{14, 9, 5}
	blfBronze  = rgb{40, 28, 13}
	blfBronzeH = rgb{56, 40, 18}
	blfBronzeL = rgb{22, 15, 7}
	blfIron    = rgb{22, 22, 24}
	blfIronHi  = rgb{32, 32, 34}
	blfRope    = rgb{30, 25, 16}
	blfMoon    = rgb{20, 24, 32}
	blfSlat    = rgb{11, 9, 7}
	blfPigeon  = rgb{24, 24, 27}
	blfRing    = rgb{110, 84, 44}
	blfBat     = rgb{30, 32, 38}
	blfTick    = rgb{90, 88, 80}
)

var blfPigeonArt = []string{
	".##..",
	"####.",
	".####",
	"..#.#",
}

// Belfry is the inside of a bell tower at night: great oak beams, a bronze
// bell hanging from its headstock, the iron gears of the tower clock
// turning on the left, bell ropes falling into the dark, and moonlight
// through the louvres on the right where pigeons roost. Now and then the
// bell swings for the hour, bats pour out through the slats, or the clock's
// escapement stalls and catches again.
func Belfry() compose.Backdrop { return &belfry{} }

type belfry struct {
	pix
	pivot   [2]float64
	bellH   float64
	louvre  [4]int
	gears   [3][3]float64
	escape  [3]float64
	pigeons [3][2]int
	ropeX   [2]int
	ropeTop int
}

func (b *belfry) Interval() time.Duration { return time.Second / 10 }

func (b *belfry) build() {
	p, W, H := b.base, b.pw, b.ph
	b.vgrad(p, 0, 0, W, H, blfDark, blfWall)
	b.tex(p, 0, 0, W, H, 0.18, 5, 3, 51) // rough stone

	// The louvred opening on the right: moonlight between slanting slats.
	lx0, lx1 := W*82/100, W*95/100
	ly0, ly1 := H*20/100, H*62/100
	b.louvre = [4]int{lx0, ly0, lx1, ly1}
	b.rect(p, lx0-1, ly0-1, lx1+1, ly1+1, blfBeamLo)
	for y := ly0; y < ly1; y++ {
		c := blfMoon
		if (y-ly0)%3 != 2 {
			c = blfSlat
		}
		b.rect(p, lx0, y, lx1, y+1, c)
	}
	b.rect(p, lx0-2, ly1, lx1+2, ly1+2, blfBeam) // the sill
	for i := range b.pigeons {
		b.pigeons[i] = [2]int{lx0 + i*(lx1-lx0)/3, ly1 - len(blfPigeonArt)}
	}

	// The frame: a beam across the top, posts at the sides, a cross beam.
	beamY := max(2, H/12)
	b.rect(p, 0, beamY, W, beamY+3, blfBeam)
	b.rect(p, 0, beamY, W, beamY+1, blfBeamHi)
	b.rect(p, 0, beamY+2, W, beamY+3, blfBeamLo)
	for _, x := range []int{W * 30 / 100, W * 72 / 100} {
		b.rect(p, x, beamY, x+3, H, blfBeam)
		b.rect(p, x, beamY, x+1, H, blfBeamHi)
		b.rect(p, x+2, beamY, x+3, H, blfBeamLo)
	}
	b.tex(p, 0, beamY, W, beamY+3, 0.15, 9, 1, 52)
	b.rect(p, 0, H-max(3, H/10), W, H-max(3, H/10)+2, blfBeam) // floor joist
	b.vgrad(p, 0, H-max(3, H/10)+2, W, H, blfBeamLo, blfDark)

	// The headstock the bell hangs from, between the posts.
	b.pivot = [2]float64{float64(W) * 0.51, float64(beamY + 5)}
	b.rect(p, W*30/100+3, beamY+3, W*72/100, beamY+5, blfBeamLo)
	b.bellH = float64(H) * 0.42

	// Ropes from the wheel to the floor.
	b.ropeTop = beamY + 3
	b.ropeX = [2]int{W*51/100 + int(b.bellH*0.5), W*51/100 - int(b.bellH*0.55)}

	// The clock's movement on the left: an iron frame with gears.
	fx0, fx1 := max(2, W*3/100), W*27/100
	fy0, fy1 := H*45/100, H-max(3, H/10)
	b.rect(p, fx0, fy0, fx1, fy0+1, blfIron)
	b.rect(p, fx0, fy1-1, fx1, fy1, blfIron)
	b.rect(p, fx0, fy0, fx0+1, fy1, blfIron)
	b.rect(p, fx1-1, fy0, fx1, fy1, blfIron)
	gr := float64(max(3, (fy1-fy0)/5))
	gx, gy := float64(fx0+fx1)/2-gr*0.3, float64(fy0+fy1)/2+gr*0.3
	b.gears[0] = [3]float64{gx, gy, gr}
	b.gears[1] = [3]float64{gx + gr*1.5, gy - gr*0.55, gr * 0.6}
	b.gears[2] = [3]float64{gx - gr*1.2, gy + gr*0.8, gr * 0.45}
	b.escape = [3]float64{gx - gr*1.1, float64(fy0) + gr*0.8, gr * 0.45}
	// A rod up from the movement to the clock face beyond the wall.
	b.rect(p, int(gx), beamY+3, int(gx)+1, fy0, blfIron.scale(0.8))
}

func (b *belfry) gear(px []rgb, g [3]float64, ang float64) {
	x, y, r := g[0], g[1], g[2]
	b.disc(px, x, y, r-0.6, blfIron)
	teeth := max(6, int(r*2.2))
	for k := 0; k < teeth; k++ {
		a := ang + float64(k)*2*math.Pi/float64(teeth)
		b.set(px, int(x+math.Cos(a)*r), int(y+math.Sin(a)*r), blfIronHi)
	}
	b.disc(px, x, y, math.Max(0.5, r-2), blfWall.scale(0.7))
	for k := 0; k < 4; k++ {
		a := ang + float64(k)*math.Pi/2
		b.line(px, x, y, x+math.Cos(a)*(r-1.5), y+math.Sin(a)*(r-1.5), blfIron)
	}
	b.disc(px, x, y, 0.9, blfIronHi)
}

// bell draws the bell swung by ang radians about the pivot.
func (b *belfry) bell(px []rgb, ang float64) {
	cx, cy, h := b.pivot[0], b.pivot[1], b.bellH
	ca, sa := math.Cos(ang), math.Sin(ang)
	r1 := h * 0.62
	reach := math.Hypot(r1, h) + 2
	for y := int(cy - reach); y <= int(cy+reach); y++ {
		for x := int(cx - reach); x <= int(cx+reach); x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			lx := dx*ca + dy*sa // into the bell's frame
			ly := -dx*sa + dy*ca
			if ly < 0 || ly > h {
				continue
			}
			t := ly / h
			half := h*0.24 + (r1-h*0.24)*t*t*t
			if t < 0.12 { // the crown is rounded
				half *= 0.75 + 0.25*t/0.12
			}
			if t > 0.9 { // the lip flares
				half += h * 0.05 * (t - 0.9) / 0.1
			}
			if math.Abs(lx) > half {
				continue
			}
			u := lx / half
			c := blfBronze
			switch {
			case u < -0.55:
				c = blfBronzeH
			case u > 0.5:
				c = blfBronzeL
			}
			if t > 0.86 && t < 0.9 || t > 0.97 {
				c = c.scale(0.7) // bands round the waist and the lip
			}
			b.set(px, x, y, c)
		}
	}
	// The clapper hangs straight down inside the mouth.
	mx := cx - sa*h*0.92
	my := cy + ca*h*0.92
	b.disc(px, mx, my+1, math.Max(1, h/16), blfBronzeL.scale(0.6))
}

func (b *belfry) Render(dst *buffer.Buffer, t time.Duration) {
	if b.prepare(dst) {
		b.build()
	}
	if b.w == 0 || b.h == 0 {
		return
	}
	b.begin()
	px, s, H := b.px, t.Seconds(), b.ph
	kind, in := episode(t, 30, 4, 221)

	// The bell, swinging for the hour as an episode.
	ang := 0.0
	ringing := kind == 0 && in > 2 && in < 20
	if ringing {
		env := math.Sin((in - 2) / 18 * math.Pi)
		ang = quantize(0.5+0.5*math.Sin((in-2)*2*math.Pi/3), 8)*2 - 1
		ang *= 0.35 * env
	}
	// Ropes, behind the bell: they jerk up and down while it swings.
	pull := int(ang * 6)
	for i, x := range b.ropeX {
		d := pull
		if i == 1 {
			d = -pull
		}
		b.rect(px, x, b.ropeTop, x+1, H-max(6, H/6)+d, blfRope)
		b.rect(px, x-1, H-max(6, H/6)+d, x+2, H-max(6, H/6)+d+2, blfRope.scale(1.2)) // the sally
	}
	b.bell(px, ang)

	// The clock: gears turn each second; the escapement ticks.
	sec := math.Floor(s)
	if kind == 2 && in > 8 && in < 12 { // it stalls
		sec = math.Floor(s - (in - 8))
	}
	if kind == 2 && in >= 12 && in < 13 { // and catches up all at once
		sec = math.Floor(s) - math.Max(0, 4-math.Floor((in-12)*8))
	}
	g := b.gears
	a0 := sec * 0.12
	b.gear(px, g[0], a0)
	b.gear(px, g[1], -a0*g[0][2]/g[1][2])
	b.gear(px, g[2], -a0*g[0][2]/g[2][2])
	e := b.escape
	b.gear(px, e, sec*math.Pi/7)
	anchor := 1.0
	if int(sec)%2 == 0 {
		anchor = -1
	}
	b.line(px, e[0], e[1]-e[2]-1, e[0]+anchor*e[2]*0.9, e[1]-e[2]*0.2, blfIronHi)
	b.glyph(b.gl, int(e[0]+anchor*e[2]*0.9), int(e[1]-e[2]*0.2), '·', blfTick)

	// Pigeons shuffle on the sill.
	for i, pg := range b.pigeons {
		dx := int(hash(int(s/4), i+222)%3) - 1
		b.sprite(px, pg[0]+dx, pg[1], blfPigeonArt, map[byte]rgb{'#': blfPigeon}, (int(s/4)+i)%2 == 0)
	}

	switch kind {
	case 0: // the bell rings: rings of sound off its mouth at each swing
		if ringing {
			ph := math.Mod(in-2, 1.5) / 1.5
			r := 2 + ph*b.bellH*0.5
			cx, cy := b.pivot[0], b.pivot[1]+b.bellH
			k := 1 - ph
			b.glyph(b.gl, int(cx-b.bellH*0.62-r), int(cy-2), '(', blfRing.scale(k))
			b.glyph(b.gl, int(cx+b.bellH*0.62+r), int(cy-2), ')', blfRing.scale(k))
		}
	case 1: // bats pour out through the louvres
		if in > 3 && in < 12 {
			l := b.louvre
			for j := 0; j < 9; j++ {
				p := (in - 3 - float64(j)*0.4) / 4
				if p < 0 || p > 1 {
					continue
				}
				x := lerp(b.pivot[0], float64(l[0]+l[2])/2, p)
				y := lerp(b.pivot[1]+b.bellH*0.6, float64(l[1]+l[3])/2, p) + math.Sin(p*9+float64(j))*4
				r := 'v'
				if int(in*8+float64(j))%2 == 0 {
					r = '^'
				}
				b.glyph(b.gl, int(x), int(y)+j%3*2, r, blfBat)
			}
		}
	}
	b.compose(dst)
}

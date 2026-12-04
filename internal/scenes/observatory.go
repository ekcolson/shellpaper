package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	obsDome    = rgb{12, 12, 16}
	obsDomeHi  = rgb{18, 18, 24}
	obsRib     = rgb{8, 8, 11}
	obsSky     = rgb{3, 5, 12}
	obsMilky   = rgb{10, 12, 22}
	obsStar    = rgb{90, 96, 120}
	obsFloor   = rgb{16, 12, 10}
	obsScope   = rgb{17, 18, 22}
	obsScopeHi = rgb{26, 27, 32}
	obsBrass   = rgb{48, 36, 14}
	obsSun     = rgb{160, 120, 40}
	obsPlanets = [...]rgb{{90, 70, 60}, {70, 90, 110}, {110, 60, 40}, {100, 90, 60}}
	obsRedLamp = rgb{30, 4, 2}
	obsMeteor  = rgb{140, 150, 170}
)

// Observatory is the inside of an observatory dome at night: the shutter
// open on a slit of stars wheeling slowly past, a great telescope aimed up
// through it, and a brass orrery on the desk with its planets turning.
// A red lamp keeps the room dark. Now and then a meteor crosses the slit,
// or a comet drifts through.
func Observatory() compose.Backdrop { return &observatory{} }

type observatory struct {
	pix
	floor        int
	slit0, slit1 int // the slit's columns
	orrery       [2]float64
	orR          float64
	lamp         [2]int
}

func (o *observatory) Interval() time.Duration { return time.Second / 10 }

func (o *observatory) build() {
	b, W, H := o.base, o.pw, o.ph
	o.floor = H - max(2, H/7)
	// The dome: lighter in the middle, ribs curving down.
	for y := 0; y < o.floor; y++ {
		for x := 0; x < W; x++ {
			dx := (float64(x) - float64(W)/2) / (float64(W) / 2)
			dy := float64(y) / float64(max(1, o.floor))
			o.set(b, x, y, obsDome.mix(obsDomeHi, clamp01(1-dx*dx-dy*0.5)))
		}
	}
	for i := -6; i <= 6; i++ {
		for y := 0; y < o.floor; y++ {
			f := float64(y) / float64(max(1, o.floor))
			x := float64(W)/2 + float64(i)*float64(W)/14*(0.3+0.7*f)
			o.set(b, int(x), y, obsRib)
		}
	}
	o.vgrad(b, 0, o.floor, W, H, obsFloor, obsFloor.scale(0.5))
	o.tex(b, 0, o.floor, W, H, 0.2, 6, 1, 4)
	// The slit, open from the top to two thirds down.
	sw := max(4, W/7)
	o.slit0, o.slit1 = W/2-sw/2, W/2+sw/2
	for y := 0; y < o.floor*2/3; y++ {
		for x := o.slit0; x < o.slit1; x++ {
			c := obsSky
			if m := noise(float64(x)/5, float64(y)/9, 3); m > 0.55 {
				c = obsSky.mix(obsMilky, (m-0.55)*2)
			}
			o.set(b, x, y, c)
		}
	}
	o.rect(b, o.slit0-1, 0, o.slit0, o.floor*2/3, obsRib)
	o.rect(b, o.slit1, 0, o.slit1+1, o.floor*2/3, obsRib)

	// The telescope on its pier, aimed up into the slit.
	px0, py0 := float64(W)*0.38, float64(o.floor)-float64(H)/5
	px1, py1 := float64(W)/2+1, float64(o.floor)*0.25
	o.rect(b, int(px0)-2, int(py0), int(px0)+3, o.floor, obsScope)
	o.rect(b, int(px0)-4, o.floor-1, int(px0)+5, o.floor, obsScopeHi)
	n := int(math.Hypot(px1-px0, py1-py0))
	thick := math.Max(1.5, float64(H)/22)
	for i := 0; i <= n; i++ {
		f := float64(i) / float64(max(1, n))
		cx, cy := px0+(px1-px0)*f, py0+(py1-py0)*f
		r := thick * (1.3 - 0.3*f)
		o.disc(b, cx, cy, r, obsScope)
		o.set(b, int(cx-r), int(cy), obsScopeHi)
	}
	o.disc(b, px0, py0, thick*1.1, obsBrass.scale(0.6)) // the mount

	// The orrery on a desk, right.
	dx := float64(W) * 0.78
	dy := float64(o.floor) - float64(H)/7
	o.rect(b, int(dx)-max(6, W/9), int(dy)+3, int(dx)+max(6, W/9), int(dy)+4, obsBrass.scale(0.6))
	o.rect(b, int(dx)-max(6, W/9)+1, int(dy)+4, int(dx)-max(6, W/9)+2, o.floor, obsBrass.scale(0.4))
	o.rect(b, int(dx)+max(6, W/9)-2, int(dy)+4, int(dx)+max(6, W/9)-1, o.floor, obsBrass.scale(0.4))
	o.orR = math.Max(4, float64(H)/7)
	o.orrery = [2]float64{dx, dy - o.orR*0.4}
	for k := 1; k <= 4; k++ {
		r := o.orR * float64(k) / 4
		for a := 0.0; a < 2*math.Pi; a += 0.05 {
			o.set(b, int(o.orrery[0]+math.Cos(a)*r*1.6), int(o.orrery[1]+math.Sin(a)*r*0.5), obsBrass.scale(0.4))
		}
	}
	o.rect(b, int(dx), int(o.orrery[1]), int(dx)+1, int(dy)+3, obsBrass)
	// The red lamp on the wall, left.
	o.lamp = [2]int{W / 9, o.floor - H/3}
}

func (o *observatory) Render(dst *buffer.Buffer, t time.Duration) {
	if o.prepare(dst) {
		o.build()
	}
	if o.w == 0 || o.h == 0 {
		return
	}
	o.begin()
	px, s := o.px, t.Seconds()
	kind, in := episode(t, 30, 3, 141)

	o.light(px, float64(o.lamp[0]), float64(o.lamp[1]), float64(max(12, o.ph/2)), obsRedLamp, 1)
	o.glyph(o.gl, o.lamp[0], o.lamp[1], '•', obsRedLamp.scale(5))

	// Stars wheel slowly past the slit: a step every two seconds.
	sh := int(s / 2)
	sy := o.floor * 2 / 3
	for i := 0; i < 60; i++ {
		span := max(1, (o.slit1-o.slit0)*3) // the sky is wider than the slit
		x := o.slit0 + (int(unit(i, 1)*float64(span))+sh)%span
		y := int(unit(i, 2) * float64(sy))
		if x >= o.slit0 && x < o.slit1 && y < sy {
			if p := o.get(px, x, y); p.r < obsMilky.r+4 && hash(i, 3)%3 != 0 {
				o.glyph(o.gl, x, y, '·', obsStar.scale(0.5+0.5*unit(i, 4)))
			}
		}
	}

	// The orrery: four planets on their rings, the inner ones faster.
	o.glyph(o.gl, int(o.orrery[0]), int(o.orrery[1]), '●', obsSun)
	for k := 1; k <= 4; k++ {
		r := o.orR * float64(k) / 4
		a := math.Floor(s*2)/2*(0.5/float64(k*k)) + float64(k)
		x := o.orrery[0] + math.Cos(a)*r*1.6
		y := o.orrery[1] + math.Sin(a)*r*0.5
		o.glyph(o.gl, int(x), int(y), '•', obsPlanets[k-1])
	}

	switch kind {
	case 1: // a meteor crosses the slit
		if in > 4 && in < 4.6 {
			f := (in - 4) / 0.6
			x := float64(o.slit1) - f*float64(o.slit1-o.slit0)
			y := f * float64(sy) * 0.6
			o.glyph(o.gl, int(x), int(y), '╲', obsMeteor)
			o.glyph(o.gl, int(x)+1, int(y)-2, '╲', obsMeteor.scale(0.5))
		}
	case 2: // a comet drifts down the slit
		if in < 24 {
			x := o.slit0 + 1 + int(in/24*float64(o.slit1-o.slit0-2))
			y := int(in / 24 * float64(sy) * 0.8)
			o.glyph(o.gl, x, y, '*', obsMeteor.scale(0.8))
			o.glyph(o.gl, x-1, y-2, '·', obsMeteor.scale(0.4))
		}
	}
	o.compose(dst)
}

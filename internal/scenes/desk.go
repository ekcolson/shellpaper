package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	deskWood    = rgb{30, 13, 8}
	deskWoodHi  = rgb{38, 17, 10}
	deskLeather = rgb{11, 22, 15}
	deskGilt    = rgb{46, 36, 14}
	deskPaper   = rgb{31, 29, 24}
	deskInk     = rgb{16, 16, 22}
	deskBrass   = rgb{52, 40, 16}
	deskBrassHi = rgb{64, 50, 20}
	deskWax     = rgb{56, 14, 12}
	deskFeather = rgb{42, 40, 36}
	deskCandle  = rgb{44, 40, 32}
	deskFlame   = rgb{210, 150, 60}
	deskGlow    = rgb{34, 20, 6}
	deskWatch   = rgb{28, 27, 22}
	deskHand    = rgb{10, 9, 8}
)

// Desk is a Victorian writing desk seen from above by candlelight: a
// green leather top with a gilt border, a letter half written, an inkwell
// and quill, a pocket watch ticking, a wax seal and spectacles. The letter
// grows a line at a time; now and then the candle gutters, a drop of ink
// falls, or a moth crosses the light.
func Desk() compose.Backdrop { return &desk{} }

type desk struct {
	pix
	lx0, ly0, lx1, ly1 int // the leather
	px0, py0, px1, py1 int // the letter
	candle             [2]int
	watch              [2]int
	watchR             float64
	inkwell            [2]int
}

func (d *desk) Interval() time.Duration { return time.Second / 10 }

func (d *desk) build() {
	b, W, H := d.base, d.pw, d.ph
	d.rect(b, 0, 0, W, H, deskWood)
	// Grain: long horizontal streaks.
	d.tex(b, 0, 0, W, H, 0.22, 30, 1.2, 3)
	d.lx0, d.ly0, d.lx1, d.ly1 = W/10, H/8, W-W/10, H-H/8
	d.rect(b, d.lx0-1, d.ly0-1, d.lx1+1, d.ly1+1, deskWoodHi)
	d.rect(b, d.lx0, d.ly0, d.lx1, d.ly1, deskLeather)
	d.tex(b, d.lx0, d.ly0, d.lx1, d.ly1, 0.12, 2, 2, 4)
	for x := d.lx0 + 1; x < d.lx1-1; x++ {
		d.set(b, x, d.ly0+1, deskGilt)
		d.set(b, x, d.ly1-2, deskGilt)
	}
	for y := d.ly0 + 1; y < d.ly1-1; y++ {
		d.set(b, d.lx0+1, y, deskGilt)
		d.set(b, d.lx1-2, y, deskGilt)
	}

	// The letter, a little left of centre, slightly ruled.
	pw, ph := max(10, W/4), max(8, (d.ly1-d.ly0)*3/4)
	d.px0, d.py0 = W*2/5-pw/2, d.ly0+(d.ly1-d.ly0-ph)/2
	d.px1, d.py1 = d.px0+pw, d.py0+ph
	d.rect(b, d.px0+1, d.py0+1, d.px1+1, d.py1+1, deskLeather.scale(0.5)) // its shadow
	d.rect(b, d.px0, d.py0, d.px1, d.py1, deskPaper)
	d.tex(b, d.px0, d.py0, d.px1, d.py1, 0.05, 3, 3, 5)

	// The inkwell and quill, upper right of the letter.
	d.inkwell = [2]int{d.px1 + max(6, W/14), d.ly0 + max(4, H/6)}
	ix, iy := float64(d.inkwell[0]), float64(d.inkwell[1])
	d.disc(b, ix, iy, 3.5, deskBrass)
	d.disc(b, ix, iy, 2.2, deskInk)
	d.line(b, ix, iy, ix+float64(max(6, W/10)), iy-float64(max(3, H/10)), deskFeather)
	d.line(b, ix+1, iy, ix+float64(max(6, W/10))+1, iy-float64(max(3, H/10)), deskFeather.scale(0.7))

	// The candle in a brass dish, far left.
	d.candle = [2]int{d.lx0 + max(5, W/10), d.ly0 + max(4, H/5)}
	cx, cy := float64(d.candle[0]), float64(d.candle[1])
	d.disc(b, cx, cy, 4.5, deskBrass)
	d.disc(b, cx, cy, 3.2, deskBrassHi.scale(0.8))
	d.disc(b, cx, cy, 1.8, deskCandle)

	// The pocket watch, lower right, on its chain.
	d.watchR = math.Max(3, float64(H)/9)
	d.watch = [2]int{d.lx1 - int(d.watchR*2.5), d.ly1 - int(d.watchR*1.8)}
	wx, wy := float64(d.watch[0]), float64(d.watch[1])
	d.disc(b, wx, wy, d.watchR+1, deskBrass)
	d.disc(b, wx, wy, d.watchR, deskWatch)
	for i := 0; i < 12; i++ {
		a := float64(i) * math.Pi / 6
		d.set(b, int(wx+math.Cos(a)*(d.watchR-1)), int(wy+math.Sin(a)*(d.watchR-1)), deskHand.mix(deskWatch, 0.4))
	}
	for i := 0; i < int(d.watchR*1.5); i++ {
		f := float64(i)
		d.set(b, int(wx-d.watchR-2-f), int(wy-d.watchR+math.Sin(f/3)*2+f/3), deskBrass.scale(0.8))
	}
	// The wax seal, and spectacles folded below the letter.
	d.disc(b, float64(d.px0)-4, float64(d.py1)-3, 2.2, deskWax)
	sy := float64(d.ly1 - 4)
	sx := float64(d.px0 + pw/2)
	d.ring(b, sx-3, sy, 2.2, 1.6, 1, deskBrass.scale(0.8))
	d.ring(b, sx+3, sy, 2.2, 1.6, 1, deskBrass.scale(0.8))
}

func (d *desk) Render(dst *buffer.Buffer, t time.Duration) {
	if d.prepare(dst) {
		d.build()
	}
	if d.w == 0 || d.h == 0 {
		return
	}
	d.begin()
	px, s := d.px, t.Seconds()
	kind, in := episode(t, 30, 4, 111)

	// The letter fills a line every four seconds; a minute fills the page.
	lines := (d.py1 - d.py0 - 3) / 2
	if lines > 0 {
		cycle := float64(lines) * 4
		done := math.Mod(s, cycle) / 4
		for l := 0; l < lines && float64(l) < done; l++ {
			y := d.py0 + 2 + l*2
			n := d.px1 - d.px0 - 3
			if l == 0 {
				n /= 2
			}
			if float64(l)+1 > done {
				n = int(float64(n) * (done - float64(l)))
			}
			for x := 0; x < n; x++ {
				if hash(x/3+l*17, l)%7 != 0 { // gaps between words
					d.set(px, d.px0+2+x, y, deskInk.mix(deskPaper, 0.35))
				}
			}
		}
	}

	// The candle.
	gut := 1.0
	if kind == 1 && in < 5 {
		gut = 0.4 + 0.6*quantize(math.Abs(in-2.5)/2.5, 2)
	}
	k := flicker(t, 13, 0.7) * gut
	d.light(px, float64(d.candle[0])+0.5, float64(d.candle[1]), float64(max(12, d.ph/2)), deskGlow, glow(t, 13)*gut)
	d.glyph(d.gl, d.candle[0], d.candle[1]-1, '▴', deskFlame.scale(k))

	// The watch's second hand, one step a second.
	a := float64(int(s)%60)*math.Pi/30 - math.Pi/2
	wx, wy := float64(d.watch[0]), float64(d.watch[1])
	d.line(px, wx, wy, wx+math.Cos(a)*(d.watchR-1.5), wy+math.Sin(a)*(d.watchR-1.5), deskHand)
	ha := s/600*math.Pi*2 - math.Pi/2
	d.line(px, wx, wy, wx+math.Cos(ha)*(d.watchR*0.5), wy+math.Sin(ha)*(d.watchR*0.5), deskHand)

	switch kind {
	case 2: // a drop of ink falls from the quill onto the leather
		if in > 4 {
			d.disc(px, float64(d.inkwell[0])+4, float64(d.inkwell[1])+3, math.Min(1.6, (in-4)/2), deskInk)
		}
	case 3: // a moth crosses the light
		if in < 10 {
			x := d.candle[0] + int(math.Cos(in*1.7)*10)
			y := d.candle[1] + int(math.Sin(in*2.3)*5) - 3
			d.glyph(d.gl, x, y, '˄', deskFeather.scale(1.5))
		}
	}
	d.compose(dst)
}

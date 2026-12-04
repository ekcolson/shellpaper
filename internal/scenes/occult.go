package scenes

import (
	"math"
	"sort"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	occDark    = rgb{7, 5, 7}
	occFloor   = rgb{18, 14, 15}
	occPlinth  = rgb{24, 21, 20}
	occPlinthH = rgb{32, 28, 26}
	occCover   = rgb{30, 10, 10}
	occPage    = rgb{40, 37, 26}
	occPageLo  = rgb{30, 27, 18}
	occWax     = rgb{40, 36, 30}
	occFlame   = rgb{210, 130, 50}
	occGlow    = rgb{34, 14, 6}
	occBookGlo = rgb{24, 22, 8}
	occRobe    = rgb{5, 4, 6}
	occRobeHi  = rgb{14, 10, 14}
	occHollow  = rgb{1, 1, 1}
	occRim     = rgb{42, 28, 14}
	occEye     = rgb{170, 40, 30}
	occRune    = rgb{150, 125, 55}
	occInk     = rgb{60, 50, 30}
)

// Sigils that rise off the pages. Only marks one column wide everywhere.
var occRunes = []rune{'☉', '☽', '☿', '♁', '♅', '♃', '♄', '△', '▽', '✶', '∴', '⊕', '∞', 'ψ', 'Ω'}

// Occult is a rite by candlelight in a stone chamber: hooded figures
// kneeling in a ring round an old book that lies open on a plinth, its
// pages glowing, sigils rising off them into the dark. The figures bow one
// after another as they chant. Now and then the book flares and its pages
// turn on their own, eyes open in the dark above, or the candles gutter
// all at once.
func Occult() compose.Backdrop { return &occult{} }

type occFig struct {
	x, y, s float64 // where it kneels, and its size
	toward  float64 // -1 or 1: which way the book is
	front   bool    // its back is to us
}

type occult struct {
	pix
	cx, cy  float64 // the book
	book    [4]int  // x0, y0, x1, y1 of the open pages
	candles [4][2]int
	figs    [6]occFig
	order   [6]int // back to front
}

func (o *occult) Interval() time.Duration { return time.Second / 12 }

func (o *occult) build() {
	b, W, H := o.base, o.pw, o.ph
	horizon := H / 3
	o.vgrad(b, 0, 0, W, horizon, occDark, occDark.mix(occFloor, 0.3))
	// The floor, flagstones in perspective: rows get taller toward us.
	o.vgrad(b, 0, horizon, W, H, occFloor.scale(0.6), occFloor)
	for y, step := horizon+1, 1; y < H; y, step = y+step, step+1 {
		o.rect(b, 0, y, W, y+1, occFloor.scale(0.55))
	}
	for i := -12; i <= 12; i++ {
		x0 := float64(W)/2 + float64(i)*float64(W)/24
		o.line(b, float64(W)/2+float64(i)*float64(W)/60, float64(horizon), x0+float64(i)*float64(W)/16, float64(H), occFloor.scale(0.55))
	}
	o.tex(b, 0, horizon, W, H, 0.2, 4, 2, 5)

	// The plinth in the middle, and the book open on it.
	o.cx, o.cy = float64(W)/2, float64(horizon)+float64(H-horizon)*0.5
	pw := math.Max(4, float64(W)*0.06)
	ph := math.Max(3, float64(H)*0.08)
	o.rect(b, int(o.cx-pw), int(o.cy), int(o.cx+pw)+1, int(o.cy+ph), occPlinth)
	o.rect(b, int(o.cx-pw)-1, int(o.cy), int(o.cx+pw)+2, int(o.cy)+1, occPlinthH)
	o.tex(b, int(o.cx-pw), int(o.cy), int(o.cx+pw)+1, int(o.cy+ph), 0.2, 2, 2, 6)
	bw := math.Max(3, pw*0.85)
	o.book = [4]int{int(o.cx - bw), int(o.cy) - 2, int(o.cx+bw) + 1, int(o.cy)}
	bk := o.book
	o.rect(b, bk[0]-1, bk[1]+1, bk[2]+1, bk[3]+1, occCover)
	o.rect(b, bk[0], bk[1], bk[2], bk[3], occPage)
	o.rect(b, int(o.cx), bk[1], int(o.cx)+1, bk[3], occPageLo) // the spine

	// Candles on the floor inside the ring.
	for i := range o.candles {
		a := math.Pi/4 + float64(i)*math.Pi/2
		x := o.cx + math.Cos(a)*float64(W)*0.15
		y := o.cy + 1 + math.Sin(a)*float64(H-horizon)*0.2
		o.candles[i] = [2]int{int(x), int(y) - 2}
		o.rect(b, int(x), int(y)-2, int(x)+1, int(y)+1, occWax)
	}

	// The ring of kneeling figures: none straight in front of the book.
	rx, ry := float64(W)*0.28, float64(H-horizon)*0.32
	base := math.Max(1, float64(H)/40)
	for i := range o.figs {
		a := float64(i) * math.Pi / 3
		sa := math.Sin(a)
		f := occFig{
			x: o.cx + math.Cos(a)*rx,
			y: o.cy + 2 + sa*ry,
			s: base * (0.85 + 0.35*sa),
		}
		f.toward = 1
		if f.x > o.cx {
			f.toward = -1
		}
		f.front = sa > 0.3
		o.figs[i] = f
		o.order[i] = i
	}
	sort.Slice(o.order[:], func(i, j int) bool { return o.figs[o.order[i]].y < o.figs[o.order[j]].y })
}

// figure draws a hooded figure kneeling at f, its head bowed by bow (0..1)
// toward the book.
func (o *occult) figure(px []rgb, f occFig, bow float64) {
	s := f.s
	// The robe: spread wide where it kneels, narrowing to the shoulders,
	// lit along the side that faces the book.
	n := int(6.5 * s)
	for j := 0; j < n; j++ {
		t := float64(j) / float64(n)
		half := 3.8*s - 2.2*s*math.Sqrt(t)
		y := int(f.y) - j
		o.rect(px, int(f.x-half), y, int(f.x+half)+1, y+1, occRobe)
		o.set(px, int(f.x+f.toward*half), y, occRim)
		if f.front {
			o.set(px, int(f.x-f.toward*half), y, occRobeHi)
		}
	}
	// The hood, leaning toward the book as it bows.
	hx := f.x + f.toward*(0.4+bow)*s
	hy := f.y - 7.6*s + bow*s
	o.ellipse(px, hx, hy, 1.9*s, 2*s, occRobe)
	o.line(px, hx-f.toward*0.4*s, hy-1.9*s, hx-f.toward*1.3*s, hy-3.2*s, occRobe) // its peak
	o.set(px, int(hx+f.toward*1.8*s), int(hy), occRim)
	o.set(px, int(hx+f.toward*1.6*s), int(hy-s), occRim)
	if !f.front { // the dark of the hood, toward us and the book
		o.ellipse(px, hx+f.toward*0.5*s, hy+0.4*s, 1.1*s, 1.2*s, occHollow)
	}
}

func (o *occult) Render(dst *buffer.Buffer, t time.Duration) {
	if o.prepare(dst) {
		o.build()
	}
	if o.w == 0 || o.h == 0 {
		return
	}
	o.begin()
	px, s := o.px, t.Seconds()
	kind, in := episode(t, 30, 4, 81)

	// The book's glow: steady, or flaring as an episode.
	flare := 0.0
	if kind == 0 && in > 4 && in < 16 {
		flare = quantize(math.Sin((in-4)/12*math.Pi), 3)
	}
	o.light(px, o.cx, o.cy-1, float64(max(8, o.ph/4)), occBookGlo, glow(t, 82)*(1+flare*0.6))

	// Candles, guttering all at once as an episode.
	gutter := 1.0
	if kind == 2 && in < 6 {
		gutter = quantize(math.Abs(in-3)/3, 3)
	}
	for i, c := range o.candles {
		k := flicker(t, 20+i, 0.65) * gutter
		o.light(px, float64(c[0])+0.5, float64(c[1]), float64(max(6, o.ph/6)), occGlow, glow(t, 20+i)*gutter*0.8)
		if k > 0.15 {
			o.glyph(o.gl, c[0], c[1]-1, '▴', occFlame.scale(k))
		}
	}

	// The figures, back to front; one bows at a time, round the ring.
	bowing := int(s/2.5) % len(o.figs)
	for _, i := range o.order {
		bow := 0.0
		if i == bowing {
			bow = 1
		}
		o.figure(px, o.figs[i], bow)
	}

	// The pages: lines of writing, and a page turning while it flares.
	bk := o.book
	for y := bk[1]; y < bk[3]; y++ {
		for x := bk[0] + 1; x < bk[2]-1; x++ {
			if x != int(o.cx) && hash(x, y)%3 != 0 {
				o.set(px, x, y, occPage.mix(occInk, 0.35))
			}
		}
	}
	if flare > 0 {
		p := math.Mod(in*1.5, 1)
		x := int(lerp(float64(bk[2]-1), float64(bk[0]), p))
		o.glyph(o.gl, x, bk[1], '▌', occPage.scale(2.5))
	}

	// Sigils rising off the pages into the dark.
	n := 5
	if flare > 0 {
		n = 9
	}
	for i := 0; i < n; i++ {
		sp := 0.12
		if flare > 0 {
			sp = 0.25
		}
		p := math.Mod(s*sp+float64(i)/float64(n), 1)
		x := int(o.cx + math.Sin(p*5+float64(i)*1.7)*float64(o.pw)*0.04*(1+p*2))
		y := bk[1] - 3 - int(p*float64(bk[1])*0.85)
		r := occRunes[(i+int(s*sp))%len(occRunes)]
		o.glyph(o.gl, x, y, r, occRune.scale((1-p)*(0.6+0.4*flare)))
	}

	if kind == 1 && in > 3 && in < 15 { // eyes open in the dark above
		if int(in*2)%9 != 0 { // and blink
			ex, ey := int(o.cx), o.ph/8
			o.glyph(o.gl, ex-3, ey, '•', occEye)
			o.glyph(o.gl, ex+3, ey, '•', occEye)
		}
	}
	o.compose(dst)
}

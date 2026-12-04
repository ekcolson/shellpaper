package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	faeSkyTop  = rgb{10, 7, 16}
	faeSkyLow  = rgb{18, 12, 18}
	faeLeaves  = rgb{6, 10, 8}
	faeLeafHi  = rgb{10, 16, 11}
	faeMoss    = rgb{10, 16, 9}
	faeMossHi  = rgb{16, 24, 12}
	faeBark    = rgb{13, 10, 9}
	faeBarkHi  = rgb{20, 15, 12}
	faeStem    = rgb{34, 30, 26}
	faeCap     = rgb{44, 14, 12}
	faeCapHi   = rgb{58, 22, 16}
	faeSpot    = rgb{56, 52, 44}
	faeCapGlow = rgb{8, 4, 10}
	faeDoor    = rgb{18, 12, 8}
	faeDoorLit = rgb{70, 44, 14}
	faeDoorGlw = rgb{20, 12, 3}
	faeFolk    = rgb{60, 66, 60}
	faeMoth    = rgb{40, 38, 32}
	faeMothEye = rgb{30, 18, 26}
)

var faeLights = [3]rgb{{150, 180, 110}, {170, 130, 180}, {110, 170, 180}}

var faeMothRows = [2][]string{
	{ // wings folded
		"..#..",
		".###.",
		".###.",
		"..#..",
	},
	{ // wings open
		"##.#.##",
		"#eo#oe#",
		"#######",
		".##.##.",
		"..#.#..",
	},
}

// Faerie is a ring of toadstools in a mossy glade at dusk, seen close: an
// old tree's roots on the left, ferns and leaves in the dark behind. Soft
// lights drift among the stems and the caps glow faintly. Now and then the
// lights circle the ring and tiny figures dance in it, a little door in the
// tree's root opens on warm light, or a great pale moth settles on a
// toadstool and slowly opens its wings.
func Faerie() compose.Backdrop { return &faerie{} }

type toadstool struct{ x, y, r int } // cap centre at the stem's top, radius

type faerie struct {
	pix
	ground int
	ring   [7]toadstool
	cx, cy float64 // the ring's centre
	rx, ry float64
	door   [4]int
	n      int
}

func (f *faerie) Interval() time.Duration { return time.Second / 10 }

func (f *faerie) build() {
	b, W, H := f.base, f.pw, f.ph
	f.n = f.scaleN()
	f.ground = H * 52 / 100
	f.vgrad(b, 0, 0, W, f.ground, faeSkyTop, faeSkyLow)
	// Leaves and ferns behind, a dark ragged mass with a few lit edges.
	for x := 0; x < W; x++ {
		top := int(float64(H) * (0.08 + 0.3*noise(float64(x)/9, 0, 360)))
		f.rect(b, x, top, x+1, f.ground, faeLeaves)
		if hash(x, 361)%5 == 0 {
			f.set(b, x, top, faeLeafHi)
		}
	}
	f.tex(b, 0, 0, W, f.ground, 0.3, 3, 3, 362)
	f.vgrad(b, 0, f.ground, W, H, faeMoss, faeMossHi)
	f.tex(b, 0, f.ground, W, H, 0.3, 2, 2, 363)

	// The old tree on the left, its roots spreading on the moss, and a
	// little door in the biggest root.
	tx, tw := W*9/100, W*12/100
	f.rect(b, tx-tw/2, 0, tx+tw/2, f.ground+3, faeBark)
	f.rect(b, tx+tw/2-2, 0, tx+tw/2, f.ground+3, faeBarkHi)
	f.tex(b, tx-tw/2, 0, tx+tw/2, f.ground+3, 0.3, 1, 6, 364)
	for i, d := range []float64{-1, 1, 0.5} {
		l := float64(W) * (0.08 + 0.05*unit(i, 365))
		for k := 0.0; k < l; k++ {
			th := 3.5 * (1 - k/l)
			x := float64(tx) + d*k + float64(tw/3)*d
			y := float64(f.ground) + 2 + k*0.25
			f.ellipse(b, x, y, th, th*0.6, faeBark)
		}
	}
	dw, dh := 4*f.n, 6*f.n
	dx, dy := tx+tw/2-dw-1, f.ground+3-dh
	f.door = [4]int{dx, dy, dx + dw, f.ground + 3}
	f.rect(b, dx, dy+1, dx+dw, f.ground+3, faeDoor)
	f.rect(b, dx+1, dy, dx+dw-1, dy+1, faeDoor)      // round-topped
	f.set(b, dx+dw-2, dy+dh/2+1, faeSpot.scale(0.6)) // the knob

	// The ring of toadstools, on the moss in perspective.
	f.cx, f.cy = float64(W)*0.58, float64(f.ground)+float64(H-f.ground)*0.45
	f.rx, f.ry = float64(W)*0.24, float64(H-f.ground)*0.28
	for i := range f.ring {
		a := float64(i)/float64(len(f.ring))*2*math.Pi + 0.3
		x := f.cx + math.Cos(a)*f.rx
		y := f.cy - math.Sin(a)*f.ry
		depth := (y - (f.cy - f.ry)) / (2 * f.ry)
		r := int((2.5 + 3*depth) * float64(f.n) * (0.8 + 0.4*unit(i, 366)))
		f.ring[i] = toadstool{int(x), int(y) - r - 1, max(2, r)}
	}
	// Back to front.
	for pass := 0; pass < 2; pass++ {
		for i, t := range f.ring {
			back := t.y < int(f.cy)-3
			if (pass == 0) != back {
				continue
			}
			f.toadstool(b, t, 367+i)
		}
	}
}

func (f *faerie) toadstool(b []rgb, t toadstool, seed int) {
	r := float64(t.r)
	sh := int(r * 1.3) // the stem's height
	f.rect(b, t.x-max(1, t.r/3), t.y, t.x+max(1, t.r/3)+1, t.y+sh, faeStem)
	f.ellipse(b, float64(t.x), float64(t.y+sh), r*0.6, 0.6, faeMoss.scale(0.8)) // its shadow
	// The cap: a dome, lit on top, with pale spots.
	for y := -int(r * 0.7); y <= 0; y++ {
		w := r * math.Sqrt(1-math.Pow(float64(y)/(r*0.7), 2))
		c := faeCap
		if y < -int(r*0.35) {
			c = faeCapHi
		}
		f.rect(b, t.x-int(w), t.y+y, t.x+int(w)+1, t.y+y+1, c)
	}
	for k := 0; k < 3; k++ {
		sx := t.x + int((unit(k, seed)-0.5)*r*1.4)
		sy := t.y - int(unit(k, seed+1)*r*0.5)
		f.set(b, sx, sy, faeSpot)
	}
}

func (f *faerie) Render(dst *buffer.Buffer, t time.Duration) {
	if f.prepare(dst) {
		f.build()
	}
	if f.w == 0 || f.h == 0 {
		return
	}
	f.begin()
	px, s, W, H := f.px, t.Seconds(), f.pw, f.ph
	kind, in := episode(t, 30, 4, 380)

	// The caps' faint glow.
	for i, ts := range f.ring {
		f.light(px, float64(ts.x), float64(ts.y), float64(ts.r)*3, faeCapGlow, glow(t, 381+i))
	}

	// The fae lights: drifting among the stems, or, in the dance, circling
	// the ring with tiny figures dancing under them.
	dance := kind == 0 && in > 3 && in < 22
	for i := 0; i < 7; i++ {
		var x, y float64
		if dance {
			a := s*0.8 + float64(i)/7*2*math.Pi
			x = f.cx + math.Cos(a)*f.rx*0.6
			y = f.cy - math.Sin(a)*f.ry*0.6 - float64(H)/14
			fx, fy := int(x), int(y)+H/14
			hop := int(s*4+float64(i)) % 2
			f.rect(px, fx, fy-3*f.n-hop, fx+f.n, fy-hop, faeFolk)
			f.set(px, fx-1, fy-2*f.n-hop, faeFolk.scale(0.8))
			f.set(px, fx+f.n, fy-2*f.n-hop+1, faeFolk.scale(0.8))
		} else {
			q := math.Floor(s*3) / 3
			x = float64(W) * (0.25 + 0.7*noise(q*0.05, float64(i)*3, 382))
			y = float64(H) * (0.3 + 0.55*noise(q*0.05, float64(i)*3+1, 383))
		}
		k := flicker(t, 384+i, 0.5)
		f.glyph(f.gl, int(x), int(y), '•', faeLights[i%3].scale(k))
	}

	switch kind {
	case 1: // the little door opens on warm light
		if in > 3 && in < 22 {
			d := f.door
			open := quantize(math.Min(1, math.Min(in-3, 22-in)/3), 3)
			f.light(px, float64(d[0]+d[2])/2, float64(d[1]+d[3])/2, float64(W)/10, faeDoorGlw, open)
			ow := int(open * float64(d[2]-d[0]-1))
			f.rect(px, d[0]+1, d[1]+1, d[0]+1+ow, d[3], faeDoorLit)
			if open == 1 && in > 9 && in < 15 { // someone small looks out
				f.rect(px, d[0]+1, d[3]-3*f.n, d[0]+1+f.n, d[3], faeFolk.scale(0.4))
			}
		}
	case 2: // a moth flutters in, settles on a cap, slowly opens its wings
		if in > 2 && in < 26 {
			tgt := f.ring[2]
			mx, my := float64(tgt.x-3), float64(tgt.y-int(float64(tgt.r)*0.7)-4)
			rows := faeMothRows[0]
			if in < 7 { // fluttering in from the top right
				p := (in - 2) / 5
				mx = lerp(float64(W), mx, p) + math.Sin(in*6)*2
				my = lerp(float64(H)*0.1, my, p)
				rows = faeMothRows[int(in*8)%2]
			} else if in > 10 && in < 22 {
				rows = faeMothRows[1]
			}
			f.spriteN(px, int(mx), int(my), rows, map[byte]rgb{'#': faeMoth, 'e': faeMothEye, 'o': faeMoth.scale(0.6)}, false, f.n)
		}
	}
	f.compose(dst)
}

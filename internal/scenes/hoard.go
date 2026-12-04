package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	hrdRock    = rgb{12, 11, 12}
	hrdRockHi  = rgb{18, 16, 17}
	hrdDark    = rgb{4, 4, 5}
	hrdGold    = rgb{40, 29, 9}
	hrdGoldHi  = rgb{54, 40, 13}
	hrdGoldLo  = rgb{22, 15, 5}
	hrdScale   = rgb{15, 26, 19}
	hrdScaleLo = rgb{9, 16, 12}
	hrdScaleHi = rgb{30, 46, 33}
	hrdBelly   = rgb{36, 32, 17}
	hrdBellyLo = rgb{22, 19, 10}
	hrdSpike   = rgb{24, 36, 26}
	hrdWing    = rgb{11, 19, 14}
	hrdWingLo  = rgb{7, 12, 9}
	hrdBone    = rgb{30, 44, 33}
	hrdHorn    = rgb{42, 38, 29}
	hrdMouth   = rgb{5, 6, 5}
	hrdGlint   = rgb{180, 150, 60}
	hrdEye     = rgb{200, 140, 40}
	hrdShut    = rgb{50, 62, 44}
	hrdSmoke   = rgb{44, 44, 46}
	hrdGem     = rgb{110, 30, 40}
)

// hrdSpine is the dragon's back, tail tip to the back of its head: across
// the screen as a fraction, its thickness in units of a 64-pixel-high
// screen, and how far above the gold it lies, in thicknesses. The neck
// rises from the shoulders and comes down again to rest the head.
var hrdSpine = [][3]float64{
	{0.04, 0.4, 0.3}, {0.10, 0.8, 0.3}, {0.17, 1.4, 0.4}, {0.25, 2.2, 0.5},
	{0.34, 3.3, 0.55}, {0.44, 4.1, 0.6}, {0.53, 4.2, 0.6}, {0.60, 3.2, 0.7},
	{0.645, 2.6, 1.0}, {0.685, 2.2, 1.3}, {0.715, 2.0, 1.2},
}

// Hoard is a dragon asleep on its gold, deep in a cave: rock walls hung
// with stalactites, drifts of coins and goblets, and the dragon lying along
// the top of the heap, its wing folded and its head resting on a forepaw.
// It breathes slowly, smoke curling from its nostrils, and points of light
// wink across the gold. Now and then an eye opens, looks about and slowly
// closes, a coin slides down the heap, or the tail shifts and a little of
// the treasure slides with it.
func Hoard() compose.Backdrop { return &hoard{} }

type hoard struct {
	pix
	heap []int // the top of the gold in each column
	sc   float64
	head [2]float64 // the back of the skull, on the neck's line
	hl   float64    // the head's length
}

func (d *hoard) Interval() time.Duration { return time.Second / 10 }

func (d *hoard) build() {
	b, W, H := d.base, d.pw, d.ph
	d.sc = float64(H) / 64
	d.vgrad(b, 0, 0, W, H, hrdDark, hrdRock)
	// The cave: lighter rock round a dark mouth in the middle.
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			dx := (float64(x) - float64(W)/2) / (float64(W) * 0.45)
			dy := (float64(y) - float64(H)*0.45) / (float64(H) * 0.5)
			r := dx*dx + dy*dy + 0.25*(noise(float64(x)/9, float64(y)/7, 101)-0.5)
			if r > 0.7 {
				d.set(b, x, y, hrdRock.mix(hrdRockHi, clamp01((r-0.7)*2)))
			}
		}
	}
	d.tex(b, 0, 0, W, H, 0.2, 4, 3, 102)
	// Stalactites.
	for i := 0; i < W/7; i++ {
		x := int(unit(i, 103) * float64(W))
		l := 2 + int(unit(i, 104)*float64(H)/6)
		w := 1 + int(unit(i, 105)*3)
		for j := 0; j < l; j++ {
			hw := w * (l - j) / l
			d.rect(b, x-hw, j, x+hw+1, j+1, hrdRockHi.scale(0.9))
		}
	}

	// The gold: a mound, highest in the middle, coins catching the dark.
	d.heap = make([]int, W)
	for x := 0; x < W; x++ {
		f := (float64(x) - float64(W)*0.5) / (float64(W) * 0.5)
		top := float64(H)*(0.6+0.22*f*f) + 3*noise(float64(x)/5, 0, 106)
		d.heap[x] = int(top)
		for y := int(top); y < H; y++ {
			k := 0.75 + 0.5*noise(float64(x)/3, float64(y)/2, 107)
			c := hrdGold.scale(k)
			if hash(x, y*7)%9 == 0 {
				c = hrdGoldHi
			}
			c = c.mix(hrdGoldLo, clamp01(float64(y-int(top))/float64(H)*1.8)*0.6+math.Abs(f)*0.3)
			d.set(b, x, y, c)
		}
	}
	// Goblets and a chest half sunk in the gold.
	for i := 0; i < 4; i++ {
		x := int((0.12 + 0.76*unit(i, 108)) * float64(W))
		y := d.heap[min(W-1, x)] + 2 + int(unit(i, 109)*4)
		d.rect(b, x-1, y-3, x+2, y-1, hrdGoldHi)
		d.set(b, x, y-1, hrdGoldHi)
		d.rect(b, x-1, y, x+2, y+1, hrdGoldHi)
		d.glyph(d.gbase, x, y-3, '·', hrdGem)
	}
	cx := W * 92 / 100
	cy := d.heap[min(W-1, cx)] + 1
	d.rect(b, cx-5, cy-4, cx+5, cy+2, rgb{22, 12, 6})
	d.rect(b, cx-5, cy-4, cx+5, cy-3, hrdGold)
	d.rect(b, cx, cy-3, cx+1, cy+2, hrdGold.scale(0.8))

	x, y, _ := d.spinePt(len(hrdSpine)-1, 0)
	d.head = [2]float64{x, y}
	d.hl = 12 * d.sc
}

// surface is the top of the gold at x.
func (d *hoard) surface(x float64) float64 {
	return float64(d.heap[max(0, min(d.pw-1, int(x)))])
}

// spinePt is the i'th point of the spine, its tail shifted by tail pixels.
func (d *hoard) spinePt(i int, tail float64) (x, y, r float64) {
	i = max(0, min(len(hrdSpine)-1, i))
	p := hrdSpine[i]
	x = p[0] * float64(d.pw)
	r = p[1] * d.sc
	if i < 3 {
		x -= tail * float64(3-i) * 0.7
	}
	y = d.surface(x) - p[2]*r
	if i == len(hrdSpine)-1 { // the back of the head, which rests its jaw on the gold
		y = d.surface(x+5*d.sc) - 2.2*d.sc
	}
	if i < 3 {
		y -= tail * float64(3-i) * 0.4
	}
	return
}

// catmull interpolates the spine smoothly between points i and i+1.
func catmull(a, b, c, e, t float64) float64 {
	return 0.5 * (2*b + (c-a)*t + (2*a-5*b+4*c-e)*t*t + (3*b-a-3*c+e)*t*t*t)
}

// tri fills a triangle.
func (d *hoard) tri(px []rgb, ax, ay, bx, by, cx, cy float64, c rgb) {
	x0, x1 := int(math.Min(ax, math.Min(bx, cx))), int(math.Max(ax, math.Max(bx, cx)))+1
	y0, y1 := int(math.Min(ay, math.Min(by, cy))), int(math.Max(ay, math.Max(by, cy)))+1
	den := (by-cy)*(ax-cx) + (cx-bx)*(ay-cy)
	if den == 0 {
		return
	}
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			l1 := ((by-cy)*(fx-cx) + (cx-bx)*(fy-cy)) / den
			l2 := ((cy-ay)*(fx-cx) + (ax-cx)*(fy-cy)) / den
			if l1 >= 0 && l2 >= 0 && l1+l2 <= 1 {
				d.set(px, x, y, c)
			}
		}
	}
}

// thick draws a line w pixels across.
func (d *hoard) thick(px []rgb, x0, y0, x1, y1, w float64, c rgb) {
	n := int(math.Hypot(x1-x0, y1-y0)) + 1
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		d.disc(px, lerp(x0, x1, t), lerp(y0, y1, t), w/2, c)
	}
}

// dragon draws it all: its chest swollen by swell pixels, its tail moved
// by tail.
func (d *hoard) dragon(px []rgb, swell, tail float64) {
	W, sc := float64(d.pw), d.sc
	n := len(hrdSpine)

	// Sample the spine: centre, thickness, and the arc length so far.
	type smp struct{ x, y, r float64 }
	var pts [256]smp
	np := 0
	for i := 0; i < n-1 && np < len(pts); i++ {
		ax, ay, ar := d.spinePt(i-1, tail)
		bx, by, br := d.spinePt(i, tail)
		cx, cy, cr := d.spinePt(i+1, tail)
		ex, ey, er := d.spinePt(i+2, tail)
		steps := int(math.Hypot(cx-bx, cy-by)) + 1
		for k := 0; k < steps && np < len(pts); k++ {
			t := float64(k) / float64(steps)
			x := catmull(ax, bx, cx, ex, t)
			y := catmull(ay, by, cy, ey, t)
			r := math.Max(0.5, catmull(ar, br, cr, er, t))
			f := x / W
			if f > 0.38 && f < 0.6 { // the chest rises and falls
				r += swell * math.Sin((f-0.38)/0.22*math.Pi)
			}
			pts[np] = smp{x, y, r}
			np++
		}
	}

	// Legs first, behind: a hind leg at the haunch, a foreleg reaching
	// forward under the head.
	hip := pts[np*45/100]
	footX := hip.x - 1.2*sc
	footY := d.surface(footX)
	d.ellipse(px, hip.x+0.6*sc, hip.y+0.3*hip.r, hip.r*0.75, hip.r*0.7, hrdScaleLo)
	d.thick(px, hip.x, hip.y+hip.r*0.5, footX, footY, 1.8*sc, hrdScaleLo)
	sh := pts[np*70/100]
	pawX := d.head[0] + 0.15*d.hl
	pawY := d.surface(pawX)
	d.thick(px, sh.x, sh.y+sh.r*0.3, pawX, pawY-0.5*sc, 2*sc, hrdScaleLo)

	// The body: scales, a rim of light along the back, the belly plates
	// underneath.
	for i := 0; i < np; i++ {
		p := pts[i]
		d.disc(px, p.x, p.y, p.r, hrdScale)
	}
	for i := 0; i < np; i++ {
		p := pts[i]
		if p.r < 1 {
			continue
		}
		top := int(p.y - p.r + 0.5)
		d.set(px, int(p.x), top, hrdScaleHi)
		d.set(px, int(p.x), top+1, hrdScale.mix(hrdScaleHi, 0.4))
		if hash(int(p.x), int(p.y)/2)%4 == 0 { // a scale catching the light
			d.set(px, int(p.x), int(p.y-p.r*0.2), hrdScale.mix(hrdScaleHi, 0.3))
		}
		belly := hrdBelly
		if i%3 == 0 {
			belly = hrdBellyLo // the seams between plates
		}
		for y := int(p.y + p.r*0.45); y <= int(p.y+p.r-0.3); y++ {
			d.set(px, int(p.x), y, belly)
		}
	}
	// Spikes along the back, raked toward the tail.
	for i := 4; i < np*80/100; i += max(3, int(2.5*sc)) {
		p := pts[i]
		h := 0.45*p.r + 1
		top := p.y - p.r + 0.5
		d.tri(px, p.x-1, top, p.x+1.2, top, p.x-0.8*h, top-h, hrdSpike)
	}

	// Claws on the hind foot and the forepaw.
	for k := 0; k < 3; k++ {
		d.set(px, int(footX-sc)+k*int(math.Max(1, sc)), int(footY), hrdHorn)
		d.set(px, int(pawX)+k*int(math.Max(1, sc)), int(pawY), hrdHorn)
	}

	// The near wing, folded along the back: an arm up to the elbow, a
	// forearm forward to the wrist, and fingers trailing back to the body,
	// with the membrane scalloped between them.
	s0 := pts[np*55/100]
	sx, sy := s0.x, s0.y-s0.r*0.6
	ex, ey := sx-0.08*W, sy-9*sc
	wx, wy := sx+0.02*W, sy-12*sc
	var tips [3][2]float64
	for k, f := range []float64{0.22, 0.31, 0.40} {
		p := pts[int(f/0.72*float64(np))%np]
		tips[k] = [2]float64{p.x, p.y - p.r*0.7}
	}
	// The membrane's outline, elbow to shoulder, scalloped between the
	// finger tips; it is filled as a fan from the wrist.
	pts2 := [8][2]float64{}
	m := 0
	pts2[m] = [2]float64{ex, ey}
	m++
	for k, tp := range tips {
		if k > 0 {
			mx, my := (tips[k-1][0]+tp[0])/2, (tips[k-1][1]+tp[1])/2
			pts2[m] = [2]float64{lerp(mx, wx, 0.3), lerp(my, wy, 0.3)}
			m++
		}
		pts2[m] = tp
		m++
	}
	pts2[m] = [2]float64{sx, sy}
	m++
	for k := 0; k+1 < m; k++ {
		c := hrdWing
		if k%2 == 1 {
			c = hrdWingLo
		}
		d.tri(px, wx, wy, pts2[k][0], pts2[k][1], pts2[k+1][0], pts2[k+1][1], c)
	}
	d.thick(px, sx, sy, ex, ey, math.Max(1, 1.4*sc), hrdBone)
	d.thick(px, ex, ey, wx, wy, math.Max(1, 1.2*sc), hrdBone)
	for _, tp := range tips {
		d.line(px, wx, wy, tp[0], tp[1], hrdBone.scale(0.8))
	}
	d.set(px, int(wx), int(wy)-1, hrdHorn) // the claw at the wrist
	d.set(px, int(wx)+1, int(wy)-2, hrdHorn)

	// The head, resting on the gold, snout to the right: a broad skull
	// narrowing to the snout, a brow, a long jaw, swept-back horns.
	hx, hy, L := d.head[0], d.head[1], d.hl
	for i := 0; i <= int(L); i++ {
		f := float64(i) / L
		cy := hy + 0.6*sc*f
		half := 2.5 * sc * (0.85 + 0.4*f)
		if f > 0.4 {
			half = lerp(2.5*sc*1.01, 0.9*sc, (f-0.4)/0.6)
		}
		x := int(hx) + i
		top, bot := int(cy-half+0.5), int(cy+half*0.8)
		d.rect(px, x, top, x+1, bot+1, hrdScale)
		d.set(px, x, top, hrdScaleHi)
		if f > 0.22 && f < 0.42 { // the brow
			d.set(px, x, top-1, hrdScaleHi.scale(0.85))
		}
		if f > 0.38 { // the jaw line
			d.set(px, x, int(cy+half*0.25), hrdMouth)
			for y := int(cy+half*0.25) + 1; y <= bot; y++ {
				d.set(px, x, y, hrdBelly.scale(0.8))
			}
		}
	}
	jx := hx + 0.82*L
	d.set(px, int(jx), int(hy+0.6*sc*0.82+0.9*sc*0.6), hrdHorn)  // a fang
	d.set(px, int(hx+0.96*L), int(hy+0.6*sc-0.9*sc+1), hrdMouth) // the nostril
	// Horns, from the back of the skull, swept back and up.
	tx, ty := hx+0.12*L, hy-2.4*sc
	d.thick(px, tx, ty, tx-3*sc, ty-2.6*sc, math.Max(1, 1.6*sc), hrdHorn)
	d.thick(px, tx-3*sc, ty-2.6*sc, tx-6.5*sc, ty-2.8*sc, math.Max(1, sc), hrdHorn)
	d.thick(px, tx+sc, ty+0.6*sc, tx-2*sc, ty-1.2*sc, math.Max(1, 1.2*sc), hrdHorn.scale(0.7))
	d.line(px, tx-2*sc, ty-1.2*sc, tx-4.5*sc, ty-1*sc, hrdHorn.scale(0.7))
	// Frills behind the jaw.
	for k := 0; k < 3; k++ {
		y := hy + float64(k)*0.9*sc
		d.tri(px, hx+0.08*L, y-0.4*sc, hx+0.08*L, y+0.5*sc, hx-2*sc, y+0.9*sc, hrdSpike)
	}
}

func (d *hoard) eye() (int, int) {
	return int(d.head[0] + 0.33*d.hl), int(d.head[1] - 0.9*d.sc)
}

func (d *hoard) Render(dst *buffer.Buffer, t time.Duration) {
	if d.prepare(dst) {
		d.build()
	}
	if d.w == 0 || d.h == 0 {
		return
	}
	d.begin()
	px, s, W, sc := d.px, t.Seconds(), d.pw, d.sc
	kind, in := episode(t, 30, 4, 271)

	// A slow breath: in for three seconds, out for three.
	breath := math.Mod(s, 6)
	swell := 0.0
	if breath < 3 {
		swell = quantize(breath/3, 2) * math.Max(1, sc)
	} else {
		swell = quantize(1-(breath-3)/3, 2) * math.Max(1, sc)
	}
	tail := 0.0
	if kind == 2 && in > 8 {
		tail = math.Min(1, (in-8)/0.6) * 3 * math.Max(1, sc)
	}
	d.dragon(px, swell, tail)

	// Smoke from the nostrils on the out-breath.
	if breath >= 3 {
		nx, ny := d.head[0]+d.hl, d.head[1]
		for i := 0; i < 4; i++ {
			p := math.Mod((breath-3)/3+float64(i)/4, 1)
			x := int(nx + p*8*sc)
			y := int(ny - p*10*sc + math.Sin(p*6)*sc)
			d.glyph(d.gl, x, y, '~', hrdSmoke.scale(0.9*(1-p)))
		}
	}

	// Glints on the gold: a few at a time, a new set every half second.
	g := int(s * 2)
	for i := 0; i < 5; i++ {
		x := int(unit(g*5+i, 272) * float64(W))
		if x < 0 || x >= W {
			continue
		}
		y := d.heap[x] + 1 + int(unit(g*5+i, 273)*float64(d.ph-d.heap[x]))
		if hash(g, i)%3 == 0 {
			continue
		}
		r := '·'
		if i%2 == 0 {
			r = '✦'
		}
		d.glyph(d.gl, x, y, r, hrdGlint.scale(0.6+0.4*unit(g, i+274)))
	}

	// The eye: shut, or open and looking about as an episode.
	ex, ey := d.eye()
	switch {
	case kind == 0 && in > 3 && in < 15:
		r := '●'
		switch {
		case in < 3.6 || in > 14.2:
			r = '-'
		case int(in/2)%3 == 1:
			r = '◐'
		case int(in/2)%3 == 2:
			r = '◑'
		}
		c := hrdEye
		if r == '-' {
			c = hrdEye.scale(0.6)
		}
		d.glyph(d.gl, ex, ey, r, c)
	default:
		d.glyph(d.gl, ex, ey, '‿', hrdShut)
	}

	switch kind {
	case 1, 2: // coins slide down the heap
		n, at := 1, 4.0
		if kind == 2 {
			n, at = 5, 8.2
		}
		for i := 0; i < n; i++ {
			p := (in - at - float64(i)*0.3) / 2.5
			if p < 0 || p > 1 {
				continue
			}
			x0 := W/2 - W/10 + i*W/25
			if kind == 2 {
				x0 = int(hrdSpine[2][0]*float64(W)) + i*3
			}
			dir := 1
			if x0 < W/2 {
				dir = -1
			}
			x := x0 + dir*int(p*float64(W)/5)
			if x < 0 || x >= W {
				continue
			}
			y := d.heap[x] - 1
			r := '•'
			if int(in*6)%2 == 0 {
				r = '·'
			}
			d.glyph(d.gl, x, y+2, r, hrdGlint.scale(0.8))
		}
	}
	d.compose(dst)
}

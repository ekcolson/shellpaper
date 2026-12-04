package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	trhPlank   = rgb{24, 15, 9}
	trhPlankLo = rgb{16, 10, 6}
	trhPlankHi = rgb{32, 20, 12}
	trhBeam    = rgb{18, 11, 7}
	trhSkyTop  = rgb{4, 6, 14}
	trhSkyLow  = rgb{8, 12, 22}
	trhLeaf    = rgb{6, 14, 9}
	trhLeafHi  = rgb{10, 20, 12}
	trhStar    = rgb{110, 116, 130}
	trhMap     = rgb{46, 38, 24}
	trhMapInk  = rgb{26, 18, 12}
	trhMapRed  = rgb{60, 18, 12}
	trhRug     = rgb{34, 14, 12}
	trhRugB    = rgb{20, 24, 18}
	trhBrass   = rgb{44, 32, 14}
	trhBrassHi = rgb{60, 46, 20}
	trhRope    = rgb{26, 20, 14}
	trhFlame   = rgb{210, 150, 60}
	trhGlow    = rgb{26, 15, 5}
	trhFly     = rgb{150, 170, 70}
	trhOwl     = rgb{20, 16, 12}
	trhOwlEye  = rgb{170, 140, 40}
	trhMeteor  = rgb{170, 175, 190}
)

var trhBulbs = [4]rgb{{180, 70, 50}, {170, 140, 50}, {70, 150, 90}, {80, 110, 180}}

var trhOwlRows = [2][]string{
	{".#.#.", ".###.", "#e#e#", "#####", ".###.", ".###.", "..#.."},
	{"#...#", "##.##", ".###.", "..#..", "....."},
}

// Treehouse is the inside of a treehouse at night: plank walls, a lantern
// hanging from the roof beam, fairy lights strung along the wall, a map
// pinned up, a rag rug, and a toy telescope on its tripod at the window,
// where leaves move against the stars and fireflies drift past. Now and
// then an owl lands on the sill, a shooting star crosses the window, or
// the wind sways the whole treehouse and the lantern swings.
func Treehouse() compose.Backdrop { return &treehouse{} }

type treehouse struct {
	pix
	floor  int
	window [4]int
	hook   [2]float64
	n      int
}

func (h *treehouse) Interval() time.Duration { return time.Second / 10 }

func (h *treehouse) build() {
	b, W, H := h.base, h.pw, h.ph
	h.n = h.scaleN()
	h.floor = H * 80 / 100
	// Plank walls, boards of slightly different shades.
	bw := max(4, W/24)
	for x := 0; x < W; x += bw {
		c := trhPlank.scale(0.85 + 0.3*unit(x, 680))
		h.rect(b, x, 0, x+bw, h.floor, c)
		h.rect(b, x, 0, x+1, h.floor, trhPlankLo)
		h.set(b, x+bw/2, h.floor/3+int(unit(x, 681)*10), trhPlankLo) // a nail
	}
	h.tex(b, 0, 0, W, h.floor, 0.12, 1, 8, 682)
	h.rect(b, 0, H*6/100, W, H*6/100+3, trhBeam)

	// The window, right of centre, square.
	wx0, wx1 := W*56/100, W*84/100
	wy0, wy1 := H*20/100, H*58/100
	h.window = [4]int{wx0, wy0, wx1, wy1}
	h.rect(b, wx0-2, wy0-2, wx1+2, wy1+2, trhBeam)
	h.vgrad(b, wx0, wy0, wx1, wy1, trhSkyTop, trhSkyLow)
	h.rect(b, wx0-3, wy1+2, wx1+3, wy1+3, trhPlankHi) // the sill

	// The map, pinned up on the left wall.
	mx0, my0 := W*10/100, H*18/100
	mw, mh := W*20/100, H*24/100
	h.rect(b, mx0, my0, mx0+mw, my0+mh, trhMap)
	h.tex(b, mx0, my0, mx0+mw, my0+mh, 0.15, 3, 3, 683)
	for i := 0; i < 5; i++ { // coastline and a dotted path to an X
		x0 := float64(mx0) + unit(i, 684)*float64(mw)*0.5
		y0 := float64(my0) + unit(i, 685)*float64(mh)
		h.line(b, x0, y0, x0+float64(mw)*0.25, y0+float64(mh)*0.15, trhMapInk)
	}
	for k := 0; k < 8; k++ {
		if k%2 == 0 {
			h.set(b, mx0+3+k*mw/12, my0+mh*2/3-k, trhMapRed)
		}
	}
	h.set(b, mx0+mw*3/4, my0+mh/3, trhMapRed)
	h.set(b, mx0+mw*3/4+1, my0+mh/3+1, trhMapRed)
	h.set(b, mx0+mw*3/4+1, my0+mh/3, trhMapRed.scale(0.7))
	h.set(b, mx0+mw*3/4, my0+mh/3+1, trhMapRed.scale(0.7))
	h.set(b, mx0+1, my0+1, trhBrassHi) // pins
	h.set(b, mx0+mw-2, my0+1, trhBrassHi)

	// The floor, a rag rug.
	h.rect(b, 0, h.floor, W, H, trhPlankLo)
	for y := h.floor + 2; y < H; y += 3 {
		h.rect(b, 0, y, W, y+1, trhBeam)
	}
	cx := float64(W) * 0.42
	for r := 0; r < 5; r++ {
		c := trhRug
		if r%2 == 1 {
			c = trhRugB
		}
		h.ellipse(b, cx, float64(H)-2, float64(W)*0.22-float64(r*3), float64(H-h.floor)*0.7-float64(r), c)
	}

	// The telescope on its tripod at the window.
	tx, ty := float64(wx0)-float64(W)*0.04, float64(wy1)-2
	h.line(b, tx, ty, tx-4, float64(h.floor), trhBeam)
	h.line(b, tx, ty, tx+3, float64(h.floor), trhBeam)
	h.line(b, tx, ty, tx, float64(h.floor), trhBeam)
	h.line(b, tx-4, ty+2, tx+float64(W)*0.06, ty-float64(H)*0.08, trhBrass)
	h.line(b, tx-4, ty+1, tx+float64(W)*0.06, ty-float64(H)*0.08-1, trhBrassHi)

	h.hook = [2]float64{float64(W) * 0.42, float64(H*6/100 + 3)}
}

func (h *treehouse) Render(dst *buffer.Buffer, t time.Duration) {
	if h.prepare(dst) {
		h.build()
	}
	if h.w == 0 || h.h == 0 {
		return
	}
	h.begin()
	px, s, W, H := h.px, t.Seconds(), h.pw, h.ph
	kind, in := episode(t, 30, 4, 690)
	w := h.window
	windy := kind == 2 && in > 4 && in < 20
	gust := 0.0
	if windy {
		gust = math.Sin((in - 4) / 16 * math.Pi)
	}

	// Outside: stars, then leaves moving against them.
	for i := 0; i < (w[2]-w[0])/3; i++ {
		x := w[0] + int(unit(i, 691)*float64(w[2]-w[0]))
		y := w[1] + int(unit(i, 692)*float64(w[3]-w[1])*0.6)
		if hash(i+int(s*0.7), 693)%5 != 0 {
			h.glyph(h.gl, x, y, '·', trhStar.scale(0.4+0.4*unit(i, 694)))
		}
	}
	shift := math.Round(math.Sin(s*0.6)*1.5 + gust*4*math.Sin(s*5))
	for y := w[1]; y < w[3]; y++ {
		for x := w[0]; x < w[2]; x++ {
			fy := float64(y-w[1]) / float64(w[3]-w[1])
			n := noise((float64(x)+shift)/5, float64(y)/4, 695)
			edge := math.Max(math.Max(0, 1-float64(x-w[0])/float64(w[2]-w[0])*3), fy*fy) // leaves at the left and the bottom
			if n+edge*0.6 > 0.85 {
				c := trhLeaf
				if n > 0.7 {
					c = trhLeafHi
				}
				h.set(px, x, y, c)
				h.gl[(y/2)*h.w+x] = glyph{} // leaves hide the stars
			}
		}
	}

	// Fireflies drifting past outside.
	q := math.Floor(s*3) / 3
	for i := 0; i < 4; i++ {
		x := float64(w[0]) + (0.1+0.8*noise(q*0.08, float64(i)*5, 696))*float64(w[2]-w[0])
		y := float64(w[1]) + (0.3+0.6*noise(q*0.08, float64(i)*5+2, 697))*float64(w[3]-w[1])
		if k := flicker(t, 698+i, 0); k > 0.3 {
			h.glyph(h.gl, int(x), int(y), '·', trhFly.scale(k))
		}
	}

	// A shooting star across the window.
	if kind == 1 && in > 6 && in < 7.2 {
		p := (in - 6) / 1.2
		x := lerp(float64(w[0]), float64(w[2]), p)
		y := lerp(float64(w[1])+2, float64(w[1])+float64(w[3]-w[1])*0.4, p)
		for k := 0; k < 4; k++ {
			h.glyph(h.gl, int(x)-k*2, int(y)-k, '·', trhMeteor.scale(1-float64(k)*0.22))
		}
	}

	// The fairy lights, strung in loops along the wall, twinkling.
	sag := func(x float64) float64 {
		loop := math.Mod(x, float64(W)/4) / (float64(W) / 4)
		return float64(H)*0.1 + math.Sin(loop*math.Pi)*float64(H)*0.06
	}
	for x := 0; x < W; x++ {
		h.set(px, x, int(sag(float64(x)))-1, trhRope)
	}
	nb := W / 5
	for i := 0; i < nb; i++ {
		x := float64(i) / float64(nb) * float64(W)
		y := sag(x)
		if i%2 == 0 {
			k := 0.55 + 0.45*quantize(noise(s*0.8, float64(i), 699), 2)
			h.glyph(h.gl, int(x), int(y), '•', trhBulbs[(i/2)%4].scale(k))
		}
	}

	// The lantern swinging from the beam; harder in the wind.
	amp := 0.06 + gust*0.35
	sw := math.Round(math.Sin(s*1.4)*amp*20) / 20
	l := float64(H) / 4
	lx := h.hook[0] + math.Sin(sw)*l
	ly := h.hook[1] + math.Cos(sw)*l
	h.line(px, h.hook[0], h.hook[1], lx, ly, trhRope)
	h.rect(px, int(lx)-1, int(ly), int(lx)+2, int(ly)+3, trhBrass)
	h.rect(px, int(lx)-1, int(ly), int(lx)+2, int(ly)+1, trhBrassHi)
	h.light(px, math.Round(lx), ly+1, float64(H)/2.5, trhGlow, glow(t, 700))
	h.glyph(h.gl, int(math.Round(lx)), int(ly)+1, '▴', trhFlame.scale(flicker(t, 701, 0.75)))

	if kind == 0 && in > 3 { // an owl flies in and sits on the sill
		sill := [2]float64{float64(w[2] - 8*h.n), float64(w[3] + 2 - 7*h.n)}
		pal := map[byte]rgb{'#': trhOwl, 'e': trhOwlEye.scale(0.3)}
		switch {
		case in < 7:
			p := (in - 3) / 4
			x := lerp(float64(w[2]+4), sill[0], p)
			y := lerp(float64(w[1]), sill[1]+float64(2*h.n), p)
			h.spriteN(px, int(x), int(y), trhOwlRows[1], pal, false, h.n)
		case in < 27:
			h.spriteN(px, int(sill[0]), int(sill[1]), trhOwlRows[0], pal, false, h.n)
			if int(in*2)%11 != 0 { // its eyes, catching the lantern
				h.glyph(h.gl, int(sill[0])+h.n, int(sill[1])+2*h.n, '·', trhOwlEye)
				h.glyph(h.gl, int(sill[0])+3*h.n, int(sill[1])+2*h.n, '·', trhOwlEye)
			}
		}
	}
	h.compose(dst)
}

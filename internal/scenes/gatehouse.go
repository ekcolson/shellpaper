package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	gatSkyTop  = rgb{10, 6, 16}
	gatSkyMid  = rgb{24, 9, 14}
	gatSkyLow  = rgb{40, 15, 8}
	gatSun     = rgb{74, 32, 10}
	gatSunRim  = rgb{52, 22, 8}
	gatCloud   = rgb{30, 12, 14}
	gatStone   = rgb{12, 8, 10}
	gatStoneHi = rgb{30, 14, 10}
	gatStoneLo = rgb{7, 5, 7}
	gatHole    = rgb{3, 2, 3}
	gatIron    = rgb{24, 18, 18}
	gatWood    = rgb{20, 12, 8}
	gatWater   = rgb{12, 6, 10}
	gatWaterHi = rgb{34, 14, 10}
	gatRoad    = rgb{14, 10, 9}
	gatField   = rgb{8, 7, 7}
	gatBanner  = rgb{44, 10, 10}
	gatFlame   = rgb{220, 130, 40}
	gatGlow    = rgb{24, 12, 3}
	gatWindow  = rgb{70, 42, 12}
	gatRider   = rgb{6, 4, 5}
	gatGriffin = rgb{5, 3, 5}
)

var gatGriffinRows = [2][]string{
	{ // wings up
		"#.......#",
		"##.....##",
		".##...##.",
		"..#####..",
		".#######.",
		"#..#.#...",
	},
	{ // wings down
		".........",
		"....##...",
		"..######.",
		".#######.",
		"##.#.#.##",
		"#.......#",
	},
}

var gatRiderRows = []string{
	"..#......",
	".###.....",
	".##......",
	"####..#..",
	"########.",
	".######..",
	".#....#..",
	".#....#..",
}

// Gatehouse is a castle gate at sunset, seen from the road: the sun sinking
// in deep embers behind the towers, long shadows over the moat, a
// drawbridge down to a portcullis, torches already lit on either side and a
// banner stirring above. A guard's torch walks the wall. Now and then the
// portcullis cranks up and a rider goes in, a griffin crosses the sun, or a
// horn sounds and the windows light one by one as dusk falls.
func Gatehouse() compose.Backdrop { return &gatehouse{} }

type gatehouse struct {
	pix
	wallTop, foot int       // the curtain wall's top and foot
	gate          [4]int    // the gateway: x0, y0, x1, y1
	towers        [2][2]int // tower x0, x1
	towerTop      int
	torches       [2][2]int
	pole          [2]int
	windows       [8][2]int
	nwin          int
	sun           [3]float64
	n             int
}

func (g *gatehouse) Interval() time.Duration { return time.Second / 10 }

func (g *gatehouse) build() {
	b, W, H := g.base, g.pw, g.ph
	g.n = g.scaleN()
	g.foot = H * 62 / 100
	g.wallTop = H * 40 / 100
	g.towerTop = H * 18 / 100
	mid := g.wallTop + (g.foot-g.wallTop)/3
	g.vgrad(b, 0, 0, W, mid, gatSkyTop, gatSkyMid)
	g.vgrad(b, 0, mid, W, g.foot, gatSkyMid, gatSkyLow)
	// The sun, low, half behind the wall, with long bands of cloud.
	g.sun = [3]float64{float64(W) * 0.68, float64(g.wallTop) + 2, math.Max(3, float64(H)/9)}
	g.disc(b, g.sun[0], g.sun[1], g.sun[2]+1.5, gatSunRim)
	g.disc(b, g.sun[0], g.sun[1], g.sun[2], gatSun)
	// Long, thin clouds, lit from below by the sun, ragged at the ends.
	for i := 0; i < 5; i++ {
		cy := float64(H) * (0.06 + 0.065*float64(i))
		cx := float64(W) * (0.15 + 0.7*unit(i, 400))
		l := float64(W) * (0.12 + 0.18*unit(i, 401))
		th := 1.2 + unit(i, 407)*1.3
		for y := int(cy - th); y <= int(cy+th); y++ {
			for x := int(cx - l); x <= int(cx+l); x++ {
				dx, dy := (float64(x)-cx)/l, (float64(y)-cy)/th
				d := dx*dx + dy*dy
				if d < 1 && noise(float64(x)/5, float64(y)/2, 408+i) > 0.3 {
					c := gatCloud
					if y > int(cy) {
						c = gatSunRim.scale(0.75) // the underside, catching the light
					}
					g.blend(b, x, y, c, 0.8*(1-d))
				}
			}
		}
	}

	// The curtain wall, edge to edge, with crenels.
	g.rect(b, 0, g.wallTop, W, g.foot, gatStone)
	cw := max(2, W/40)
	for x := 0; x < W; x += cw * 2 {
		g.rect(b, x, g.wallTop-2, x+cw, g.wallTop, gatStone)
	}
	g.tex(b, 0, g.wallTop-2, W, g.foot, 0.25, 4, 2, 402)

	// Two towers flanking the gate, round-ish: lit on the sunward edge.
	cx := W / 2
	tw := max(8, W/8)
	gw := max(6, W/9)
	for k, x0 := range []int{cx - gw/2 - tw, cx + gw/2} {
		g.towers[k] = [2]int{x0, x0 + tw}
		g.rect(b, x0, g.towerTop, x0+tw, g.foot, gatStone)
		for x := x0; x < x0+tw; x += cw * 2 {
			g.rect(b, x, g.towerTop-3, x+cw, g.towerTop, gatStone)
		}
		g.rect(b, x0+tw-max(1, tw/6), g.towerTop-3, x0+tw, g.foot, gatStoneHi.scale(0.7))
		g.rect(b, x0, g.towerTop-3, x0+max(1, tw/6), g.foot, gatStoneLo)
		g.tex(b, x0, g.towerTop-3, x0+tw, g.foot, 0.25, 3, 2, 403+k)
		// Arrow slits, which light up when the horn sounds.
		for j := 0; j < 2; j++ {
			wx := x0 + tw/2
			wy := g.towerTop + (g.foot-g.towerTop)*(j+1)/4
			g.rect(b, wx, wy, wx+1, wy+2, gatHole)
			if g.nwin < len(g.windows) {
				g.windows[g.nwin] = [2]int{wx, wy}
				g.nwin++
			}
		}
		g.torches[k] = [2]int{x0 + tw/2, g.foot - (g.foot-g.towerTop)/5}
	}
	// The gatehouse between them, a little taller than the wall.
	gy := g.wallTop - H/14
	g.rect(b, cx-gw/2, gy, cx+gw/2, g.foot, gatStone)
	for x := cx - gw/2; x < cx+gw/2; x += cw * 2 {
		g.rect(b, x, gy-2, x+cw, gy, gatStone)
	}
	g.pole = [2]int{cx, gy - 2}
	// The gateway: an arch, dark, with the portcullis in it.
	ah := (g.foot - g.wallTop) * 3 / 4
	aw := gw * 2 / 3
	g.gate = [4]int{cx - aw/2, g.foot - ah, cx + aw/2, g.foot}
	for y := g.foot - ah; y < g.foot; y++ {
		f := float64(y-(g.foot-ah)) / float64(aw/2)
		w := float64(aw) / 2
		if f < 1 {
			w *= math.Sqrt(1 - (1-f)*(1-f))
		}
		g.rect(b, cx-int(w), y, cx+int(w)+1, y+1, gatHole)
	}
	// More windows along the wall.
	for _, fx := range []float64{0.1, 0.22, 0.78, 0.9} {
		wx, wy := int(fx*float64(W)), g.wallTop+(g.foot-g.wallTop)/3
		g.rect(b, wx, wy, wx+1, wy+2, gatHole)
		if g.nwin < len(g.windows) {
			g.windows[g.nwin] = [2]int{wx, wy}
			g.nwin++
		}
	}

	// The moat, reflecting the sky, and the drawbridge down across it.
	my := g.foot + (H-g.foot)/5
	g.vgrad(b, 0, g.foot, W, my, gatWaterHi, gatWater)
	g.tex(b, 0, g.foot, W, my, 0.2, 8, 1, 405)
	g.rect(b, 0, my, W, H, gatField)
	g.tex(b, 0, my, W, H, 0.25, 6, 2, 406)
	// The road, widening toward us, and the bridge planks over the water.
	for y := g.foot; y < H; y++ {
		f := float64(y-g.foot) / float64(H-g.foot)
		w := float64(aw)/2 + f*float64(W)*0.18
		c := gatRoad
		if y < my {
			c = gatWood
			if (y-g.foot)%2 == 0 {
				c = gatWood.scale(0.8)
			}
		}
		g.rect(b, cx-int(w), y, cx+int(w)+1, y+1, c)
	}
	// Long shadows of the towers across the moat and the field, cast away
	// from the sun.
	for k := 0; k < 2; k++ {
		x0, x1 := g.towers[k][0], g.towers[k][1]
		for y := g.foot; y < H; y++ {
			d := float64(y-g.foot) * 0.9
			for x := x0 - int(d); x < x1-int(d); x++ {
				g.set(b, x, y, g.get(b, x, y).scale(0.6))
			}
		}
	}
}

func (g *gatehouse) Render(dst *buffer.Buffer, t time.Duration) {
	if g.prepare(dst) {
		g.build()
	}
	if g.w == 0 || g.h == 0 {
		return
	}
	g.begin()
	px, s, W, H := g.px, t.Seconds(), g.pw, g.ph
	kind, in := episode(t, 30, 4, 410)

	// Torches by the gate.
	for i, tc := range g.torches {
		g.light(px, float64(tc[0]), float64(tc[1]), float64(H)/7, gatGlow, glow(t, 411+i))
		g.glyph(g.gl, tc[0], tc[1], '▴', gatFlame.scale(flicker(t, 413+i, 0.6)))
		g.rect(px, tc[0], tc[1]+1, tc[0]+1, tc[1]+3, gatWood)
	}

	// The banner on its pole, rippling.
	p := g.pole
	ph := max(6, H/8)
	g.rect(px, p[0], p[1]-ph, p[0]+1, p[1], gatIron)
	bw, bh := max(5, W/18), max(3, H/16)
	q := math.Floor(s*4) / 4
	for i := 0; i < bw; i++ {
		dy := int(math.Round(math.Sin(q*3-float64(i)*0.8) * float64(i) / float64(bw) * 1.5))
		g.rect(px, p[0]+1+i, p[1]-ph+dy, p[0]+2+i, p[1]-ph+bh+dy-i/4, gatBanner)
	}

	// Ripples on the moat.
	my := g.foot + (H-g.foot)/5
	for i := 0; i < W/10; i++ {
		x := int(unit(i, 414) * float64(W))
		y := g.foot + 1 + int(unit(i, 415)*float64(my-g.foot-1))
		if int(s*2+unit(i, 416)*5)%4 == 0 {
			g.rect(px, x, y, x+3, y+1, gatWaterHi.scale(1.3))
		}
	}

	// A guard's torch walking the left wall and back.
	gp := math.Mod(s/24, 1)
	gp = 1 - math.Abs(1-2*gp)
	gx := lerp(float64(W)*0.03, float64(g.towers[0][0]-2), gp)
	g.glyph(g.gl, int(gx), g.wallTop-3, '·', gatFlame.scale(0.8))

	// The portcullis: down, unless it is cranked up for a rider.
	gt := g.gate
	lift := 0.0
	if kind == 0 {
		switch {
		case in > 3 && in < 7:
			lift = (in - 3) / 4
		case in >= 7 && in < 17:
			lift = 1
		case in >= 17 && in < 21:
			lift = 1 - (in-17)/4
		}
		lift = quantize(lift, 6)
	}
	off := int(lift * float64(gt[3]-gt[1]))
	for x := gt[0] + 1; x < gt[2]; x += 2 {
		g.rect(px, x, gt[1], x+1, gt[3]-off, gatIron)
	}
	for y := gt[1] + 2; y < gt[3]-off; y += 3 {
		g.rect(px, gt[0]+1, y, gt[2], y+1, gatIron)
	}

	switch kind {
	case 0: // a rider comes up the road and in under the gate
		if in > 4 && in < 16 {
			p := (in - 4) / 12
			cx := float64(W) / 2
			y := lerp(float64(H)+2, float64(gt[3]), p)
			scale := lerp(1.1, 0.6, p)
			n := max(1, int(math.Round(float64(g.n)*scale)))
			rh := len(gatRiderRows) * n
			x := int(cx + lerp(float64(W)*0.12, 0, p))
			if p < 0.95 {
				g.spriteN(px, x-4*n+1, int(y)-rh, gatRiderRows, map[byte]rgb{'#': gatSunRim.scale(0.6)}, false, n) // lit by the sun
				g.spriteN(px, x-4*n, int(y)-rh, gatRiderRows, map[byte]rgb{'#': gatRider}, false, n)
			}
		}
	case 1: // a griffin flies across the sun
		if in > 4 && in < 20 {
			p := (in - 4) / 16
			x := lerp(-10, float64(W)+2, p)
			y := g.sun[1] - g.sun[2]*0.6 + math.Sin(p*math.Pi*2)*2
			g.spriteN(px, int(x), int(y), gatGriffinRows[int(in*4)%2], map[byte]rgb{'#': gatGriffin}, false, g.n)
		}
	case 2: // a horn sounds; the windows light one by one
		if in > 3 {
			for i := 0; i < g.nwin; i++ {
				if in-3 > float64(i)*1.4 && in < 28 {
					w := g.windows[i]
					g.rect(px, w[0], w[1], w[0]+1, w[1]+2, gatWindow.scale(flicker(t, 420+i, 0.75)))
				}
			}
		}
	}
	g.compose(dst)
}

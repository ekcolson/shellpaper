package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	chySkyTop  = rgb{4, 6, 11}
	chySkyLow  = rgb{11, 13, 17}
	chyMoon    = rgb{46, 48, 43}
	chyChurch  = rgb{9, 10, 12}
	chyChurchH = rgb{13, 14, 16}
	chyWindow  = rgb{30, 20, 8}
	chyWall    = rgb{15, 16, 15}
	chyGround  = rgb{8, 11, 8}
	chyGrass   = rgb{12, 17, 10}
	chyStone   = rgb{25, 26, 25}
	chyStoneHi = rgb{33, 34, 32}
	chyStoneLo = rgb{14, 15, 14}
	chyYew     = rgb{7, 7, 7}
	chyCrow    = rgb{3, 3, 4}
	chyFog     = rgb{26, 28, 31}
	chyGhost   = rgb{30, 34, 38}
	chyLantern = rgb{200, 140, 60}
	chyStar    = rgb{80, 86, 96}
	chyBeak    = rgb{70, 62, 40}
	chyGlow    = rgb{22, 14, 4}
)

var chyAngel = []string{
	"..#..",
	".###.",
	"#####",
	"#.#.#",
	"..#..",
	".###.",
	".###.",
	".###.",
	"#####",
}

// Churchyard is an overgrown churchyard under a low moon: leaning
// headstones in rows that fade into the dark, a stone angel on a plinth, a
// dead yew with a crow on its branch, and the church at the back with one
// window faintly lit. Fog drifts between the stones. Now and then a lantern
// bobs along the far wall, the crow takes off across the moon, or a pale
// shape stands behind a stone and then is gone.
func Churchyard() compose.Backdrop { return &churchyard{} }

type churchyard struct {
	pix
	horizon int
	window  [4]int // x0, y0, x1, y1
	crow    [2]int
	ghost   [3]int // x, top of the stone it stands behind, half width
}

func (c *churchyard) Interval() time.Duration { return time.Second / 10 }

func (c *churchyard) build() {
	b, W, H := c.base, c.pw, c.ph
	c.horizon = H * 11 / 20
	c.vgrad(b, 0, 0, W, c.horizon, chySkyTop, chySkyLow)

	// The moon, upper right, with a bite of cloud.
	mr := float64(max(2, H/11))
	mx, my := float64(W)*0.74, float64(H)*0.17
	c.disc(b, mx, my, mr, chyMoon)
	c.tex(b, int(mx-mr), int(my-mr), int(mx+mr+1), int(my+mr+1), 0.08, 2, 2, 41)

	// The church at the back: a nave with a pitched roof, a tower with a
	// spire on its left, and an arched window.
	nx0, nx1 := W*44/100, W*66/100
	ny := c.horizon - max(5, H/7)
	c.rect(b, nx0, ny, nx1, c.horizon, chyChurch)
	half := (nx1 - nx0) / 2
	for i := 0; i < half/2+1; i++ {
		c.rect(b, nx0+i*2, ny-i, nx1-i*2, ny-i+1, chyChurchH)
	}
	tx0, tx1 := nx0-max(3, W/30), nx0+1
	ty := ny - max(5, H/7)
	c.rect(b, tx0, ty, tx1, c.horizon, chyChurch)
	spire := max(4, H/8)
	for i := 0; i < spire; i++ {
		w := (tx1 - tx0) * (spire - i) / spire / 2
		mid := (tx0 + tx1) / 2
		c.rect(b, mid-w, ty-i, mid+w+1, ty-i+1, chyChurchH)
	}
	wx := (nx0 + nx1) / 2
	ww := max(1, (nx1-nx0)/10)
	wy0, wy1 := ny+2, ny+2+max(3, (c.horizon-ny)/2)
	c.rect(b, wx-ww, wy0+1, wx+ww+1, wy1, chyWindow)
	c.rect(b, wx-ww+1, wy0, wx+ww, wy0+1, chyWindow)
	c.rect(b, wx, wy0, wx+1, wy1, chyChurch) // the mullion
	c.window = [4]int{wx - ww, wy0, wx + ww + 1, wy1}

	// The churchyard wall along the horizon.
	c.rect(b, 0, c.horizon-2, W, c.horizon, chyWall)
	c.tex(b, 0, c.horizon-2, W, c.horizon, 0.2, 2, 1, 42)

	// Ground, and grass.
	c.vgrad(b, 0, c.horizon, W, H, chyGround, chyGrass)
	c.tex(b, 0, c.horizon, W, H, 0.25, 3, 1, 43)

	// The dead yew on the left, its branches bare.
	yx := float64(max(4, W/10))
	c.rect(b, int(yx)-1, int(float64(H)*0.3), int(yx)+2, H*4/5, chyYew)
	branches := [][4]float64{
		{yx, 0.45, -0.09, 0.30}, {yx, 0.40, 0.12, 0.26}, {yx, 0.33, 0.07, 0.20},
		{yx, 0.52, 0.10, 0.44}, {yx, 0.36, -0.05, 0.22},
	}
	for _, br := range branches {
		x1, y1 := br[0]+br[2]*float64(W), br[3]*float64(H)
		c.line(b, br[0], br[1]*float64(H), x1, y1, chyYew)
		c.line(b, x1, y1, x1+br[2]*float64(W)*0.3, y1-float64(H)*0.04, chyYew)
	}
	c.crow = [2]int{int(yx + 0.12*float64(W)*0.8), int(0.288*float64(H)) - 2}

	// Headstones in three rows, smaller and dimmer toward the back.
	for row := 0; row < 3; row++ {
		f := float64(row)
		y := c.horizon + int(float64(H-c.horizon)*(0.22+0.33*f))
		sw, sh := 3+2*row, max(3, H/20)+row*max(2, H/24)
		gap := sw*2 + 3
		shade := 0.7 + 0.15*f
		for i, x := 0, int(unit(row, 44)*float64(gap)); x < W; i, x = i+1, x+gap+int(unit(i, row+45)*float64(gap)) {
			if math.Abs(float64(x)-yx) < float64(sw+2) {
				continue
			}
			lean := (unit(i, row+46) - 0.5) * 3
			cross := hash(i, row+47)%5 == 0
			c.headstone(b, x, y, sw, sh, lean, cross, shade, i+row*31)
			if row == 1 && c.ghost[2] == 0 && x > W/3 && x < W/2 {
				c.ghost = [3]int{x + sw/2, y - sh, sw / 2}
			}
		}
	}
	if c.ghost[2] == 0 {
		c.ghost = [3]int{W * 2 / 5, c.horizon + (H-c.horizon)/2, 2}
	}

	// The stone angel on its plinth, right of centre, in front.
	ax, ay := W*80/100, H-max(4, H/8)
	c.rect(b, ax-2, ay, ax+7, H, chyStoneLo)
	c.rect(b, ax-2, ay, ax+7, ay+1, chyStone)
	c.sprite(b, ax, ay-len(chyAngel), chyAngel, map[byte]rgb{'#': chyStoneHi.scale(0.85)}, false)
}

func (c *churchyard) headstone(b []rgb, x, y, w, h int, lean float64, cross bool, shade float64, seed int) {
	col, hi := chyStone.scale(shade), chyStoneHi.scale(shade)
	if cross {
		for j := 0; j < h; j++ {
			dx := int(math.Round(lean * float64(h-j) / float64(h)))
			c.set(b, x+w/2+dx, y-j, col)
		}
		dx := int(math.Round(lean * 0.3))
		c.rect(b, x+dx, y-h*2/3, x+w+dx, y-h*2/3+1, hi)
		return
	}
	for j := 0; j < h; j++ {
		dx := int(math.Round(lean * float64(h-j) / float64(h)))
		x0, x1 := x+dx, x+w+dx
		if j == h-1 && w > 2 { // a rounded top
			x0++
			x1--
		}
		c.rect(b, x0, y-j, x1, y-j+1, col)
		c.set(b, x0, y-j, hi)
	}
	c.tex(b, x-2, y-h, x+w+2, y+1, 0.12, 2, 2, seed)
	c.rect(b, x-1, y, x+w+1, y+1, chyGrass.scale(1.2)) // grass at its foot
}

func (c *churchyard) Render(dst *buffer.Buffer, t time.Duration) {
	if c.prepare(dst) {
		c.build()
	}
	if c.w == 0 || c.h == 0 {
		return
	}
	c.begin()
	px, s, W, H := c.px, t.Seconds(), c.pw, c.ph
	kind, in := episode(t, 30, 4, 211)

	// Stars, in open sky.
	for i := 0; i < W/5; i++ {
		x, y := int(unit(i, 210)*float64(W)), int(unit(i, 211)*float64(c.horizon-H/6))
		k := quantize(noise(s*0.5, float64(i), 5), 3)
		if p := c.get(c.base, x, y); k > 0 && p.b > p.r+3 && p.r < 20 {
			c.glyph(c.gl, x, y, '·', chyStar.scale(0.35+0.5*k))
		}
	}

	// The lit window, a small steady glow.
	w := c.window
	c.light(px, float64(w[0]+w[2])/2, float64(w[1]+w[3])/2, float64(max(4, H/12)), chyGlow, glow(t, 212))

	// Fog: two bands drifting right a pixel a second.
	shift := math.Floor(s)
	for band := 0; band < 2; band++ {
		y0 := c.horizon - 2 + band*(H-c.horizon)*2/5
		bh := max(3, H/9)
		for y := y0; y < y0+bh && y < H; y++ {
			edge := 1 - math.Abs(float64(y-y0)-float64(bh)/2)/(float64(bh)/2)
			for x := 0; x < W; x++ {
				n := noise((float64(x)-shift*float64(1+band))/14, float64(band*7)+float64(y)/6, 213)
				a := quantize(clamp01((n-0.35)*1.6)*edge, 3) * 0.45
				if a > 0 {
					c.blend(px, x, y, chyFog, a)
				}
			}
		}
	}

	// The crow on its branch, turning its head now and then.
	cx, cy := c.crow[0], c.crow[1]
	flying := kind == 1 && in > 3 && in < 14
	if !flying {
		c.rect(px, cx, cy, cx+3, cy+2, chyCrow)
		c.set(px, cx+3, cy+2, chyCrow)
		beak := '▸'
		if int(s/3)%3 == 1 {
			beak = '◂'
		}
		bx := cx + 3
		if beak == '◂' {
			bx = cx - 1
		}
		c.glyph(c.gl, bx, cy, beak, chyBeak)
	}

	switch kind {
	case 0: // a lantern bobs along the far wall
		if in > 2 && in < 26 {
			p := (in - 2) / 24
			x := int(p * float64(W))
			y := c.horizon - 4 - int(math.Abs(math.Sin(in*2.5))*1.5)
			c.glyph(c.gl, x, y, '•', chyLantern.scale(flicker(t, 214, 0.7)))
			c.glyph(c.gl, x, y+2, '╹', chyChurchH.scale(1.6))
		}
	case 1: // the crow takes off and flies across the moon
		if flying {
			p := (in - 3) / 11
			x := cx + int(p*float64(W-cx+6))
			y := cy - int(math.Sin(p*math.Pi)*float64(H)/6) - int(p*float64(H)/10)
			r := 'v'
			if int(in*6)%2 == 0 {
				r = '^'
			}
			c.glyph(c.gl, x, y, r, rgb{14, 14, 16})
		}
	case 2: // a pale shape stands behind a stone
		if in > 4 && in < 14 {
			k := quantize(math.Sin((in-4)/10*math.Pi), 3)
			if k > 0 {
				g := c.ghost
				gh := max(5, H/7)
				for j := 0; j < gh; j++ {
					hw := g[2] + 1
					if j < 3 {
						hw = max(1, hw-1)
					}
					for x := g[0] - hw; x <= g[0]+hw; x++ {
						c.blend(px, x, g[1]-gh+j, chyGhost, 0.4+0.5*k)
					}
				}
				c.set(px, g[0]-1, g[1]-gh+1, chySkyTop)
				c.set(px, g[0]+1, g[1]-gh+1, chySkyTop)
			}
		}
	}
	c.compose(dst)
}

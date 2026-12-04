package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	clkWall    = rgb{14, 17, 13}
	clkPanel   = rgb{18, 21, 16}
	clkBench   = rgb{32, 20, 12}
	clkBenchHi = rgb{40, 26, 15}
	clkCase    = rgb{30, 16, 9}
	clkCaseHi  = rgb{40, 22, 12}
	clkFace    = rgb{34, 32, 26}
	clkBrass   = rgb{46, 35, 14}
	clkBrassHi = rgb{58, 44, 18}
	clkHand    = rgb{8, 8, 7}
	clkLamp    = rgb{26, 20, 8}
	clkBird    = rgb{40, 30, 18}
	clkBeak    = rgb{120, 90, 30}
)

// Clockmaker is a clockmaker's workshop: a wall of clocks, each keeping
// its own time, a tall case clock whose pendulum swings behind its glass,
// and brass gears turning on the bench under a lamp. Now and then a cuckoo
// pops out, every hand on the wall spins, or a gear slips a tooth.
func Clockmaker() compose.Backdrop { return &clockmaker{} }

type clockmaker struct {
	pix
	bench   int
	clocks  [9][3]float64 // x, y, radius
	nClock  int
	tallX   int
	pendY   int
	pendLen float64
	gears   [3][3]float64
	cuckoo  [2]int
}

func (c *clockmaker) Interval() time.Duration { return time.Second / 10 }

func (c *clockmaker) build() {
	b, W, H := c.base, c.pw, c.ph
	c.bench = H - max(3, H/4)
	c.rect(b, 0, 0, W, c.bench, clkWall)
	// Wainscot panels.
	pw := max(10, W/8)
	for x := 2; x+pw-2 < W; x += pw {
		c.rect(b, x, c.bench-max(4, H/5), x+pw-3, c.bench-1, clkPanel)
	}
	c.tex(b, 0, 0, W, c.bench, 0.1, 6, 6, 3)
	c.rect(b, 0, c.bench, W, c.bench+1, clkBenchHi)
	c.vgrad(b, 0, c.bench+1, W, H, clkBench, clkBench.scale(0.45))
	c.tex(b, 0, c.bench, W, H, 0.15, 14, 1, 4)

	// The tall case clock on the left.
	c.tallX = max(6, W/9)
	tw := max(5, W/16)
	top := max(2, H/12)
	c.rect(b, c.tallX-tw, top+tw*2, c.tallX+tw+1, c.bench+1, clkCase)
	c.rect(b, c.tallX-tw, top+tw*2, c.tallX-tw+1, c.bench+1, clkCaseHi)
	c.disc(b, float64(c.tallX)+0.5, float64(top+tw), float64(tw)+1.5, clkCase)
	c.disc(b, float64(c.tallX)+0.5, float64(top+tw), float64(tw)-0.5, clkFace)
	c.pendY = top + tw*2 + 2
	c.pendLen = float64(c.bench-c.pendY) * 0.75
	c.rect(b, c.tallX-tw+2, c.pendY, c.tallX+tw-1, c.bench-2, clkCase.scale(0.5)) // the glass
	c.clocks[0] = [3]float64{float64(c.tallX) + 0.5, float64(top + tw), float64(tw) - 0.5}
	c.nClock = 1

	// A wall of clocks: round faces of different sizes.
	area := [4]int{c.tallX + tw + 4, top, W - 2, c.bench - max(5, H/5)}
	for i := 0; i < 60 && c.nClock < len(c.clocks); i++ {
		r := float64(max(2, H/14)) * (0.8 + 0.9*unit(i, 1))
		x := float64(area[0]) + r + unit(i, 2)*float64(max(1, area[2]-area[0]-int(2*r)))
		y := float64(area[1]) + r + unit(i, 3)*float64(max(1, area[3]-area[1]-int(2*r)))
		ok := true
		for j := 0; j < c.nClock; j++ {
			o := c.clocks[j]
			if math.Hypot(o[0]-x, (o[1]-y)) < o[2]+r+2 {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		c.clocks[c.nClock] = [3]float64{x, y, r}
		c.nClock++
		c.disc(b, x, y, r+1, clkBrass)
		c.disc(b, x, y, r, clkFace.scale(0.85+0.2*unit(i, 4)))
		for k := 0; k < 4; k++ {
			a := float64(k) * math.Pi / 2
			c.set(b, int(x+math.Cos(a)*(r-0.8)), int(y+math.Sin(a)*(r-0.8)), clkHand.mix(clkFace, 0.4))
		}
	}
	// The cuckoo clock: a little house with a door, on the right.
	cx, cy := W-max(8, W/8), top+2
	for y := 0; y < 4; y++ {
		c.rect(b, cx-y-1, cy+y, cx+y+2, cy+y+1, clkCaseHi)
	}
	c.rect(b, cx-4, cy+4, cx+5, cy+11, clkCase)
	c.rect(b, cx-1, cy+5, cx+2, cy+7, clkHand)
	c.cuckoo = [2]int{cx, cy + 5}

	// Gears on the bench, standing in a frame.
	gr := float64(max(3, H/9))
	gx, gy := float64(W)*0.55, float64(c.bench)-gr-1
	c.gears[0] = [3]float64{gx, gy, gr}
	c.gears[1] = [3]float64{gx + gr*1.85, gy + gr*0.35, gr * 0.65}
	c.gears[2] = [3]float64{gx - gr*1.7, gy + gr*0.5, gr * 0.5}
}

func (c *clockmaker) gear(px []rgb, g [3]float64, ang float64) {
	x, y, r := g[0], g[1], g[2]
	c.disc(px, x, y, r-0.6, clkBrass)
	teeth := max(6, int(r*2.2))
	for k := 0; k < teeth; k++ {
		a := ang + float64(k)*2*math.Pi/float64(teeth)
		c.set(px, int(x+math.Cos(a)*r), int(y+math.Sin(a)*r), clkBrassHi)
	}
	for k := 0; k < 4; k++ { // spokes
		a := ang + float64(k)*math.Pi/2
		c.line(px, x, y, x+math.Cos(a)*(r-1.5), y+math.Sin(a)*(r-1.5), clkBrass.scale(0.6))
	}
	c.disc(px, x, y, 0.9, clkHand)
}

func (c *clockmaker) Render(dst *buffer.Buffer, t time.Duration) {
	if c.prepare(dst) {
		c.build()
	}
	if c.w == 0 || c.h == 0 {
		return
	}
	c.begin()
	px, s, H := c.px, t.Seconds(), c.ph
	kind, in := episode(t, 30, 4, 131)

	c.light(px, float64(c.pw)*0.55, float64(c.bench)-float64(H)/4, float64(max(14, H/2)), clkLamp, 1)

	// Hands on every clock: each keeps its own time, ticking each second.
	for i := 0; i < c.nClock; i++ {
		k := c.clocks[i]
		sec := math.Floor(s) + unit(i, 9)*3600
		if kind == 1 && in < 5 { // every hand spins
			sec += in * in * 300
		}
		ma := sec/3600*2*math.Pi - math.Pi/2
		ha := sec/43200*2*math.Pi - math.Pi/2
		c.line(px, k[0], k[1], k[0]+math.Cos(ma)*(k[2]-1), k[1]+math.Sin(ma)*(k[2]-1), clkHand)
		c.line(px, k[0], k[1], k[0]+math.Cos(ha)*(k[2]*0.55), k[1]+math.Sin(ha)*(k[2]*0.55), clkHand)
	}

	// The pendulum: one swing a second, drawn at a few positions.
	pa := quantize(0.5+0.5*math.Sin(s*math.Pi), 6)*2 - 1
	a := pa * 0.22
	bx := float64(c.tallX) + 0.5 + math.Sin(a)*c.pendLen
	by := float64(c.pendY) + math.Cos(a)*c.pendLen
	c.line(px, float64(c.tallX)+0.5, float64(c.pendY), bx, by, clkBrass.scale(0.7))
	c.disc(px, bx, by, 1.6, clkBrassHi)

	// The gears turn, meshed: the small ones faster, the other way.
	step := math.Floor(s*4) / 4 // a quarter-second tick
	slip := 0.0
	if kind == 2 && in > 5 && in < 5.5 {
		slip = 0.3
	}
	g := c.gears
	c.gear(px, g[0], step*0.3+slip)
	c.gear(px, g[1], -step*0.3*g[0][2]/g[1][2])
	c.gear(px, g[2], -step*0.3*g[0][2]/g[2][2])

	if kind == 0 && in > 6 && in < 10 { // the cuckoo
		out := int(math.Min(1, (in-6)*3) * 3)
		x, y := c.cuckoo[0], c.cuckoo[1]
		c.rect(px, x-1, y, x+2, y+2, clkBird)
		c.set(px, x, y+2+out-3, clkBird)
		c.glyph(c.gl, x, y+out*2-6, '◂', clkBeak)
	}
	c.compose(dst)
}

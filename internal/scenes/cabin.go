package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	cabPlank    = rgb{28, 17, 10}
	cabPlankDk  = rgb{16, 10, 6}
	cabBeam     = rgb{20, 12, 7}
	cabBrass    = rgb{40, 29, 12}
	cabBrassHi  = rgb{50, 38, 16}
	cabSkyTop   = rgb{4, 7, 14}
	cabSkyLow   = rgb{10, 16, 26}
	cabSea      = rgb{6, 14, 22}
	cabSeaHi    = rgb{14, 26, 38}
	cabMoon     = rgb{60, 62, 56}
	cabGlint    = rgb{110, 116, 110}
	cabLantern  = rgb{40, 26, 10}
	cabFlame    = rgb{210, 150, 60}
	cabRope     = rgb{30, 24, 16}
	cabChart    = rgb{30, 27, 20}
	cabLight    = rgb{30, 18, 6}
	cabFlash    = rgb{40, 44, 54}
	cabShipLite = rgb{170, 140, 60}
)

// Cabin is a ship's cabin at night: plank walls, a round brass porthole
// looking out on a moonlit sea that rolls with the ship, a lantern
// swinging from the beam, and a chart pinned to the wall. Now and then
// lightning flickers far off, a ship's light passes on the horizon, or
// spray runs down the glass.
func Cabin() compose.Backdrop { return &cabin{} }

type cabin struct {
	pix
	pcx, pcy, pr float64 // the porthole
	beamY        int
	lanternX     int
	ropeLen      int
}

func (c *cabin) Interval() time.Duration { return time.Second / 10 }

func (c *cabin) build() {
	b, W, H := c.base, c.pw, c.ph
	// Planks: horizontal boards with dark seams and the odd nail.
	ph := max(3, H/12)
	for y := 0; y < H; y++ {
		row := y / ph
		c.rect(b, 0, y, W, y+1, cabPlank.scale(0.75+0.35*unit(row, 1)))
		if y%ph == 0 {
			c.rect(b, 0, y, W, y+1, cabPlankDk)
		}
	}
	c.tex(b, 0, 0, W, H, 0.18, 20, 1, 4)
	for row := 0; row*ph < H; row++ {
		for x := int(unit(row, 2) * 30); x < W; x += 30 + int(hash(row, x)%20) {
			c.set(b, x, row*ph+ph/2, cabPlankDk)
		}
	}
	// A beam across the top.
	c.beamY = max(2, H/10)
	c.rect(b, 0, 0, W, c.beamY, cabBeam)
	c.rect(b, 0, c.beamY-1, W, c.beamY, cabPlankDk)

	// The porthole, right of centre.
	c.pr = math.Max(4, math.Min(float64(W)/7, float64(H)/3.2))
	c.pcx, c.pcy = float64(W)*0.64, float64(H)*0.45
	c.disc(b, c.pcx, c.pcy, c.pr+2.5, cabBrass)
	c.ring(b, c.pcx, c.pcy, c.pr+1.6, c.pr+1.6, 1, cabBrassHi)
	for i := 0; i < 8; i++ { // bolts
		a := float64(i) * math.Pi / 4
		c.set(b, int(c.pcx+math.Cos(a)*(c.pr+1.8)), int(c.pcy+math.Sin(a)*(c.pr+1.8)), cabPlankDk)
	}
	// A chart pinned on the left.
	cw, chh := max(8, W/6), max(6, H/4)
	cx0, cy0 := max(2, W/10), c.beamY+max(3, H/8)
	c.rect(b, cx0, cy0, cx0+cw, cy0+chh, cabChart)
	for i := 0; i < cw*2; i++ { // a coast drawn on it
		x := cx0 + 1 + i/2
		y := cy0 + chh/2 + int(math.Sin(float64(i)/3)*float64(chh)/5+math.Sin(float64(i)/1.3))
		c.set(b, x, y, cabChart.scale(0.6))
	}
	c.set(b, cx0+1, cy0+1, cabBrass)
	c.set(b, cx0+cw-2, cy0+1, cabBrass)
	// The lantern hangs from the beam, left of the porthole.
	c.lanternX = W * 2 / 5
	c.ropeLen = max(4, H/4)
}

func (c *cabin) Render(dst *buffer.Buffer, t time.Duration) {
	if c.prepare(dst) {
		c.build()
	}
	if c.w == 0 || c.h == 0 {
		return
	}
	c.begin()
	px, s, H := c.px, t.Seconds(), c.ph
	kind, in := episode(t, 30, 4, 121)

	// The ship rolls: the horizon tilts and rises, a step at a time.
	roll := quantize(0.5+0.5*math.Sin(s*0.45), 6)*2 - 1
	tilt := roll * 0.18
	rise := roll * c.pr * 0.15
	flash := 0.0
	if kind == 1 && in < 6 && (in < 0.3 || (in > 0.6 && in < 0.8) || (in > 3 && in < 3.2)) {
		flash = 1
	}
	r := c.pr
	for y := int(c.pcy - r); y <= int(c.pcy+r); y++ {
		for x := int(c.pcx - r); x <= int(c.pcx+r); x++ {
			dx, dy := float64(x)+0.5-c.pcx, float64(y)+0.5-c.pcy
			if dx*dx+dy*dy > r*r {
				continue
			}
			hz := c.pcy + rise + dx*tilt
			var col rgb
			if float64(y) < hz {
				col = cabSkyTop.mix(cabSkyLow, clamp01((float64(y)-(c.pcy-r))/(hz-(c.pcy-r)+1)))
				col = col.mix(cabFlash, flash*0.6)
			} else {
				d := float64(y) - hz
				wave := noise(float64(x)/3+s*0.4, d/1.5-s*0.2, 9)
				col = cabSea
				if quantize(wave, 3) > 0.6 {
					col = cabSeaHi
				}
			}
			c.set(px, x, y, col)
		}
	}
	// The moon, and its path on the water.
	mx, my := c.pcx-r*0.4, c.pcy+rise-r*0.45-c.pr*0.4*tilt
	c.disc(px, mx, my, math.Max(1.2, r*0.16), cabMoon)
	for d := 1.0; d < r; d += 1.5 {
		y := c.pcy + rise + (mx-c.pcx)*tilt + d
		x := mx + math.Sin(s*1.3+d)*d*0.25
		dx, dy := x-c.pcx, y-c.pcy
		if dx*dx+dy*dy < (r-1)*(r-1) && hash(int(d), int(s*3))%3 != 0 {
			c.set(px, int(x), int(y), cabSeaHi.mix(cabMoon, 0.5))
		}
	}
	if kind == 2 && in < 20 { // a ship's light on the horizon
		x := c.pcx - r + in/20*2*r
		y := c.pcy + rise + (x-c.pcx)*tilt - 1
		if dx, dy := x-c.pcx, y-c.pcy; dx*dx+dy*dy < (r-1)*(r-1) {
			c.glyph(c.gl, int(x), int(y), '·', cabShipLite)
		}
	}
	if kind == 3 && in < 10 { // spray runs down the glass
		for i := 0; i < 5; i++ {
			x := c.pcx - r*0.6 + float64(i)*r*0.3
			y := c.pcy - r*0.7 + math.Mod(in*3+float64(i)*2, r*1.4)
			c.glyph(c.gl, int(x), int(y), '╎', cabSeaHi.scale(2))
		}
	}

	// The lantern swings on its rope, against the roll.
	ang := -roll * 0.35
	lx := float64(c.lanternX) + math.Sin(ang)*float64(c.ropeLen)
	ly := float64(c.beamY) + math.Cos(ang)*float64(c.ropeLen)
	c.line(px, float64(c.lanternX), float64(c.beamY), lx, ly, cabRope)
	c.light(px, lx+0.5, ly+3, float64(max(14, H*2/3)), cabLight, glow(t, 5))
	c.rect(px, int(lx)-2, int(ly), int(lx)+3, int(ly)+1, cabBrass)
	c.rect(px, int(lx)-2, int(ly)+1, int(lx)+3, int(ly)+5, cabLantern)
	c.rect(px, int(lx)-2, int(ly)+5, int(lx)+3, int(ly)+6, cabBrass)
	c.glyph(c.gl, int(lx), int(ly)+3, '▴', cabFlame.scale(flicker(t, 5, 0.75)))
	c.compose(dst)
}

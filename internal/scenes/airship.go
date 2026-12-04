package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	airSkyTop  = rgb{5, 6, 12}
	airSkyLow  = rgb{12, 14, 24}
	airMoon    = rgb{46, 48, 52}
	airBag     = rgb{16, 13, 12}
	airBagHi   = rgb{24, 20, 17}
	airBagSeam = rgb{10, 8, 8}
	airCloud   = rgb{20, 22, 32}
	airCloudHi = rgb{28, 30, 40}
	airRope    = rgb{22, 18, 14}
	airBrass   = rgb{40, 30, 12}
	airBrassHi = rgb{58, 44, 18}
	airDeck    = rgb{16, 11, 8}
	airDeckLo  = rgb{11, 8, 6}
	airRail    = rgb{24, 16, 10}
	airFlame   = rgb{210, 140, 50}
	airGlow    = rgb{22, 13, 4}
	airShip    = rgb{4, 4, 8}
	airLightR  = rgb{170, 50, 40}
	airLightG  = rgb{60, 160, 80}
	airCity    = rgb{150, 110, 50}
	airSignal  = rgb{190, 170, 120}
)

// airCode is the signal lamp's pattern, a third of a second a step.
var airCode = [12]int{1, 0, 1, 0, 0, 1, 1, 1, 0, 1, 0, 0}

var airShipRows = []string{
	"..##########..",
	".############.",
	"##############",
	".############.",
	"....######....",
	".....####.....",
}

// Airship is the deck of an airship above the clouds at night: the great
// gasbag overhead, ropes running down to the rail, a brass propeller
// turning on its strut, a lantern swinging from the rigging, and clouds
// sliding past below in the moonlight. Now and then another airship's
// lights pass in the distance, the clouds part on a city's lights far
// below, or a signal lamp blinks from somewhere in the dark.
func Airship() compose.Backdrop { return &airship{} }

type airship struct {
	pix
	bagLow, cloudTop, rail, deck int
	prop                         [3]float64 // centre and radius
	hook                         [2]float64 // where the lantern hangs from
	n                            int
}

func (a *airship) Interval() time.Duration { return time.Second / 10 }

func (a *airship) build() {
	b, W, H := a.base, a.pw, a.ph
	a.n = a.scaleN()
	a.vgrad(b, 0, 0, W, H, airSkyTop, airSkyLow)
	a.disc(b, float64(W)*0.2, float64(H)*0.32, math.Max(2, float64(H)/20), airMoon)

	// The gasbag: the underside of a huge ellipse across the top, with seams.
	a.bagLow = H * 24 / 100
	cx, ry := float64(W)/2, float64(a.bagLow)
	rx := float64(W) * 0.75
	for y := 0; y < a.bagLow; y++ {
		dy := (float64(y) + float64(H)*0.1) / (ry + float64(H)*0.1)
		hw := rx * math.Sqrt(math.Max(0, 1-dy*dy*dy*dy))
		c := airBag
		if y > a.bagLow-3 {
			c = airBagHi // the moon catching its lower curve
		}
		a.rect(b, int(cx-hw), y, int(cx+hw), y+1, c)
	}
	for i := -6; i <= 6; i++ { // seams running round it
		x0 := cx + float64(i)*float64(W)/10
		a.line(b, x0, 0, x0+float64(i)*2, float64(a.bagLow-1), airBagSeam)
	}

	// The rail and the deck.
	a.cloudTop = H * 50 / 100
	a.rail = H * 70 / 100
	a.deck = a.rail + max(3, H/14)
	a.rect(b, 0, a.rail, W, a.rail+2, airRail)
	a.rect(b, 0, a.rail, W, a.rail+1, airBrass)
	for x := 2; x < W; x += max(5, W/14) {
		a.rect(b, x, a.rail, x+1, a.deck, airRail)
	}
	a.rect(b, 0, a.deck, W, H, airDeck)
	for y := a.deck + 2; y < H; y += 3 {
		a.rect(b, 0, y, W, y+1, airDeckLo)
	}
	for x := 0; x < W; x += max(8, W/10) { // plank ends, in perspective
		a.line(b, float64(W)/2+(float64(x)-float64(W)/2)*0.6, float64(a.deck), float64(x), float64(H), airDeckLo)
	}

	// The propeller's strut, from the right.
	a.prop = [3]float64{float64(W) * 0.86, float64(H) * 0.4, math.Max(4, float64(H)/7)}
	a.line(b, float64(W), float64(a.bagLow+3), a.prop[0], a.prop[1], airBrass)
	a.line(b, float64(W), float64(a.bagLow+4), a.prop[0], a.prop[1]+1, airBrass.scale(0.7))
	a.disc(b, a.prop[0]+2, a.prop[1], 2, airBrassHi) // the engine housing
	a.hook = [2]float64{float64(W) * 0.38, float64(a.bagLow + 1)}
}

func (a *airship) Render(dst *buffer.Buffer, t time.Duration) {
	if a.prepare(dst) {
		a.build()
	}
	if a.w == 0 || a.h == 0 {
		return
	}
	a.begin()
	px, s, W, H := a.px, t.Seconds(), a.pw, a.ph
	kind, in := episode(t, 30, 4, 460)

	// Stars between the bag and the clouds.
	for i := 0; i < W/8; i++ {
		x := int(unit(i, 461) * float64(W))
		y := a.bagLow + 2 + int(unit(i, 462)*float64(a.cloudTop-a.bagLow-4))
		if a.get(a.base, x, y).r < 20 && hash(i+int(s), 463)%7 != 0 {
			a.glyph(a.gl, x, y, '·', airMoon.scale(1.4))
		}
	}

	// Clouds below, sliding past toward the stern, with a gap on the city
	// when they part.
	shift := math.Floor(s * 2)
	part := 0.0
	if kind == 1 && in > 3 && in < 25 {
		part = quantize(math.Min(1, math.Min(in-3, 25-in)/4), 4)
	}
	gx := float64(W) * 0.55
	for y := a.cloudTop; y < a.rail; y++ {
		for x := 0; x < W; x++ {
			n := noise((float64(x)+shift)/20, float64(y)/5, 464)
			n += (float64(y-a.cloudTop)/float64(a.rail-a.cloudTop))*0.3 - 0.05
			if part > 0 {
				d := math.Abs(float64(x)-gx) / (float64(W) * 0.18)
				n -= part * math.Max(0, 1-d) * 0.8
			}
			if n < 0.45 {
				continue
			}
			c := airCloud
			if n > 0.62 {
				c = airCloudHi
			}
			a.set(px, x, y, c)
		}
	}
	if part > 0.5 { // the city's lights, far below in the gap
		for i := 0; i < 12; i++ {
			x := int(gx + (unit(i, 465)-0.5)*float64(W)*0.18)
			y := a.cloudTop + 2 + int(unit(i, 466)*float64(a.rail-a.cloudTop-3))
			if a.get(px, x, y) == a.get(a.base, x, y) {
				a.glyph(a.gl, x, y, '·', airCity.scale(0.6+0.4*unit(i, 467)))
			}
		}
	}

	// Ropes from the bag down to the rail, in front of the clouds.
	cx := float64(W) / 2
	for i := 0; i < 7; i++ {
		x0 := cx + (float64(i)-3)*float64(W)/9
		x1 := cx + (float64(i)-3)*float64(W)/6.5
		a.line(px, x0, float64(a.bagLow-1), x1, float64(a.rail), airRope)
	}

	// The propeller: two blades turning, in four positions.
	p := a.prop
	ang := float64(int(s*12)%4) * math.Pi / 4
	for k := 0; k < 2; k++ {
		an := ang + float64(k)*math.Pi
		a.line(px, p[0], p[1], p[0]+math.Cos(an)*p[2]*0.4, p[1]+math.Sin(an)*p[2], airBrassHi)
	}
	a.disc(px, p[0], p[1], 1, airBrass)

	// The lantern, swinging from the rigging.
	sw := math.Round(math.Sin(s*1.3)*4) / 4 * 0.3
	l := float64(H) / 5
	lx := a.hook[0] + math.Sin(sw)*l
	ly := a.hook[1] + math.Cos(sw)*l
	a.line(px, a.hook[0], a.hook[1], lx, ly, airRope)
	a.rect(px, int(lx)-1, int(ly), int(lx)+2, int(ly)+3, airBrass)
	a.light(px, math.Round(lx), ly+1, float64(H)/4, airGlow, glow(t, 468))
	a.glyph(a.gl, int(math.Round(lx)), int(ly)+1, '▴', airFlame.scale(flicker(t, 469, 0.7)))

	switch kind {
	case 0: // another airship passes in the distance
		if in > 2 && in < 26 {
			q := (in - 2) / 24
			x := int(lerp(float64(W)+4, -16, q))
			y := a.bagLow + (a.cloudTop-a.bagLow)/3
			a.sprite(px, x, y, airShipRows, map[byte]rgb{'#': airShip}, false)
			a.glyph(a.gl, x, y+3, '·', airLightR)
			a.glyph(a.gl, x+13, y+3, '·', airLightG)
			if int(in*2)%2 == 0 {
				a.glyph(a.gl, x+7, y+5, '·', airFlame)
			}
		}
	case 2: // a signal lamp blinks from far off: long and short flashes
		if in > 3 && in < 24 {
			i := int((in - 3) * 3)
			if airCode[i%len(airCode)] > 0 {
				a.glyph(a.gl, W*70/100, a.cloudTop-2, '•', airSignal)
			}
		}
	}
	a.compose(dst)
}

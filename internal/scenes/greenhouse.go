package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	grnSkyTop  = rgb{12, 10, 22}
	grnSkyLow  = rgb{26, 16, 24}
	grnMist    = rgb{24, 26, 30}
	grnIron    = rgb{16, 20, 18}
	grnIronHi  = rgb{26, 32, 28}
	grnPath    = rgb{18, 15, 12}
	grnSoil    = rgb{12, 9, 7}
	grnLeaf    = rgb{10, 24, 12}
	grnLeafHi  = rgb{18, 36, 18}
	grnLeafLo  = rgb{6, 14, 8}
	grnPot     = rgb{40, 18, 10}
	grnPotHi   = rgb{54, 26, 14}
	grnTable   = rgb{22, 16, 10}
	grnOrchid  = rgb{56, 30, 50}
	grnBloom   = rgb{46, 42, 40}
	grnBloomC  = rgb{90, 74, 40}
	grnLamp    = rgb{190, 145, 72}
	grnGlow    = rgb{22, 15, 6}
	grnDrop    = rgb{44, 52, 60}
	grnMoth    = rgb{70, 64, 54}
	grnToad    = rgb{20, 22, 10}
	grnToadEye = rgb{54, 50, 20}
	grnCan     = rgb{24, 30, 28}
	grnRain    = rgb{50, 58, 70}
)

var grnToadRows = [2][]string{
	{".e.e..", "######", "#######", "#.#..#."},
	{".e.e..", "######.", "#.###.#", "#.....#"},
}

// Greenhouse is a Victorian glasshouse at dusk: an iron frame with arched
// ribs and misted panes, palms and ferns in big pots, a table of orchids, a
// watering can on the path, and one lamp hanging from the ridge. Drops run
// down the panes, the leaves sway a little and moths circle the lamp. Now
// and then a night-blooming flower slowly opens, a toad hops across the
// path, or rain comes and patters on the glass roof.
func Greenhouse() compose.Backdrop { return &greenhouse{} }

type greenhouse struct {
	pix
	floor int
	lamp  [2]int
	bloom [2]int
	fern  [2][3]int // x, base y, size
	n     int
}

func (g *greenhouse) Interval() time.Duration { return time.Second / 10 }

func (g *greenhouse) build() {
	b, W, H := g.base, g.pw, g.ph
	g.n = g.scaleN()
	g.floor = H * 76 / 100

	// Dusk through the glass, misted lower down.
	g.vgrad(b, 0, 0, W, g.floor, grnSkyTop, grnSkyLow)
	for y := g.floor / 2; y < g.floor; y++ {
		f := float64(y-g.floor/2) / float64(g.floor/2)
		for x := 0; x < W; x++ {
			g.blend(b, x, y, grnMist, f*0.5)
		}
	}
	// The iron frame: an arched roof and upright glazing bars.
	cx := float64(W) / 2
	for x := 0; x < W; x++ {
		f := (float64(x) - cx) / cx
		y := float64(H)*0.06 + f*f*float64(H)*0.16
		g.rect(b, x, int(y), x+1, int(y)+1, grnIronHi)
	}
	for x := 0; x < W; x += max(5, W/16) {
		f := (float64(x) - cx) / cx
		top := float64(H)*0.06 + f*f*float64(H)*0.16
		g.rect(b, x, int(top), x+1, g.floor, grnIron)
	}
	for _, f := range []float64{0.4, 0.62} {
		y := int(float64(g.floor) * f)
		g.rect(b, 0, y, W, y+1, grnIron)
	}

	// The path and beds.
	g.rect(b, 0, g.floor, W, H, grnSoil)
	for y := g.floor; y < H; y++ {
		f := float64(y-g.floor) / float64(H-g.floor)
		w := float64(W) * (0.1 + 0.25*f)
		g.rect(b, int(cx-w), y, int(cx+w), y+1, grnPath)
	}

	// Beds of leafy plants along the back, behind everything else.
	for x := 0; x < W; x++ {
		h := float64(H) * (0.06 + 0.12*noise(float64(x)/7, 0, 651))
		for y := g.floor - int(h); y < g.floor; y++ {
			n := noise(float64(x)/2.5, float64(y)/2.5, 652)
			if n < 0.35 {
				continue
			}
			c := grnLeafLo
			if n > 0.6 {
				c = grnLeaf
			}
			if n > 0.78 {
				c = grnLeafHi
			}
			g.set(b, x, y, c)
		}
	}

	// A palm in a big pot, left: a trunk and drooping fronds.
	px0, py0 := W*16/100, g.floor+2
	g.rect(b, px0-5, py0-6, px0+6, py0+2, grnPot)
	g.rect(b, px0-5, py0-6, px0+6, py0-5, grnPotHi)
	g.rect(b, px0, H*30/100, px0+2, py0-6, grnTable)
	for k := 0; k < 7; k++ {
		a := -math.Pi/2 + (float64(k)-3)*0.45
		l := float64(H) * (0.18 + 0.05*unit(k, 650))
		for i := 0.0; i < l; i++ {
			fx := float64(px0) + math.Cos(a)*i
			fy := float64(H)*0.3 + math.Sin(a)*i*0.5 + i*i/l*0.6
			c := grnLeaf
			if int(i)%3 == 0 {
				c = grnLeafHi
			}
			g.set(b, int(fx), int(fy), c)
			g.set(b, int(fx), int(fy)+1, grnLeafLo)
		}
	}

	// The orchid table, right, with pots.
	tx0, tx1 := W*60/100, W*90/100
	ty := g.floor - H/10
	g.rect(b, tx0, ty, tx1, ty+2, grnTable)
	g.rect(b, tx0+1, ty+2, tx0+2, g.floor+3, grnTable)
	g.rect(b, tx1-2, ty+2, tx1-1, g.floor+3, grnTable)
	for i, x := 0, tx0+3; x < tx1-4; i, x = i+1, x+7 {
		g.rect(b, x, ty-3, x+4, ty, grnPot)
		g.line(b, float64(x+2), float64(ty-3), float64(x+1+i%3), float64(ty-9), grnLeaf)
		g.line(b, float64(x+2), float64(ty-3), float64(x+4), float64(ty-6), grnLeafHi)
		if i%2 == 0 {
			g.set(b, x+1+i%3, ty-10, grnOrchid)
			g.set(b, x+2+i%3, ty-10, grnOrchid)
		}
		if i == 1 {
			g.bloom = [2]int{x + 2, ty - 12} // the night bloom's bud
			g.line(b, float64(x+2), float64(ty-3), float64(x+2), float64(ty-11), grnLeafHi)
		}
	}
	// Ferns, swaying (drawn each frame), and the watering can on the path.
	g.fern[0] = [3]int{W * 32 / 100, g.floor + 3, H / 6}
	g.fern[1] = [3]int{W * 94 / 100, g.floor + 4, H / 5}
	cw := W * 44 / 100
	g.rect(b, cw, H-6, cw+5, H-2, grnCan)
	g.line(b, float64(cw+5), float64(H-5), float64(cw+8), float64(H-8), grnCan)
	g.lamp = [2]int{W / 2, H * 24 / 100}
	g.line(b, cx, float64(H)*0.06, cx, float64(g.lamp[1]-1), grnIron)
}

func (g *greenhouse) Render(dst *buffer.Buffer, t time.Duration) {
	if g.prepare(dst) {
		g.build()
	}
	if g.w == 0 || g.h == 0 {
		return
	}
	g.begin()
	px, s, W, H := g.px, t.Seconds(), g.pw, g.ph
	kind, in := episode(t, 30, 4, 660)

	// The lamp.
	l := g.lamp
	g.light(px, float64(l[0]), float64(l[1]), float64(W)/3, grnGlow, glow(t, 661))
	g.glyph(g.gl, l[0], l[1], '•', grnLamp.scale(flicker(t, 662, 0.9)))

	// Drops running down the panes: more, and rain on the roof, when it
	// rains.
	raining := kind == 2 && in > 3 && in < 26
	nd := W / 10
	if raining {
		nd = W / 3
	}
	q := math.Floor(s*4) / 4
	for i := 0; i < nd; i++ {
		x := int(unit(i, 663) * float64(W))
		sp := 1 + unit(i, 664)*3
		if raining {
			sp *= 3
		}
		y := int(math.Mod(unit(i, 665)*float64(g.floor)+q*sp, float64(g.floor)))
		g.set(px, x, y, grnDrop)
		if raining && i%4 == 0 {
			roof := float64(H)*0.06 + math.Pow((float64(x)-float64(W)/2)/(float64(W)/2), 2)*float64(H)*0.16
			if hash(i+int(s*6), 666)%3 == 0 {
				g.glyph(g.gl, x, int(roof)-1, '\'', grnRain)
			}
		}
	}

	// Ferns swaying gently: a fan of fronds, the tips shifting a pixel.
	sway := math.Round(math.Sin(s*0.8)*1.2) / 1
	for i, f := range g.fern {
		for k := 0; k < 6; k++ {
			a := -math.Pi + float64(k)/5*math.Pi
			l := float64(f[2]) * (0.7 + 0.3*unit(k+i*6, 667))
			for j := 0.0; j < l; j++ {
				t := j / l
				fx := float64(f[0]) + math.Cos(a)*j*0.8 + sway*t*t
				fy := float64(f[1]) + math.Sin(a)*j*0.6 + t*t*l*0.35
				c := grnLeaf
				if int(j)%2 == 0 {
					c = grnLeafHi
				}
				g.set(px, int(fx), int(fy), c)
			}
		}
	}

	// The night bloom: a bud, opening when it is its time.
	bl := g.bloom
	open := 0.0
	if kind == 0 && in > 3 {
		open = quantize(math.Min(1, (in-3)/18), 5)
	}
	r := 0.6 + open*3
	for k := 0; k < 6; k++ {
		a := float64(k)/6*2*math.Pi - math.Pi/2
		for d := 0.0; d < r; d += 0.6 {
			g.set(px, bl[0]+int(math.Round(math.Cos(a)*d)), bl[1]+int(math.Round(math.Sin(a)*d*0.8)), grnBloom.scale(0.5+0.5*open))
		}
	}
	if open > 0.6 {
		g.glyph(g.gl, bl[0], bl[1], '·', grnBloomC)
	}

	// Moths circling the lamp.
	for i := 0; i < 3; i++ {
		a := q*1.6 + float64(i)*2.1
		rr := float64(H)/12 + float64(i)*2
		x := float64(l[0]) + math.Cos(a)*rr*1.5
		y := float64(l[1]) + math.Sin(a)*rr*0.7
		g.glyph(g.gl, int(x), int(y), '·', grnMoth)
	}

	if kind == 1 && in > 4 && in < 18 { // a toad hops across the path
		hops := (in - 4) / 14 * 6
		h := hops - math.Floor(hops)
		x := lerp(-6, float64(W)+2, (in-4)/14)
		y := float64(H) - float64(5*g.n) - math.Sin(h*math.Pi)*float64(H)/14
		fr := 0
		if h > 0.15 && h < 0.85 {
			fr = 1
		}
		g.spriteN(px, int(x), int(y), grnToadRows[fr], map[byte]rgb{'#': grnToad, 'e': grnToadEye}, false, g.n)
	}
	g.compose(dst)
}

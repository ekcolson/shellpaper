package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	teaWall    = rgb{20, 12, 9}
	teaWallLo  = rgb{14, 9, 7}
	teaShelf   = rgb{30, 18, 10}
	teaCounter = rgb{30, 17, 9}
	teaCountHi = rgb{44, 26, 13}
	teaCountLo = rgb{18, 10, 6}
	teaGlassA  = rgb{12, 16, 24}
	teaGlassB  = rgb{6, 9, 15}
	teaFrame   = rgb{26, 16, 10}
	teaStreet  = rgb{60, 44, 18}
	teaRain    = rgb{36, 44, 56}
	teaKettle  = rgb{36, 34, 34}
	teaKettHi  = rgb{56, 54, 52}
	teaStove   = rgb{14, 12, 12}
	teaEmber   = rgb{180, 70, 20}
	teaSteam   = rgb{44, 40, 36}
	teaCat     = rgb{10, 8, 8}
	teaCatHi   = rgb{24, 18, 14}
	teaCatEye  = rgb{120, 140, 50}
	teaLamp    = rgb{210, 150, 70}
	teaGlow    = rgb{26, 15, 5}
	teaUmbr    = rgb{5, 6, 9}
)

var teaJars = [5]rgb{{44, 26, 12}, {20, 32, 16}, {40, 16, 14}, {32, 28, 14}, {22, 24, 30}}

var teaCatLoaf = [2][]string{ // asleep, breathing in and out
	{"........##.", ".######.###", "##########.", "#########..", ".########.."},
	{"...........", ".######.##.", "#########.#", "#########..", ".########.."},
}

var teaCatWalk = [2][]string{
	{"#.......##", ".#######e#", ".#######..", ".#.#..#.#."},
	{"#.......##", ".#######e#", ".#######..", "#..#.#..#."},
}

var teaCatStretch = []string{"#.......", ".#....##", ".#####e#", "########", "#.....#."}

// Teashop is a small tea shop after closing on a rainy night: shelves of
// tea jars, a lamp hanging low, a kettle on a little stove at the end of
// the counter, a cat asleep on the counter, and rain running down the
// window with the lit street beyond. Now and then the kettle whistles and
// puffs, the cat wakes, stretches and walks along the counter, or an
// umbrella passes outside.
func Teashop() compose.Backdrop { return &teashop{} }

type teashop struct {
	pix
	counter int
	window  [4]int
	kettle  [2]int
	cat     [2]int
	lamp    [2]int
	n       int
}

func (c *teashop) Interval() time.Duration { return time.Second / 10 }

func (c *teashop) build() {
	b, W, H := c.base, c.pw, c.ph
	c.n = c.scaleN()
	c.counter = H * 64 / 100
	c.vgrad(b, 0, 0, W, c.counter, teaWallLo, teaWall)
	for x := 0; x < W; x += 4 { // beadboard
		c.rect(b, x, H/3, x+1, c.counter, teaWallLo)
	}
	c.rect(b, 0, H/3, W, H/3+1, teaShelf)

	// The window, right: night street through rain-streaked glass.
	wx0, wx1 := W*60/100, W*94/100
	wy0, wy1 := H*8/100, c.counter-2
	c.window = [4]int{wx0, wy0, wx1, wy1}
	c.vgrad(b, wx0, wy0, wx1, wy1, teaGlassA, teaGlassB)
	for i := 0; i < 5; i++ { // blurred lights of the street beyond
		x := float64(wx0) + unit(i, 560)*float64(wx1-wx0)
		y := float64(wy0) + (0.5+0.4*unit(i, 561))*float64(wy1-wy0)
		c.light(b, x, y, float64(H)/10, teaStreet.scale(0.4), 0.8)
	}
	c.rect(b, wx0-2, wy0-2, wx1+2, wy0, teaFrame)
	c.rect(b, wx0-2, wy1, wx1+2, wy1+2, teaFrame)
	c.rect(b, wx0-2, wy0, wx0, wy1, teaFrame)
	c.rect(b, wx1, wy0, wx1+2, wy1, teaFrame)
	c.rect(b, (wx0+wx1)/2, wy0, (wx0+wx1)/2+1, wy1, teaFrame)
	c.rect(b, wx0, (wy0+wy1)/2, wx1, (wy0+wy1)/2+1, teaFrame)

	// Shelves of jars, left.
	for row := 0; row < 3; row++ {
		y := H*10/100 + row*(H/8)
		c.rect(b, W*4/100, y, W*54/100, y+1, teaShelf)
		for x := W*5/100 + 1; x < W*53/100; {
			jw := 3 + int(hash(x, 562+row)%3)
			jh := 3 + int(hash(x, 563+row)%3)
			col := teaJars[hash(x, 564+row)%5]
			c.rect(b, x, y-jh, x+jw, y, col)
			c.rect(b, x, y-jh, x+jw, y-jh+1, col.scale(0.6)) // the lid
			c.set(b, x, y-jh+1, col.scale(1.4))              // a glint
			x += jw + 1 + int(hash(x, 565)%2)
		}
	}

	// The counter.
	c.rect(b, 0, c.counter, W, H, teaCounter)
	c.rect(b, 0, c.counter, W, c.counter+1, teaCountHi)
	c.rect(b, 0, c.counter+3, W, c.counter+4, teaCountLo)
	for x := 6; x < W; x += max(10, W/8) {
		c.rect(b, x, c.counter+4, x+1, H, teaCountLo)
	}

	// The little stove and the kettle on it, left on the counter.
	sx := W * 12 / 100
	c.rect(b, sx-5, c.counter-4, sx+6, c.counter, teaStove)
	c.kettle = [2]int{sx, c.counter - 4}
	kw, kh := 4*c.n, 4*c.n
	c.ellipse(b, float64(sx), float64(c.counter-4-kh/2), float64(kw), float64(kh)/2+0.5, teaKettle)
	c.rect(b, sx-kw/2, c.counter-4-kh-1, sx+kw/2, c.counter-4-kh, teaKettHi) // lid
	c.line(b, float64(sx+kw), float64(c.counter-5-kh/2), float64(sx+kw+3), float64(c.counter-6-kh), teaKettle)
	c.line(b, float64(sx-kw+1), float64(c.counter-4-kh), float64(sx-kw/2), float64(c.counter-5-kh-2), teaKettHi)

	c.cat = [2]int{W * 38 / 100, c.counter - 5*c.n}
	c.lamp = [2]int{W * 57 / 100, H * 30 / 100}
	c.line(b, float64(c.lamp[0]), 0, float64(c.lamp[0]), float64(c.lamp[1]-2), teaShelf)
	c.rect(b, c.lamp[0]-3, c.lamp[1]-2, c.lamp[0]+4, c.lamp[1], teaCountHi)
}

func (c *teashop) Render(dst *buffer.Buffer, t time.Duration) {
	if c.prepare(dst) {
		c.build()
	}
	if c.w == 0 || c.h == 0 {
		return
	}
	c.begin()
	px, s, W, H := c.px, t.Seconds(), c.pw, c.ph
	kind, in := episode(t, 30, 4, 570)

	// The lamp.
	c.light(px, float64(c.lamp[0]), float64(c.lamp[1]), float64(W)/3, teaGlow, glow(t, 571))
	c.glyph(c.gl, c.lamp[0], c.lamp[1], '•', teaLamp.scale(flicker(t, 572, 0.9)))

	// Rain running down the glass: drops that slide, pause, slide.
	w := c.window
	for i := 0; i < (w[2]-w[0])/2; i++ {
		x := w[0] + int(unit(i, 573)*float64(w[2]-w[0]))
		sp := 0.3 + unit(i, 574)
		y := w[1] + int(math.Mod(unit(i, 575)*50+math.Floor(s*4)/4*sp*8, float64(w[3]-w[1])))
		c.set(px, x, y, teaRain)
		c.set(px, x, y-1, teaRain.scale(0.6))
	}

	// An umbrella passing outside.
	if kind == 2 && in > 4 && in < 18 {
		p := (in - 4) / 14
		ux := lerp(float64(w[0]-10), float64(w[2]+10), p)
		uy := float64(w[3]) - float64(H)/7
		bob := math.Round(math.Sin(in*5)) * 0.5
		for y := 0; y < 4*c.n; y++ {
			hw := float64(6*c.n) * math.Sqrt(1-math.Pow(float64(4*c.n-y)/float64(4*c.n+1), 2))
			for x := int(ux - hw); x <= int(ux+hw); x++ {
				if x > w[0] && x < w[2] {
					c.set(px, x, int(uy+bob)+y, teaUmbr)
				}
			}
		}
		for y := int(uy) + 4*c.n; y < w[3]; y++ {
			if int(ux) > w[0] && int(ux) < w[2] {
				c.set(px, int(ux), y, teaUmbr)
			}
		}
	}

	// The stove's embers, and the kettle steaming.
	k := c.kettle
	c.glyph(c.gl, k[0]-2, k[1]+2, '·', teaEmber.scale(flicker(t, 576, 0.5)))
	whistle := kind == 0 && in > 5 && in < 12
	puffs, reach := 3, float64(H)/8
	if whistle {
		puffs, reach = 7, float64(H)/4
	}
	q := math.Floor(s*4) / 4
	spx := float64(k[0] + 4*c.n + 3)
	spy := float64(c.counter - 6 - 4*c.n)
	for j := 0; j < puffs; j++ {
		age := math.Mod(q*0.5+float64(j)/float64(puffs), 1)
		cx := spx + age*6 + math.Sin(age*6+float64(j))*1.5
		cy := spy - age*reach
		r := 0.8 + age*3
		for y := int(cy - r); y <= int(cy+r); y++ {
			for x := int(cx - r); x <= int(cx+r); x++ {
				d := math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy) / r
				if d < 1 {
					c.blend(px, x, y, teaSteam, (1-d)*(1-age)*0.8)
				}
			}
		}
	}
	if whistle && int(s*6)%2 == 0 {
		c.glyph(c.gl, int(spx)+1, int(spy)-2, '~', teaSteam.scale(3))
	}

	// The cat: asleep and breathing, unless it is up and walking.
	ct := c.cat
	pal := map[byte]rgb{'#': teaCat, 'e': teaCatEye}
	switch {
	case kind == 1 && in > 4 && in < 7: // stretching
		c.spriteN(px, ct[0], ct[1], teaCatStretch, pal, false, c.n)
	case kind == 1 && in >= 7 && in < 24: // walking along the counter and back
		p := (in - 7) / 17
		f := 1 - math.Abs(1-2*p)
		x := lerp(float64(ct[0]), float64(W)*0.9, f)
		c.spriteN(px, int(x), ct[1]+c.n, teaCatWalk[int(in*4)%2], pal, p > 0.5, c.n)
	default:
		c.spriteN(px, ct[0], ct[1], teaCatLoaf[int(s/2)%2], map[byte]rgb{'#': teaCat}, false, c.n)
		c.rect(px, ct[0]+c.n, ct[1]+c.n, ct[0]+7*c.n, ct[1]+c.n+1, teaCatHi) // the lamp on its back
	}
	c.compose(dst)
}

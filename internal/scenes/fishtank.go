package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	tankTop     = rgb{6, 18, 24}
	tankDeep    = rgb{3, 9, 13}
	tankSand    = rgb{30, 25, 16}
	tankPebble  = rgb{22, 20, 16}
	tankRock    = rgb{18, 20, 21}
	tankRockLit = rgb{26, 28, 28}
	tankWeed    = rgb{10, 30, 16}
	tankWeedLit = rgb{18, 42, 22}
	tankCaustic = rgb{8, 14, 14}
	tankBubble  = rgb{70, 100, 110}
	tankFrame   = rgb{4, 5, 6}
	tankCrab    = rgb{58, 24, 14}
)

// Fish, facing right; '#' body, '+' fin or stripe, 'o' eye.
var tankFishSprites = [][]string{
	{".++..", "#####o", ".++.."},
	{"+.###.", "+#####o", "+.###."},
	{"..#..", "+####o", "..#.."},
}

var tankFishPals = []map[byte]rgb{
	{'#': {66, 34, 12}, '+': {50, 22, 8}, 'o': {6, 6, 6}},  // goldfish
	{'#': {16, 34, 52}, '+': {40, 40, 14}, 'o': {4, 4, 6}}, // blue tang
	{'#': {44, 44, 40}, '+': {14, 14, 16}, 'o': {4, 4, 4}}, // striped
	{'#': {54, 18, 26}, '+': {30, 10, 16}, 'o': {6, 4, 4}}, // red
	{'#': {20, 44, 30}, '+': {12, 26, 18}, 'o': {4, 6, 4}}, // green
	{'#': {60, 50, 20}, '+': {36, 30, 10}, 'o': {6, 6, 4}}, // yellow
}

var tankCrabSprite = []string{
	"#.....#",
	"##.#.##",
	".#####.",
	"#.#.#.#",
}

var tankCrabPal = map[byte]rgb{'#': tankCrab}

var tankBigFish = []string{
	"......###.....",
	"....#######...",
	"#..##########.",
	"##############",
	"#..##########.",
	"....#######...",
	"......###.....",
}

var tankBigPal = map[byte]rgb{'#': {8, 14, 18}}

// FishTank is a dim aquarium at night: weed swaying over sand and rocks,
// a stream of bubbles from the airstone, light rippling under the surface,
// and fish crossing at their own pace. Now and then a crab walks the sand,
// a big fish drifts through the back, or a school of small fry darts past.
func FishTank() compose.Backdrop { return &fishTank{} }

type fishTank struct {
	pix
	sand  int
	stone int // the airstone's x
	weeds []tankWeedStem
}

type tankWeedStem struct {
	x, h  int
	phase float64
	lit   bool
}

func (f *fishTank) Interval() time.Duration { return time.Second / 12 }

func (f *fishTank) build() {
	b, W, H := f.base, f.pw, f.ph
	f.sand = H - max(2, H/8)
	f.vgrad(b, 0, 0, W, f.sand, tankTop, tankDeep)
	// Sand, heaped a little, with pebbles.
	for x := 0; x < W; x++ {
		top := f.sand - int(2*noise(float64(x)/12, 0, 5))
		f.vgrad(b, x, top, x+1, H, tankSand, tankSand.scale(0.55))
	}
	f.tex(b, 0, f.sand-2, W, H, 0.18, 2, 1, 8)
	for i := 0; i < W/3; i++ {
		x, y := int(unit(i, 1)*float64(W)), f.sand+int(unit(i, 2)*float64(H-f.sand))
		f.set(b, x, y, tankPebble.scale(0.7+0.6*unit(i, 3)))
	}
	// Rocks.
	for i, cx := range []float64{0.18, 0.7, 0.86} {
		r := float64(max(3, H/8)) * (0.8 + 0.5*unit(i, 9))
		x := cx * float64(W)
		f.ellipse(b, x, float64(f.sand), r*1.4, r, tankRock)
		f.ellipse(b, x-r*0.3, float64(f.sand)-r*0.35, r*0.7, r*0.4, tankRockLit)
		f.tex(b, int(x-r*1.5), int(float64(f.sand)-r), int(x+r*1.5), f.sand, 0.15, 2, 2, i)
	}
	// Weed: stems drawn each frame, since they sway.
	f.weeds = f.weeds[:0]
	for x := 1; x < W; x += 2 + int(hash(x, 4)%5) {
		if noise(float64(x)/9, 3, 11) < 0.45 {
			continue
		}
		f.weeds = append(f.weeds, tankWeedStem{
			x: x, h: max(3, int(float64(H)*(0.15+0.35*unit(x, 6)))),
			phase: unit(x, 7) * 6, lit: hash(x, 8)%3 == 0,
		})
	}
	f.stone = W * 2 / 5
	f.rect(b, f.stone-1, f.sand-1, f.stone+2, f.sand, tankRockLit)
	// The tank's frame: dark top and bottom rails.
	f.rect(b, 0, 0, W, 1, tankFrame)
	f.rect(b, 0, H-1, W, H, tankFrame)
}

func (f *fishTank) Render(dst *buffer.Buffer, t time.Duration) {
	if f.prepare(dst) {
		f.build()
	}
	if f.w == 0 || f.h == 0 {
		return
	}
	f.begin()
	px, s, W, H := f.px, t.Seconds(), f.pw, f.ph

	// Light rippling under the surface: quantised bands in the top rows.
	band := max(2, H/6)
	for y := 1; y < band; y++ {
		for x := 0; x < W; x++ {
			n := noise(float64(x)/7+s*0.25, float64(y)/2-s*0.15, 13)
			k := quantize(n-0.55, 3) * 2 * float64(band-y) / float64(band)
			if k > 0 {
				i := y*W + x
				px[i] = rgb{px[i].r + tankCaustic.r*k, px[i].g + tankCaustic.g*k, px[i].b + tankCaustic.b*k}
			}
		}
	}

	// Weed, swaying: each stem leans by a whole pixel at a time.
	for _, wd := range f.weeds {
		for j := 0; j < wd.h; j++ {
			fr := float64(j) / float64(wd.h)
			off := int(math.Round(math.Sin(s*0.7+wd.phase+fr*2) * 2.2 * fr))
			c := tankWeed
			if wd.lit {
				c = tankWeedLit
			}
			f.set(px, wd.x+off, f.sand-1-j, c.scale(1-0.3*fr))
		}
	}

	// Bubbles from the airstone.
	for i := 0; i < 5; i++ {
		y := f.sand - 2 - int(math.Mod(s*6+float64(i)*float64(f.sand)/5, float64(f.sand)))
		x := f.stone + int(math.Round(math.Sin(s*2+float64(i))*1.2))
		if y > 1 {
			f.glyph(f.gl, x, y, '°', tankBubble.scale(0.6+0.4*float64(y)/float64(f.sand)))
		}
	}

	// Fish: each crosses on its own period, alternating direction.
	n := max(2, min(6, W/18))
	for i := 0; i < n; i++ {
		period := 14 + unit(i, 30)*14
		lap := int((s + unit(i, 31)*period) / period)
		ph := math.Mod(s+unit(i, 31)*period, period) / period
		right := (lap+i)%2 == 0
		spr := tankFishSprites[hash(i, 32)%uint32(len(tankFishSprites))]
		pal := tankFishPals[(i+lap)%len(tankFishPals)]
		span := float64(W + 16)
		x := int(ph*span) - 8
		if !right {
			x = W - x - 6
		}
		lane := float64(band) + unit(i, 33+lap)*float64(f.sand-band-6)
		y := int(lane + math.Sin(s*0.9+float64(i))*1.5)
		f.sprite(px, x, y, spr, pal, !right)
	}

	kind, in := episode(t, 30, 4, 41)
	switch kind {
	case 0: // a crab walks the sand
		if in < 22 {
			x := int(in/22*float64(W+10)) - 8
			f.sprite(px, x, f.sand-3+int(in*3)%2, tankCrabSprite, tankCrabPal, false)
		}
	case 1: // a big dark fish drifts through, low and slow
		if in < 24 {
			x := W - int(in/24*float64(W+30)) + 10
			f.sprite(px, x, f.sand*2/3-3, tankBigFish, tankBigPal, true)
		}
	case 2: // a school of fry darts past
		if in < 4 {
			x := int(in / 4 * float64(W+20))
			for j := 0; j < 9; j++ {
				f.glyph(f.gl, x-j*3-int(hash(j, 5)%3), band+4+int(hash(j, 6)%6)*2, '›', tankBubble.scale(0.7))
			}
		}
	}
	f.compose(dst)
}

package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	bakWall    = rgb{22, 15, 11}
	bakWallLo  = rgb{15, 10, 8}
	bakBrick   = rgb{34, 14, 9}
	bakBrickLo = rgb{22, 9, 6}
	bakMouth   = rgb{8, 4, 3}
	bakFire    = rgb{60, 20, 6}
	bakFireHi  = rgb{86, 34, 8}
	bakGlow    = rgb{30, 12, 3}
	bakIron    = rgb{20, 18, 18}
	bakWood    = rgb{30, 18, 10}
	bakWoodHi  = rgb{44, 28, 14}
	bakTable   = rgb{36, 26, 16}
	bakFlour   = rgb{48, 44, 38}
	bakLoaf    = rgb{58, 32, 12}
	bakLoafHi  = rgb{76, 46, 18}
	bakDough   = rgb{50, 44, 34}
	bakBowl    = rgb{30, 26, 30}
	bakNight   = rgb{8, 12, 24}
	bakDawn    = rgb{40, 22, 24}
	bakDust    = rgb{90, 80, 64}
	bakLamp    = rgb{200, 150, 70}
	bakLampGlw = rgb{18, 12, 5}
	bakSteam   = rgb{44, 40, 34}
	bakMouse   = rgb{24, 20, 20}
)

var bakMouseRows = [2][]string{
	{".##....", "####...", "######.", ".#..#.#"},
	{".##....", "####...", "######.", "#..#..#"},
}

// Bakery is a bakery before dawn: a brick oven glowing in the back wall,
// loaves cooling on wooden racks, dough rising in bowls on the floured
// table, a lamp over it and flour dust turning in its light, and a window
// still dark. Now and then the oven door opens and a tray of bread slides
// out steaming, a mouse darts out for a crumb, or the window turns slowly
// from night blue to dawn rose.
func Bakery() compose.Backdrop { return &bakery{} }

type bakery struct {
	pix
	table  int
	oven   [4]int // the oven's mouth
	window [4]int
	bowls  [3][2]int
	lamp   [2]int
	n      int
}

func (k *bakery) Interval() time.Duration { return time.Second / 10 }

func (k *bakery) build() {
	b, W, H := k.base, k.pw, k.ph
	k.n = k.scaleN()
	k.table = H * 70 / 100
	k.vgrad(b, 0, 0, W, k.table, bakWallLo, bakWall)
	k.tex(b, 0, 0, W, k.table, 0.15, 6, 4, 600)

	// The brick oven in the back wall, centre-left: a domed mouth.
	ox0, ox1 := W*14/100, W*46/100
	oy0, oy1 := H*14/100, k.table-2
	k.rect(b, ox0, oy0, ox1, oy1, bakBrick)
	for y := oy0; y < oy1; y += 2 {
		k.rect(b, ox0, y, ox1, y+1, bakBrickLo)
		off := 0
		if (y/2)%2 == 0 {
			off = 2
		}
		for x := ox0 + off; x < ox1; x += 4 {
			k.set(b, x, y+1, bakBrickLo)
		}
	}
	mw := (ox1 - ox0) / 2
	mh := (oy1 - oy0) / 2
	mx := (ox0 + ox1) / 2
	my1 := oy1 - (oy1-oy0)/6
	k.oven = [4]int{mx - mw/2, my1 - mh, mx + mw/2, my1}
	for y := my1 - mh; y < my1; y++ {
		f := float64(y-(my1-mh)) / float64(mw/2)
		w := float64(mw) / 2
		if f < 1 {
			w *= math.Sqrt(1 - (1-f)*(1-f))
		}
		k.rect(b, mx-int(w), y, mx+int(w), y+1, bakMouth)
	}
	k.rect(b, ox0-2, my1, ox1+2, my1+2, bakIron) // the hearth ledge

	// The window, right, still dark (the dawn is drawn each frame).
	k.window = [4]int{W * 74 / 100, H * 12 / 100, W * 92 / 100, H * 40 / 100}
	w := k.window
	k.rect(b, w[0]-1, w[1]-1, w[2]+1, w[3]+1, bakWood)

	// Racks of loaves, right of the oven.
	rx0, rx1 := W*52/100, W*70/100
	for row := 0; row < 3; row++ {
		y := H*24/100 + row*(H/7)
		k.rect(b, rx0, y, rx1, y+1, bakWood)
		for x := rx0 + 1; x+5 < rx1; x += 6 {
			k.ellipse(b, float64(x+2), float64(y)-1.5, 2.6, 1.6, bakLoaf)
			k.rect(b, x+1, y-3, x+4, y-2, bakLoafHi)
		}
	}
	k.rect(b, rx0, H*16/100, rx0+1, k.table, bakWood)
	k.rect(b, rx1-1, H*16/100, rx1, k.table, bakWood)

	// The table, floured, across the front.
	k.rect(b, 0, k.table, W, H, bakTable)
	k.rect(b, 0, k.table, W, k.table+1, bakWoodHi)
	for i := 0; i < W*2; i++ { // flour dusting
		x := int(unit(i, 601) * float64(W))
		y := k.table + 1 + int(unit(i, 602)*float64(H-k.table-1))
		if unit(i, 603) < 0.6 {
			k.set(b, x, y, bakTable.mix(bakFlour, 0.5))
		}
	}
	for i := range k.bowls {
		x := W*20/100 + i*W*24/100
		y := k.table + (H-k.table)/2
		k.bowls[i] = [2]int{x, y}
		k.ellipse(b, float64(x), float64(y), float64(4*k.n), float64(2*k.n), bakBowl)
		k.ellipse(b, float64(x), float64(y-k.n), float64(4*k.n)-1, float64(k.n), bakBowl.scale(0.6))
	}
	k.lamp = [2]int{W * 58 / 100, H * 8 / 100}
	k.line(b, float64(k.lamp[0]), 0, float64(k.lamp[0]), float64(k.lamp[1]-1), bakIron)
}

func (k *bakery) Render(dst *buffer.Buffer, t time.Duration) {
	if k.prepare(dst) {
		k.build()
	}
	if k.w == 0 || k.h == 0 {
		return
	}
	k.begin()
	px, s, W, H := k.px, t.Seconds(), k.pw, k.ph
	kind, in := episode(t, 30, 4, 610)

	// The window: night blue, or turning to dawn.
	w := k.window
	dawn := 0.0
	if kind == 2 && in > 3 {
		dawn = quantize(math.Min(1, (in-3)/20), 6)
	}
	k.vgrad(px, w[0], w[1], w[2], w[3], bakNight.mix(bakDawn.scale(0.7), dawn), bakNight.mix(bakDawn, dawn))
	k.rect(px, (w[0]+w[2])/2, w[1], (w[0]+w[2])/2+1, w[3], bakWood)
	k.rect(px, w[0], (w[1]+w[3])/2, w[2], (w[1]+w[3])/2+1, bakWood)

	// The oven: coals in its mouth, and its glow on the room.
	o := k.oven
	g := glow(t, 611)
	k.light(px, float64(o[0]+o[2])/2, float64(o[3]), float64(W)/3, bakGlow, g)
	for x := o[0] + 2; x < o[2]-2; x++ {
		c := bakFire
		if hash(x+int(s*3)*13, 612)%4 == 0 {
			c = bakFireHi
		}
		k.rect(px, x, o[3]-2, x+1, o[3], c)
	}
	open := kind == 0 && in > 4 && in < 20
	if !open { // the iron door, closed, with its handle
		k.rect(px, o[0]+1, o[1]+(o[3]-o[1])/3, o[2]-1, o[3], bakIron)
		k.rect(px, (o[0]+o[2])/2-2, (o[1]+o[3])/2+2, (o[0]+o[2])/2+2, (o[1]+o[3])/2+3, bakWoodHi)
	} else { // the peel brings out a tray of bread, steaming
		p := math.Min(1, (in-4)/3)
		ty := o[3] - 2
		tx := int(lerp(float64(o[0]+2), float64(o[2]+W/20), p))
		k.rect(px, tx-8, ty, tx+8, ty+1, bakIron)
		k.line(px, float64(tx+8), float64(ty), float64(tx+8+W/8), float64(ty+H/10), bakWood) // the peel's handle
		for j := 0; j < 3; j++ {
			k.ellipse(px, float64(tx-5+j*5), float64(ty)-1.5, 2.4, 1.5, bakLoaf)
			k.set(px, tx-6+j*5, ty-2, bakLoafHi)
		}
		q := math.Floor(in*4) / 4
		for j := 0; j < 5; j++ {
			age := math.Mod(q*0.4+float64(j)*0.2, 1)
			cx := float64(tx-6+j*3) + math.Sin(age*5+float64(j))*1.5
			cy := float64(ty) - 3 - age*float64(H)/6
			r := 0.8 + age*2.5
			for y := int(cy - r); y <= int(cy+r); y++ {
				for x := int(cx - r); x <= int(cx+r); x++ {
					d := math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy) / r
					if d < 1 {
						k.blend(px, x, y, bakSteam, (1-d)*(1-age)*0.8)
					}
				}
			}
		}
	}

	// Dough rising in the bowls: a slow swell over a minute.
	for i, bw := range k.bowls {
		sw := quantize(0.5+0.5*math.Sin(s/20+float64(i)*2), 3)
		r := float64(4*k.n) - 1
		h := float64(k.n) + sw*float64(k.n)*1.5
		k.ellipse(px, float64(bw[0]), float64(bw[1]-k.n)-h/2, r, h/2+0.5, bakDough)
	}

	// The lamp, and flour dust turning in its light.
	l := k.lamp
	k.light(px, float64(l[0]), float64(l[1]), float64(H)/2.5, bakLampGlw, glow(t, 613))
	k.glyph(k.gl, l[0], l[1], '•', bakLamp)
	for i := 0; i < 10; i++ {
		q := math.Floor(s*2) / 2
		a := q*0.2 + float64(i)*0.63
		rr := float64(H) * (0.08 + 0.18*unit(i, 614))
		x := float64(l[0]) + math.Cos(a)*rr*1.4
		y := float64(l[1]) + float64(H)*0.2 + math.Sin(a*1.3)*rr*0.6
		if hash(i+int(q), 615)%3 != 0 {
			k.glyph(k.gl, int(x), int(y), '·', bakDust.scale(0.5+0.5*unit(i, 616)))
		}
	}

	if kind == 1 && in > 4 && in < 16 { // a mouse darts out, takes a crumb, darts back
		p := (in - 4) / 12
		f := 1 - math.Abs(1-2*p)
		x := lerp(-8, float64(W)*0.5, f)
		y := k.table - 4*k.n
		if p > 0.45 && p < 0.55 { // stopping for the crumb
			x = float64(W) * 0.5
		}
		k.spriteN(px, int(x), y, bakMouseRows[int(in*8)%2], map[byte]rgb{'#': bakMouse}, p > 0.5, k.n)
		if p < 0.5 {
			k.set(px, int(float64(W)*0.5)+7*k.n, k.table-1, bakLoafHi) // the crumb
		}
	}
	k.compose(dst)
}

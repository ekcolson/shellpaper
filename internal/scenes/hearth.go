package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	hthWall    = rgb{17, 13, 10}
	hthBeam    = rgb{20, 12, 7}
	hthBeamLo  = rgb{11, 7, 4}
	hthStone   = rgb{22, 20, 18}
	hthStoneLo = rgb{13, 12, 11}
	hthSoot    = rgb{4, 3, 3}
	hthLog     = rgb{24, 13, 7}
	hthEmber   = rgb{60, 18, 6}
	hthFloor   = rgb{13, 10, 8}
	hthRug     = rgb{24, 10, 9}
	hthRugHi   = rgb{30, 16, 10}
	hthPot     = rgb{15, 14, 15}
	hthPotHi   = rgb{28, 26, 26}
	hthBrew    = rgb{18, 34, 14}
	hthWindow  = rgb{9, 13, 20}
	hthMoon    = rgb{48, 50, 44}
	hthFrame   = rgb{18, 11, 6}
	hthDoor    = rgb{16, 10, 6}
	hthCat     = rgb{5, 5, 6}
	hthCatHi   = rgb{12, 12, 14}
	hthStraw   = rgb{38, 30, 12}
	hthHandle  = rgb{24, 15, 8}
	hthGlow    = rgb{40, 18, 5}
	hthFlameA  = rgb{205, 115, 40}
	hthFlameB  = rgb{200, 70, 30}
	hthSteam   = rgb{46, 46, 48}
	hthCatEye  = rgb{150, 170, 50}
)

// Colours the brew turns, an episode at a time.
var hthBrews = []rgb{{90, 170, 60}, {150, 70, 170}, {60, 140, 170}, {180, 80, 50}}

var hthHerbs = []rgb{{14, 22, 10}, {24, 18, 9}, {20, 12, 16}, {18, 24, 14}}

var hthCatArt = [2][]string{
	{ // asleep, curled
		"..........##.",
		"...######.###",
		".##########..",
		"############.",
		".##########..",
	},
	{ // awake, head up
		"..........#.#",
		"..........###",
		"...######.###",
		".##########..",
		"############.",
	},
}

// Hearth is a hedge-witch's cottage kitchen: a stone hearth with a fire
// under a black cauldron, bundles of herbs and dried things hanging from
// the beams, a crooked window with the moon in it, a broom by the fire and
// a black cat asleep on the rug. The cauldron bubbles and steams, and the
// cat breathes in its sleep. Now and then the cauldron bubbles over in a
// new colour, the cat wakes and stares at the door, or the broom shifts on
// its own.
func Hearth() compose.Backdrop { return &hearth{} }

type hearth struct {
	pix
	floor int
	fire  [2]int
	pot   [3]float64 // cx, cy, r
	cat   [2]int
	broom [2]int
}

func (h *hearth) Interval() time.Duration { return time.Second / 12 }

func (h *hearth) build() {
	b, W, H := h.base, h.pw, h.ph
	h.floor = H * 78 / 100
	h.rect(b, 0, 0, W, h.floor, hthWall)
	h.tex(b, 0, 0, W, h.floor, 0.18, 7, 5, 131)
	h.vgrad(b, 0, h.floor, W, H, hthFloor, hthFloor.scale(0.6))
	for y := h.floor; y < H; y += 3 { // boards
		h.rect(b, 0, y, W, y+1, hthFloor.scale(0.7))
	}

	// Beams across the top, and herbs hanging from them.
	beamY := max(2, H/14)
	h.rect(b, 0, beamY, W, beamY+3, hthBeam)
	h.rect(b, 0, beamY+2, W, beamY+3, hthBeamLo)
	h.tex(b, 0, beamY, W, beamY+3, 0.2, 10, 1, 132)
	for i, x := 0, 3; x < W-2; i, x = i+1, x+4+int(unit(i, 133)*6) {
		l := 2 + int(unit(i, 134)*float64(H)/10)
		h.rect(b, x, beamY+3, x+1, beamY+3+l, hthBeamLo) // the string
		c := hthHerbs[i%len(hthHerbs)]
		bh := 3 + int(unit(i, 135)*5)
		for j := 0; j < bh; j++ { // a bundle, wide at the bottom
			w := j * 2 / 3
			h.rect(b, x-w/2-0, beamY+3+l+j, x+w/2+1, beamY+4+l+j, c)
		}
	}

	// The crooked window, upper right, with the moon in it.
	wx0, wx1 := W*66/100, W*82/100
	wy0, wy1 := H*18/100, H*45/100
	for y := wy0; y < wy1; y++ {
		sk := (y - wy0) / 6 // it leans
		h.rect(b, wx0+sk-1, y, wx1+sk+1, y+1, hthFrame)
		h.rect(b, wx0+sk, y, wx1+sk, y+1, hthWindow)
	}
	h.disc(b, float64(wx0+wx1)/2+3, float64(wy0)+float64(wy1-wy0)*0.35, math.Max(1.5, float64(wy1-wy0)/7), hthMoon)
	for y := wy0; y < wy1; y++ {
		sk := (y - wy0) / 6
		h.set(b, (wx0+wx1)/2+sk, y, hthFrame)
	}
	h.rect(b, wx0, (wy0+wy1)/2, wx1+(wy1-wy0)/12+1, (wy0+wy1)/2+1, hthFrame)

	// The door, at the right edge.
	h.rect(b, W-max(5, W/14), H*30/100, W, h.floor, hthDoor)
	h.rect(b, W-max(5, W/14), H*30/100, W-max(5, W/14)+1, h.floor, hthFrame)
	h.set(b, W-max(5, W/14)+2, H*55/100, hthStraw)

	// The hearth: a stone arch with soot inside.
	ax0, ax1 := W*16/100, W*52/100
	ay := H * 34 / 100
	h.rect(b, ax0-3, ay-3, ax1+3, h.floor, hthStone)
	h.rect(b, ax0-5, ay-5, ax1+5, ay-3, hthStone.scale(1.2)) // the mantel
	h.tex(b, ax0-5, ay-5, ax1+5, h.floor, 0.25, 3, 2, 136)
	for y := ay - 3; y < h.floor; y += 3 {
		h.rect(b, ax0-3, y, ax1+3, y+1, hthStoneLo)
	}
	hw := float64(ax1-ax0) / 2
	acx := float64(ax0+ax1) / 2
	for y := ay; y < h.floor; y++ {
		f := float64(y-ay) / hw
		half := hw
		if f < 1 {
			half = hw * math.Sqrt(math.Max(0, 1-(1-f)*(1-f)))
		}
		h.rect(b, int(acx-half), y, int(acx+half)+1, y+1, hthSoot)
	}
	// Logs.
	h.fire = [2]int{int(acx), h.floor - 3}
	h.rect(b, int(acx-hw*0.5), h.floor-3, int(acx+hw*0.5), h.floor-1, hthLog)
	h.rect(b, int(acx-hw*0.3), h.floor-4, int(acx+hw*0.4), h.floor-3, hthLog.scale(0.8))
	h.rect(b, int(acx-hw*0.45), h.floor-1, int(acx+hw*0.45), h.floor, hthEmber)

	// The cauldron on its hook over the fire.
	pr := math.Max(3, hw*0.42)
	h.pot = [3]float64{acx, float64(h.floor) - 5 - pr, pr}
	h.line(b, acx, float64(ay), acx, h.pot[1]-pr*0.8, hthPotHi)
	h.ellipse(b, acx, h.pot[1], pr, pr*0.85, hthPot)
	h.ring(b, acx, h.pot[1], pr, pr*0.85, 1, hthPotHi.scale(0.8))
	h.ellipse(b, acx-pr*0.45, h.pot[1]-pr*0.15, math.Max(0.6, pr*0.12), pr*0.3, hthPotHi)
	h.rect(b, int(acx-pr), int(h.pot[1]-pr*0.75), int(acx+pr)+1, int(h.pot[1]-pr*0.75)+1, hthPotHi) // the rim

	// The rug, and the cat on it.
	h.ellipse(b, float64(W)*0.5, float64(h.floor)+float64(H-h.floor)*0.55, float64(W)*0.2, float64(H-h.floor)*0.35, hthRug)
	h.ring(b, float64(W)*0.5, float64(h.floor)+float64(H-h.floor)*0.55, float64(W)*0.2-1.5, float64(H-h.floor)*0.35-1, 1, hthRugHi)
	h.cat = [2]int{W*50/100 + 2, h.floor + (H-h.floor)/2 - 3}
	h.broom = [2]int{ax1 + 6, h.floor}
}

func (h *hearth) Render(dst *buffer.Buffer, t time.Duration) {
	if h.prepare(dst) {
		h.build()
	}
	if h.w == 0 || h.h == 0 {
		return
	}
	h.begin()
	px, s, H := h.px, t.Seconds(), h.ph
	kind, in := episode(t, 30, 4, 311)
	cycle := int(s / 30)

	// The fire: a pool of light, and flames along the logs.
	fx, fy := h.fire[0], h.fire[1]
	h.light(px, float64(fx), float64(fy), float64(max(18, H/2)), hthGlow, glow(t, 312))
	span := int(h.pot[2] * 1.2)
	for i := -span; i <= span; i += 2 {
		k := flicker(t, 313+i, 0.4)
		c := hthFlameA
		if (i/2)%2 == 0 {
			c = hthFlameB
		}
		r := '▴'
		if k > 0.8 {
			r = '▲'
		}
		h.glyph(h.gl, fx+i, fy-1, r, c.scale(k))
	}

	// The brew: bubbles, and steam rising.
	brew := hthBrews[0]
	over := kind == 0 && in > 5 && in < 20
	if over {
		brew = hthBrews[1+cycle%(len(hthBrews)-1)]
	}
	px0, py0, pr := h.pot[0], h.pot[1]-h.pot[2]*0.75, h.pot[2]
	for i := 0; i < 3; i++ {
		if int(s*3+float64(i)*5)%4 == 0 {
			continue
		}
		x := int(px0 - pr*0.6 + unit(int(s*3)+i, 314)*pr*1.2)
		r := 'o'
		if i == 1 {
			r = '°'
		}
		h.glyph(h.gl, x, int(py0)-1, r, brew.scale(0.7))
	}
	h.rect(px, int(px0-pr)+1, int(py0)-1, int(px0+pr), int(py0), hthBrew.mix(brew, 0.15))
	nSteam := 4
	if over {
		nSteam = 7
	}
	for i := 0; i < nSteam; i++ {
		p := math.Mod(s*0.12+float64(i)/float64(nSteam), 1)
		x := int(px0) + int(math.Round(math.Sin(p*7+s*0.5+float64(i))*pr*0.6))
		y := int(py0) - 3 - int(p*(py0-8))
		c := hthSteam
		if over {
			c = c.mix(brew, 0.5)
		}
		h.glyph(h.gl, x, y, '~', c.scale(0.9*(1-p)))
	}
	if over { // it runs down the sides
		for i := 0; i < 2; i++ {
			d := math.Min(1, (in-5)/3)
			x := int(px0 + (float64(i)*2-1)*pr*0.9)
			y := int(py0 + d*pr*1.4)
			h.glyph(h.gl, x, y, '╎', brew.scale(0.6))
		}
	}

	// The cat: breathing asleep, or awake and staring at the door.
	awake := kind == 1 && in > 4 && in < 18
	art := hthCatArt[0]
	if awake {
		art = hthCatArt[1]
	}
	cx, cy := h.cat[0], h.cat[1]
	h.sprite(px, cx, cy, art, map[byte]rgb{'#': hthCat}, false)
	if !awake && math.Mod(s, 4) < 2 { // breathing: the flank rises a pixel
		h.rect(px, cx+3, cy, cx+9, cy+1, hthCat)
	}
	h.rect(px, cx+2, cy+2, cx+8, cy+3, hthCatHi) // a sheen along the back
	if awake && int(in*2)%9 != 0 {
		h.glyph(h.gl, cx+11, cy+1, '•', hthCatEye)
		h.glyph(h.gl, cx+12, cy+1, '•', hthCatEye)
	}

	// The broom leaning by the hearth: it shifts on its own as an episode.
	lean := 0.28
	if kind == 2 && in > 6 && in < 16 {
		lean = 0.28 - quantize(math.Sin((in-6)/10*math.Pi), 3)*0.22
		if in > 9 && in < 12 {
			lean += 0.05 * float64(int(in*4)%2)
		}
	}
	bx, by := float64(h.broom[0]), float64(h.broom[1])
	l := float64(H) * 0.5
	tx, ty := bx+math.Sin(lean)*l, by-math.Cos(lean)*l
	h.line(px, bx, by-6, tx, ty, hthHandle)
	for j := 0; j < 6; j++ { // the brush
		w := 1 + j/2
		h.rect(px, int(bx)-w, int(by)-6+j, int(bx)+w+1, int(by)-5+j, hthStraw.scale(0.8))
	}
	h.compose(dst)
}

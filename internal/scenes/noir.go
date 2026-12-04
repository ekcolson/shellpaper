package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	noirWall   = rgb{14, 14, 17}
	noirFloor  = rgb{12, 10, 10}
	noirFrame  = rgb{22, 18, 14}
	noirSlat   = rgb{30, 28, 24}
	noirNight  = rgb{4, 6, 12}
	noirBldg   = rgb{8, 9, 13}
	noirWin    = rgb{36, 30, 14}
	noirRain   = rgb{24, 30, 40}
	noirNeonR  = rgb{80, 10, 24}
	noirNeonB  = rgb{10, 30, 80}
	noirStripe = rgb{18, 4, 8}
	noirDesk   = rgb{20, 13, 9}
	noirDeskHi = rgb{28, 18, 12}
	noirLamp   = rgb{26, 20, 8}
	noirShade  = rgb{14, 26, 16}
	noirSmoke  = rgb{56, 56, 60}
	noirEmber  = rgb{170, 60, 20}
	noirHat    = rgb{8, 8, 9}
	noirBeam   = rgb{12, 12, 10}
)

// Noir is a private eye's office on a rainy night: a window with venetian
// blinds over a wet city, a neon sign outside throwing red stripes through
// the slats onto the wall, a desk lamp, a hat, and a cigarette left burning
// in the ashtray. Now and then the neon stutters, headlights sweep the
// wall, or lightning shows the skyline.
func Noir() compose.Backdrop { return &noir{} }

type noir struct {
	pix
	wx0, wy0, wx1, wy1 int // the window
	floor, desk        int
	ash                [2]int
	lamp               [2]int
}

func (n *noir) Interval() time.Duration { return time.Second / 10 }

func (n *noir) build() {
	b, W, H := n.base, n.pw, n.ph
	n.floor = H - max(2, H/8)
	n.rect(b, 0, 0, W, n.floor, noirWall)
	n.tex(b, 0, 0, W, n.floor, 0.12, 8, 12, 2)
	n.vgrad(b, 0, n.floor, W, H, noirFloor, noirFloor.scale(0.5))
	// The window, left of centre.
	n.wx0, n.wy0 = W/10, H/8
	n.wx1, n.wy1 = W/10+max(12, W*2/5), n.floor-max(4, H/4)
	n.rect(b, n.wx0-2, n.wy0-2, n.wx1+2, n.wy1+2, noirFrame)
	n.rect(b, n.wx0, n.wy0, n.wx1, n.wy1, noirNight)
	// The city: buildings with a few lit windows.
	for x := n.wx0; x < n.wx1; {
		bw := 4 + int(hash(x, 1)%8)
		top := n.wy0 + int(float64(n.wy1-n.wy0)*(0.2+0.5*unit(x, 2)))
		n.rect(b, x, top, min(x+bw, n.wx1), n.wy1, noirBldg)
		for yy := top + 2; yy < n.wy1-1; yy += 3 {
			for xx := x + 1; xx < min(x+bw-1, n.wx1); xx += 2 {
				if hash(xx, yy)%9 == 0 {
					n.set(b, xx, yy, noirWin)
				}
			}
		}
		x += bw
	}
	// The desk across the bottom right, with a lamp, a hat and an ashtray.
	n.desk = n.floor - max(3, H/7)
	dx0 := W / 2
	n.rect(b, dx0, n.desk, W, n.desk+1, noirDeskHi)
	n.rect(b, dx0, n.desk+1, W, H, noirDesk)
	n.lamp = [2]int{W - max(8, W/7), n.desk}
	lx, ly := n.lamp[0], n.lamp[1]
	n.rect(b, lx-3, ly-1, lx+4, ly, noirFrame)
	n.rect(b, lx, ly-6, lx+1, ly-1, noirFrame)
	for y := 0; y < 3; y++ {
		n.rect(b, lx-2-y, ly-9+y, lx+3+y, ly-8+y, noirShade)
	}
	// The hat.
	hx := dx0 + max(6, W/10)
	n.ellipse(b, float64(hx), float64(n.desk)-0.5, 5, 1.2, noirHat)
	n.rect(b, hx-3, n.desk-4, hx+4, n.desk-1, noirHat)
	n.rect(b, hx-3, n.desk-2, hx+4, n.desk-1, noirStripe.scale(0.8))
	// The ashtray.
	n.ash = [2]int{hx + max(8, W/9), n.desk - 1}
	n.ellipse(b, float64(n.ash[0]), float64(n.ash[1]), 2.5, 1, noirSlat.scale(0.7))
}

func (n *noir) Render(dst *buffer.Buffer, t time.Duration) {
	if n.prepare(dst) {
		n.build()
	}
	if n.w == 0 || n.h == 0 {
		return
	}
	n.begin()
	px, s, W := n.px, t.Seconds(), n.pw
	kind, in := episode(t, 30, 4, 161)

	// The neon: steady, or stuttering in an episode.
	neon := 1.0
	if kind == 1 && in < 6 && hash(int(in*8), 7)%3 != 0 {
		neon = 0
	}
	flash := kind == 3 && in < 3 && (in < 0.15 || (in > 0.35 && in < 0.5))

	// The sky behind the city, lit by the neon and lightning.
	if flash {
		for y := n.wy0; y < n.wy1; y++ {
			for x := n.wx0; x < n.wx1; x++ {
				if p := n.get(px, x, y); p == noirNight {
					n.set(px, x, y, noirRain.scale(1.4))
				}
			}
		}
	}
	// Neon signs on the building across: a red bar and a blue one.
	sx := n.wx0 + (n.wx1-n.wx0)*2/3
	sy := n.wy0 + (n.wy1-n.wy0)/3
	n.rect(px, sx, sy, sx+max(4, W/30), sy+1, noirBldg.mix(noirNeonR, neon))
	n.rect(px, sx+1, sy+3, sx+max(4, W/30)-1, sy+4, noirBldg.mix(noirNeonB, 0.8))
	// Rain falling past the window, in steps.
	for i := 0; i < (n.wx1-n.wx0)/2; i++ {
		x := n.wx0 + int(unit(i, 1)*float64(n.wx1-n.wx0))
		y := n.wy0 + int(math.Mod(unit(i, 2)*float64(n.wy1-n.wy0)+s*25, float64(n.wy1-n.wy0)))
		n.set(px, x, y, noirRain)
		n.set(px, x, y+1, noirRain.scale(0.6))
	}
	// The blinds: slats over the window, gaps of two pixels.
	for y := n.wy0; y < n.wy1; y += 3 {
		n.rect(px, n.wx0, y, n.wx1, y+1, noirSlat)
	}
	n.rect(px, n.wx1-2, n.wy0, n.wx1-1, n.wy1, noirSlat.scale(0.7)) // the cord

	// The neon's light through the slats: red stripes on the far wall,
	// falling and slanting away from the window.
	if neon > 0 {
		x0 := n.wx1 + 4
		for j := 0; n.wy0+j*3 < n.wy1; j++ {
			y := n.wy0 + 4 + j*3
			for x := x0; x < W; x++ {
				yy := y + (x-x0)/3
				if yy >= n.desk {
					break
				}
				n.blend(px, x, yy, noirStripe.scale(2), 0.35*(1-float64(x-x0)/float64(max(1, W-x0))))
			}
		}
	}

	// Headlights sweep across the wall.
	if kind == 2 && in < 3 {
		bx := int(in / 3 * float64(W+20))
		for y := 0; y < n.floor; y++ {
			for x := bx - 6; x < bx; x++ {
				if !(x >= n.wx0 && x < n.wx1 && y >= n.wy0 && y < n.wy1) {
					n.blend(px, x, y, noirBeam.scale(3), 0.18)
				}
			}
		}
	}

	// The desk lamp's pool, and the cigarette's smoke.
	n.light(px, float64(n.lamp[0])+0.5, float64(n.lamp[1]-6), float64(max(12, n.ph/3)), noirLamp, 1)
	n.glyph(n.gl, n.ash[0]+1, n.ash[1]-1, '·', noirEmber.scale(flicker(t, 9, 0.6)))
	for i := 0; i < 4; i++ {
		p := math.Mod(s*0.15+float64(i)/4, 1)
		x := n.ash[0] + 1 + int(math.Round(math.Sin(p*8+s*0.3)*2*p))
		y := n.ash[1] - 3 - int(p*float64(max(8, n.ph/3)))
		n.glyph(n.gl, x, y, '~', noirSmoke.scale(0.7*(1-p)))
	}
	n.compose(dst)
}

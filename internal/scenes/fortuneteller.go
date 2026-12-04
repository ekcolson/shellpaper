package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	autDark   = rgb{5, 5, 7}
	autWall   = rgb{10, 9, 12}
	autFloorA = rgb{12, 10, 10}
	autFloorB = rgb{7, 6, 6}
	autCab    = rgb{26, 10, 10}
	autCabHi  = rgb{36, 15, 12}
	autCabLo  = rgb{15, 6, 6}
	autGilt   = rgb{46, 36, 14}
	autBooth  = rgb{8, 12, 14}
	autTurban = rgb{34, 14, 30}
	autJewel  = rgb{60, 140, 120}
	autFace   = rgb{42, 33, 26}
	autBeard  = rgb{14, 12, 12}
	autRobe   = rgb{12, 18, 26}
	autRobeHi = rgb{18, 26, 36}
	autHand   = rgb{40, 31, 25}
	autBall   = rgb{16, 20, 30}
	autBallHi = rgb{24, 28, 42}
	autMist   = rgb{38, 42, 54}
	autSwirl  = rgb{90, 100, 160}
	autEye    = rgb{120, 100, 50}
	autEyeLit = rgb{200, 170, 90}
	autStar   = rgb{80, 66, 30}
	autCard   = rgb{44, 40, 32}
	autDead   = rgb{14, 11, 12}
	autGlow   = rgb{20, 15, 8}
)

// FortuneTeller is a fortune-telling machine at the end of a dark arcade:
// a tall painted cabinet with a glass booth, and inside it a turbaned
// figure that breathes and passes one hand over a crystal ball where mist
// drifts slowly round. The stars painted on the cabinet are peeling, and
// dead machines stand in the dark on either side. Now and then a card drops
// into the slot, the eyes swivel to look out of the glass, or the mist in
// the ball thickens and it glows.
func FortuneTeller() compose.Backdrop { return &fortuneteller{} }

type fortuneteller struct {
	pix
	cab   [4]int // cabinet x0, y0, x1, y1
	booth [4]int
	u     float64 // scale: booth widths of 28 pixels
	slot  [2]int
}

func (a *fortuneteller) Interval() time.Duration { return time.Second / 10 }

func (a *fortuneteller) build() {
	b, W, H := a.base, a.pw, a.ph
	floor := H - max(3, H/7)
	a.vgrad(b, 0, 0, W, floor, autDark, autWall)
	a.tex(b, 0, 0, W, floor, 0.12, 8, 4, 71)
	for y := floor; y < H; y++ { // a chequered floor, in rough perspective
		sq := 2 + (y-floor)/2
		for x := 0; x < W; x++ {
			c := autFloorA
			if ((x-W/2+1000*sq)/sq+(y-floor)/2)%2 == 0 {
				c = autFloorB
			}
			a.set(b, x, y, c)
		}
	}

	// Dead machines on either side, in the dark.
	for _, x0 := range []int{W * 4 / 100, W * 76 / 100} {
		x1 := x0 + W*20/100
		y0 := H * 22 / 100
		a.rect(b, x0, y0, x1, floor+1, autDead)
		a.rect(b, x0+2, y0+3, x1-2, y0+3+max(3, H/8), autDark)
		a.rect(b, x0, y0, x1, y0+1, autDead.scale(1.4))
	}

	// The cabinet: an arched crest, the booth, a panel of stars and slots.
	cx0, cx1 := W*36/100, W*64/100
	cy0 := max(3, H*8/100)
	a.cab = [4]int{cx0, cy0, cx1, floor + 1}
	a.rect(b, cx0, cy0, cx1, floor+1, autCab)
	a.rect(b, cx0, cy0, cx0+1, floor+1, autCabHi)
	a.rect(b, cx1-1, cy0, cx1, floor+1, autCabLo)
	hw := float64(cx1-cx0) / 2
	a.ellipse(b, float64(cx0+cx1)/2, float64(cy0), hw, hw*0.35, autCab)
	a.ring(b, float64(cx0+cx1)/2, float64(cy0), hw-1, hw*0.35-1, 1, autGilt)
	a.tex(b, cx0, cy0-int(hw*0.35), cx1, floor+1, 0.1, 3, 5, 72)

	bx0, bx1 := cx0+2, cx1-2
	by0, by1 := cy0+2, cy0+2+int(float64(floor-cy0)*0.55)
	a.booth = [4]int{bx0, by0, bx1, by1}
	a.u = float64(bx1-bx0) / 28
	a.rect(b, bx0-1, by0-1, bx1+1, by1+1, autGilt)
	a.vgrad(b, bx0, by0, bx1, by1, autBooth.scale(1.3), autBooth)

	// The figure's little table and the cloth over it.
	u := a.u
	tcx := float64(bx0+bx1) / 2
	ty := float64(by1) - 4*u
	a.rect(b, int(tcx-9*u), int(ty), int(tcx+9*u)+1, by1, autTurban.scale(0.6))
	a.rect(b, int(tcx-9*u), int(ty), int(tcx+9*u)+1, int(ty)+1, autGilt.scale(0.8))

	// The panel below the booth: peeling stars, a coin slot, a card slot.
	py0 := by1 + 2
	for i := 0; i < 9; i++ {
		x := cx0 + 2 + int(unit(i, 73)*float64(cx1-cx0-4))
		y := py0 + int(unit(i, 74)*float64(max(1, floor-py0-6)))
		k := 0.4 + 0.6*unit(i, 75)
		a.glyph(a.gbase, x, y, '✶', autStar.scale(k))
	}
	mid := (cx0 + cx1) / 2
	a.rect(b, mid-3, py0+2, mid+4, py0+3, autDark) // the coin slot
	a.glyph(a.gbase, mid+5, py0+2, '¢', autGilt.scale(1.6))
	sy := floor - max(3, H/12)
	a.rect(b, mid-4, sy, mid+5, sy+1, autDark) // the card slot
	a.slot = [2]int{mid, sy}
}

func (a *fortuneteller) Render(dst *buffer.Buffer, t time.Duration) {
	if a.prepare(dst) {
		a.build()
	}
	if a.w == 0 || a.h == 0 {
		return
	}
	a.begin()
	px, s, u := a.px, t.Seconds(), a.u
	kind, in := episode(t, 30, 4, 241)
	bo := a.booth
	cx := float64(bo[0]+bo[2]) / 2

	// A bulb in the top of the booth.
	a.light(px, cx, float64(bo[1])+2, float64(bo[2]-bo[0]), autGlow, glow(t, 242))

	// The figure: it breathes, a pixel up and down every two seconds.
	br := 0.0
	if int(s/2)%2 == 0 {
		br = -1
	}
	headY := float64(bo[1]) + 9*u + br
	shY := float64(bo[1]) + 15*u + br
	ty := float64(bo[3]) - 4*u
	for y := int(shY); y < int(ty); y++ { // robe, widening down
		f := float64(y-int(shY)) / math.Max(1, ty-shY)
		half := 6*u + 3*u*f
		a.rect(px, int(cx-half), y, int(cx+half)+1, y+1, autRobe)
		a.set(px, int(cx-half), y, autRobeHi)
	}
	a.disc(px, cx, headY-3*u, 5*u, autTurban) // turban
	a.glyph(a.gl, int(cx), int(headY-5*u), '◆', autJewel)
	a.rect(px, int(cx-3*u), int(headY-u), int(cx+3*u)+1, int(headY+3*u), autFace)
	a.rect(px, int(cx-3*u), int(headY+2*u), int(cx+3*u)+1, int(headY+5*u), autBeard)

	// The eyes: glancing about, or swivelling to look out of the glass.
	ex, ey := int(cx-1.5*u), int(headY)
	look := '•'
	ec := autEye
	if kind == 1 && in > 4 && in < 16 {
		ec = autEyeLit
		look = '◉'
	} else if int(s/5)%2 == 1 {
		look = '·'
	}
	a.glyph(a.gl, ex, ey, look, ec)
	a.glyph(a.gl, ex+max(2, int(3*u)), ey, look, ec)

	// The crystal ball on the table, and the light turning inside it.
	r := 4 * u
	bx, by := cx, ty-r+1
	// Mist drifts slowly round inside it; as an episode it thickens and
	// the ball glows.
	cloud := 0.0
	if kind == 2 && in > 5 && in < 17 {
		cloud = quantize(math.Sin((in-5)/12*math.Pi), 3)
	}
	if cloud > 0 {
		a.light(px, bx, by, r*3, autSwirl.scale(0.12), cloud)
	}
	a.disc(px, bx, by, r, autBall)
	q := math.Floor(s*4) / 4
	for j := 0; j < 3; j++ {
		ang := q*0.6 + float64(j)*2.1
		mx := bx + math.Cos(ang)*r*0.4
		my := by + math.Sin(ang)*r*0.3
		mr := r * (0.35 + 0.3*cloud)
		for y := int(my - mr); y <= int(my+mr); y++ {
			for x := int(mx - mr); x <= int(mx+mr); x++ {
				dx, dy := float64(x)+0.5-bx, float64(y)+0.5-by
				ex, ey := float64(x)+0.5-mx, float64(y)+0.5-my
				if dx*dx+dy*dy < r*r && ex*ex+ey*ey < mr*mr {
					a.blend(px, x, y, autMist, 0.45+0.4*cloud)
				}
			}
		}
	}
	a.set(px, int(bx-r/2.5), int(by-r/2.5), autBallHi.scale(1.4)) // a glint on the glass

	// The hand passes over the ball, a pixel at a time.
	hx := bx + math.Round(math.Sin(s*0.9)*r)
	hy := by - r - 2*u
	a.ellipse(px, hx, hy, 2.5*u, 1.2*u, autHand)
	a.line(px, cx+5*u, shY+3*u, hx+2*u, hy, autRobe.scale(1.2)) // the arm

	if kind == 0 && in > 4 && in < 22 { // a card drops into the slot
		out := int(math.Min(1, (in-4)/1.5) * float64(max(3, a.ph/12)))
		x, y := a.slot[0], a.slot[1]
		a.rect(px, x-3, y+1, x+4, y+1+out, autCard)
		if out > 2 {
			a.glyph(a.gl, x, y+out/2+1, '☽', rgb{110, 40, 30})
		}
	}
	a.compose(dst)
}

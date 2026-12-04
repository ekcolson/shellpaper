package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	seaWall     = rgb{14, 10, 12}
	seaPaper    = rgb{17, 12, 14}
	seaCurtain  = rgb{22, 6, 10}
	seaFloor    = rgb{9, 7, 6}
	seaTable    = rgb{22, 13, 8}
	seaTableHi  = rgb{30, 18, 11}
	seaCloth    = rgb{12, 8, 12}
	seaLace     = rgb{30, 26, 28}
	seaSheet    = rgb{40, 37, 30}
	seaInk      = rgb{12, 9, 9}
	seaShaft    = rgb{30, 27, 22}
	seaFeather  = rgb{50, 48, 44}
	seaHair     = rgb{2, 2, 3}
	seaHairHi   = rgb{16, 18, 22}
	seaEyeBlank = rgb{66, 72, 74}
	seaRing     = rgb{120, 95, 50}
	seaGilt     = rgb{44, 34, 14}
	seaGlass    = rgb{10, 12, 14}
	seaGlassHi  = rgb{15, 17, 20}
	seaFace     = rgb{38, 42, 46}
	seaSkin     = rgb{40, 31, 25}
	seaSleeve   = rgb{8, 7, 9}
	seaBrass    = rgb{46, 36, 16}
	seaWax      = rgb{44, 40, 32}
	seaFlame    = rgb{210, 140, 50}
	seaGlow     = rgb{30, 17, 6}
)

// Seance is a Victorian parlour in the middle of a séance: a round table
// with hands resting on its edge, a candelabra burning, and the medium's
// tin spirit trumpet floating slowly round above the table, trailing
// wisps of ectoplasm, while a hand bell on the cloth rings by itself now
// and again. Heavy curtains hang behind, with a tall mirror between them.
// Now and then someone who is not at the table shows in the mirror, the
// table jolts, or the candles bow flat all at once.
func Seance() compose.Backdrop { return &seance{} }

type seance struct {
	pix
	tcx, tcy, trx, try float64
	bell               [2]int
	paper              [4]int // x0, y0, x1, y1
	candles            [3][2]int
	mirror             [4]float64 // cx, cy, rx, ry
	mbox               [4]int     // the mirror's bounding box, x0, y0, x1, y1
	under              []rgb      // what lies behind the ghost, within mbox
}

func (c *seance) Interval() time.Duration { return time.Second / 10 }

func (c *seance) build() {
	b, W, H := c.base, c.pw, c.ph
	floor := H * 62 / 100
	c.rect(b, 0, 0, W, floor, seaWall)
	for x := 0; x < W; x += 6 { // striped paper
		c.rect(b, x, 0, x+2, floor, seaPaper)
	}
	c.tex(b, 0, 0, W, floor, 0.1, 4, 4, 91)
	c.vgrad(b, 0, floor, W, H, seaFloor, seaFloor.scale(0.6))

	// Curtains, gathered at the sides.
	for _, side := range []int{0, 1} {
		cw := W / 5
		x0 := 0
		if side == 1 {
			x0 = W - cw
		}
		for x := x0; x < x0+cw; x++ {
			f := 0.55 + 0.45*(0.5+0.5*math.Sin(float64(x)/2.4))
			c.rect(b, x, 0, x+1, floor+2, seaCurtain.scale(f))
		}
	}

	// The mirror between them: a gilt oval.
	c.mirror = [4]float64{float64(W) / 2, float64(H) * 0.25, math.Max(3, float64(W)*0.08), math.Max(3, float64(H)*0.17)}
	mb := c.mirror
	c.mbox = [4]int{max(0, int(mb[0]-mb[2])-3), max(0, int(mb[1]-mb[3])-3), min(W, int(mb[0]+mb[2])+4), min(H, int(mb[1]+mb[3])+4)}
	c.under = make([]rgb, max(0, c.mbox[2]-c.mbox[0])*max(0, c.mbox[3]-c.mbox[1]))
	m := c.mirror
	c.ellipse(b, m[0], m[1], m[2]+1.5, m[3]+1.5, seaGilt)
	c.ellipse(b, m[0], m[1], m[2], m[3], seaGlass)
	c.line(b, m[0]-m[2]*0.5, m[1]-m[3]*0.2, m[0]-m[2]*0.1, m[1]-m[3]*0.7, seaGlassHi)

	// The table: a round top seen from a little above, with a cloth.
	c.tcx, c.tcy = float64(W)/2, float64(H)*0.72
	c.trx, c.try = float64(W)*0.36, float64(H)*0.2
	c.ellipse(b, c.tcx, c.tcy+2, c.trx, c.try, seaTable.scale(0.6)) // its edge
	c.ellipse(b, c.tcx, c.tcy, c.trx, c.try, seaTable)
	c.ring(b, c.tcx, c.tcy, c.trx-1, c.try-1, 1, seaTableHi)
	c.ellipse(b, c.tcx, c.tcy, c.trx*0.85, c.try*0.8, seaCloth)

	// A lace doily in the middle of the cloth.
	c.ellipse(b, c.tcx, c.tcy, c.trx*0.42, c.try*0.42, seaLace.scale(0.75))
	for k := 0; k < 3; k++ {
		f := 0.18 + 0.12*float64(k)
		rx, ry := c.trx*f, c.try*f
		for a := 0.0; a < 2*math.Pi; a += 0.9 / math.Max(1, rx) {
			if int(a*rx)%2 == 0 {
				c.set(b, int(c.tcx+math.Cos(a)*rx), int(c.tcy+math.Sin(a)*ry), seaLace)
			}
		}
	}

	// The medium's hand bell, standing on the cloth to the right.
	c.bell = [2]int{int(c.tcx + c.trx*0.5), int(c.tcy + c.try*0.15)}

	// A sheet of paper on the doily, a little left of centre, for the quill.
	pw, ph := max(8, int(c.trx*0.42)), max(5, int(c.try*0.5))
	px0, py0 := int(c.tcx-c.trx*0.38), int(c.tcy-c.try*0.05)
	c.paper = [4]int{px0, py0, px0 + pw, py0 + ph}
	c.rect(b, px0+1, py0+1, px0+pw+1, py0+ph+1, seaCloth.scale(0.6)) // its shadow
	c.rect(b, px0, py0, px0+pw, py0+ph, seaSheet)

	// Hands resting on the table's edge, in sleeves.
	for i := 0; i < 6; i++ {
		a := math.Pi*0.08 + float64(i)/5*math.Pi*0.84
		x := c.tcx - math.Cos(a)*c.trx*0.93
		y := c.tcy + math.Sin(a)*c.try*0.9
		if y < c.tcy { // only along the near half
			continue
		}
		c.line(b, x, y, x-math.Cos(a)*4, y+math.Sin(a)*4+2, seaSleeve)
		c.ellipse(b, x, y, 2, 1.2, seaSkin)
	}
	for _, side := range []float64{-1, 1} { // and two more at the far side
		x := c.tcx + side*c.trx*0.7
		y := c.tcy - c.try*0.6
		c.ellipse(b, x, y, 1.8, 1, seaSkin.scale(0.85))
	}

	// The candelabra behind the doily: a stem and three candles.
	sx, sy := int(c.tcx), int(c.tcy-c.try*0.5)
	c.rect(b, sx, sy-6, sx+1, sy, seaBrass)
	c.ellipse(b, float64(sx)+0.5, float64(sy), 2.5, 1, seaBrass)
	c.rect(b, sx-4, sy-6, sx+5, sy-5, seaBrass)
	for i, dx := range []int{-4, 0, 4} {
		h := 3
		if dx == 0 {
			h = 5
		}
		c.rect(b, sx+dx, sy-6-h, sx+dx+1, sy-6, seaWax)
		c.candles[i] = [2]int{sx + dx, sy - 7 - h}
	}
}

// drawBell draws the hand bell lifted lift pixels off the cloth, its mouth
// swung tilt pixels to the side, hanging from its handle as if held.
func (c *seance) drawBell(px []rgb, lift, tilt int) {
	x, y := c.bell[0], c.bell[1]
	if lift > 0 { // its shadow on the cloth
		c.ellipse(px, float64(x)+0.5, float64(y)+0.5, 3, 1, seaCloth.scale(0.5))
	}
	y -= lift
	t1, t2 := int(math.Round(float64(tilt)*0.4)), int(math.Round(float64(tilt)*0.8))
	c.rect(px, x, y-7, x+1, y-4, seaTable.scale(1.3)) // the handle
	c.rect(px, x-1+t1, y-4, x+2+t1, y-2, seaBrass)
	c.rect(px, x-2+t2, y-2, x+3+t2, y, seaBrass)
	c.rect(px, x-3+tilt, y, x+4+tilt, y+1, seaBrass.scale(0.8)) // the lip
	if lift > 0 {
		c.set(px, x-tilt/2, y+1, seaBrass.scale(0.6)) // the clapper
	}
}

// ghost draws the woman in the mirror at strength k: a pale face framed by
// long black hair parted in the middle and falling past her shoulders,
// and blank eyes with no pupils.
func (c *seance) ghost(px []rgb, k float64) {
	m := c.mirror
	mx, my, rx, ry := m[0], m[1], m[2], m[3]
	// Keep what is behind her, draw her solid, then lay her over it thinly
	// and only inside the glass, so she is a reflection, not a cut-out.
	bx0, by0, bx1, by1 := c.mbox[0], c.mbox[1], c.mbox[2], c.mbox[3]
	bw := bx1 - bx0
	for y := by0; y < by1; y++ {
		copy(c.under[(y-by0)*bw:(y-by0+1)*bw], px[y*c.pw+bx0:y*c.pw+bx1])
	}
	face, hair, sheen := seaFace, seaHair, seaHairHi
	fx, fy := mx, my-ry*0.12
	frx, fry := math.Max(2, rx*0.36), math.Max(2.5, ry*0.36)

	// Her shoulders, in a pale dress, low in the glass.
	c.ellipse(px, mx, my+ry*0.72, rx*0.75, ry*0.3, seaFace.scale(0.6))
	// The hair behind: round the crown, then long and straight down both
	// sides, over the shoulders.
	c.ellipse(px, fx, fy-fry*0.15, frx*1.45, fry*1.2, hair)
	for y := int(fy); y < int(my+ry*0.95); y++ {
		f := (float64(y) - fy) / (my + ry*0.95 - fy)
		wave := math.Round(math.Sin(float64(y)*0.7) * 0.5)
		outer := frx*1.45 + f*rx*0.12 + wave
		for _, sd := range []float64{-1, 1} {
			x0, x1 := fx+sd*frx*0.75, fx+sd*outer
			if sd < 0 {
				x0, x1 = x1, x0
			}
			c.rect(px, int(x0), y, int(x1)+1, y+1, hair)
		}
		if y%3 == 0 { // a strand catching the light
			c.set(px, int(fx-outer+1), y, sheen)
		}
	}
	// The face.
	c.ellipse(px, fx, fy, frx, fry, face)
	// The parting, and the hair falling across her brow to either side.
	top := fy - fry
	for y := int(top); y < int(top+fry*0.45); y++ {
		f := (float64(y) - top) / (fry * 0.45)
		for _, sd := range []float64{-1, 1} {
			x0 := fx + sd*(0.5+f*frx*0.9)
			x1 := fx + sd*frx*1.1
			if sd < 0 {
				x0, x1 = x1, x0
			}
			c.rect(px, int(x0), y, int(x1)+1, y+1, hair)
		}
	}
	// Blank eyes under dark brows, and a small dark mouth.
	ey := int(fy - fry*0.05)
	ew := max(1, int(frx*0.35))
	for _, sd := range []float64{-1, 1} {
		ex := int(fx + sd*frx*0.45)
		if sd < 0 {
			ex -= ew - 1
		}
		c.rect(px, ex, ey-1, ex+ew, ey, seaHair)
		c.rect(px, ex, ey, ex+ew, ey+1, seaEyeBlank)
	}
	c.rect(px, int(fx), int(fy+fry*0.55), int(fx)+1, int(fy+fry*0.55)+1, seaHair)

	// Now lay her over what was there, thinly, and only inside the glass.
	a := 0.6 * k
	for y := by0; y < by1; y++ {
		for x := bx0; x < bx1; x++ {
			u := c.under[(y-by0)*bw+x-bx0]
			i := y*c.pw + x
			dx, dy := (float64(x)+0.5-mx)/rx, (float64(y)+0.5-my)/ry
			if dx*dx+dy*dy > 1 {
				px[i] = u
			} else {
				px[i] = u.mix(px[i], a)
			}
		}
	}
}

// The writing: a new sheet every 24 s; the quill stands at 3 s, writes
// until 18 s and lies down again.
const (
	seaWriteFrom, seaWriteTo, seaPage = 4.0, 18.0, 24.0
)

// drawQuill draws a quill from its nib at (tx, ty) to the top of its
// feather at (fx, fy).
func (c *seance) drawQuill(px []rgb, tx, ty, fx, fy float64) {
	c.line(px, tx, ty, fx, fy, seaShaft)
	n := int(math.Hypot(fx-tx, fy-ty))
	for i := n / 3; i <= n; i++ {
		f := float64(i) / float64(max(1, n))
		x, y := lerp(tx, fx, f), lerp(ty, fy, f)
		w := 1.0
		if f > 0.55 && f < 0.95 {
			w = 2
		}
		for k := 1.0; k <= w; k++ {
			c.set(px, int(x-k), int(y), seaFeather)
			c.set(px, int(x+k), int(y), seaFeather.scale(0.8))
		}
	}
	c.set(px, int(tx), int(ty), seaInk)
}

func (c *seance) Render(dst *buffer.Buffer, t time.Duration) {
	if c.prepare(dst) {
		c.build()
	}
	if c.w == 0 || c.h == 0 {
		return
	}
	c.begin()
	px, s := c.px, t.Seconds()
	kind, in := episode(t, 30, 4, 261)

	// The candles, bowing flat all at once as an episode.
	bow := kind == 2 && in > 8 && in < 11
	for i, cd := range c.candles {
		k := flicker(t, 262+i, 0.7)
		g := glow(t, 262+i)
		r := '▴'
		if bow {
			k, g, r = 0.5, 0.6, '◂'
		}
		c.light(px, float64(cd[0])+0.5, float64(cd[1]), float64(max(10, c.ph/4)), seaGlow, g*0.7)
		c.glyph(c.gl, cd[0], cd[1], r, seaFlame.scale(k))
	}

	// The hand bell, every eleven seconds: it lifts off the cloth by
	// itself, swings to ring, and settles again.
	r := math.Mod(s, 11)
	lift, tilt := 0, 0
	switch {
	case r < 0.4:
		lift = int(r / 0.4 * 5)
	case r < 2.2:
		lift = 5
		tilt = []int{-2, 2}[int(s*5)%2]
		k := 1 - (r-0.4)/1.8
		by := c.bell[1] - 5
		c.glyph(c.gl, c.bell[0]-6, by, '(', seaRing.scale(0.5+0.5*k))
		c.glyph(c.gl, c.bell[0]+6, by, ')', seaRing.scale(0.5+0.5*k))
	case r < 2.6:
		lift = int((2.6 - r) / 0.4 * 5)
	}
	c.drawBell(px, lift, tilt)

	// The paper, and the quill that stands up now and then and writes on
	// it by itself, line by line.
	pp := c.paper
	w := math.Mod(s, seaPage)
	lines := max(1, (pp[3]-pp[1]-2)/2)
	lineLen := max(1, pp[2]-pp[0]-4)
	done := 0 // pixels of writing so far
	if w > seaWriteFrom {
		f := math.Min(1, (w-seaWriteFrom)/(seaWriteTo-seaWriteFrom))
		done = int(math.Floor(f * float64(lines*lineLen)))
	}
	page := int(s / seaPage)
	for i := 0; i < done; i++ {
		li, j := i/lineLen, i%lineLen
		if hash(j/3+li*17, page)%7 == 0 { // a space between words
			continue
		}
		y := pp[1] + 2 + li*2 - int(hash(j/2+li*31, page+1)%2)
		c.set(px, pp[0]+2+j, y, seaInk)
	}
	restX, restY := float64(pp[2]-2), float64(pp[3]-1)
	tipX := float64(pp[0] + 2 + done%lineLen)
	tipY := float64(pp[1] + 2 + min(done/lineLen, lines-1)*2)
	l := math.Max(7, float64(c.ph)*0.12)
	switch {
	case w < 3 || w > 19: // lying on the paper
		c.drawQuill(px, restX, restY, restX+l*0.9, restY-l*0.35)
	case w < seaWriteFrom: // standing up
		f := quantize(w-3, 4)
		c.drawQuill(px, lerp(restX, tipX, f), lerp(restY, tipY, f),
			lerp(restX+l*0.9, tipX+l*0.25, f), lerp(restY-l*0.35, tipY-l, f))
	case w <= seaWriteTo: // writing: the nib scratches up and down
		dy := float64(int(s*8) % 2)
		c.drawQuill(px, tipX, tipY-dy, tipX+l*0.25, tipY-l-dy)
	default: // lying down again
		f := quantize(w-seaWriteTo, 4)
		c.drawQuill(px, lerp(tipX, restX, f), lerp(tipY, restY, f),
			lerp(tipX+l*0.25, restX+l*0.9, f), lerp(tipY-l, restY-l*0.35, f))
	}

	switch kind {
	case 0: // a face in the mirror that is not at the table
		if in > 3 && in < 18 {
			k := quantize(math.Sin((in-3)/15*math.Pi), 3)
			if k > 0 {
				c.ghost(px, k)
			}
		}
	case 1: // the table jolts: its top jumps a pixel for a moment
		if in > 10 && in < 10.6 && int(in*10)%2 == 0 {
			y0 := max(1, int(c.tcy-c.try-12))
			y1 := min(c.ph, int(c.tcy+c.try+3))
			for yy := y0; yy < y1; yy++ {
				copy(px[(yy-1)*c.pw:yy*c.pw], px[yy*c.pw:(yy+1)*c.pw])
			}
		}
	}
	c.compose(dst)
}

package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	trtCurtain = rgb{24, 7, 13}
	trtCloth   = rgb{14, 9, 20}
	trtClothHi = rgb{19, 13, 26}
	trtFringe  = rgb{38, 28, 12}
	trtBack    = rgb{36, 11, 14}
	trtEdge    = rgb{48, 38, 18}
	trtFace    = rgb{44, 40, 31}
	trtInk     = rgb{20, 16, 12}
	trtSkin    = rgb{44, 34, 27}
	trtKnuckle = rgb{52, 41, 33}
	trtNail    = rgb{58, 48, 40}
	trtLace    = rgb{42, 38, 32}
	trtSleeve  = rgb{30, 11, 30}
	trtSleeveH = rgb{42, 18, 42}
	trtRing    = rgb{190, 150, 60}
	trtBrass   = rgb{44, 34, 14}
	trtGlass   = rgb{26, 24, 20}
	trtFlame   = rgb{210, 140, 50}
	trtGlow    = rgb{30, 17, 6}
	trtSmoke   = rgb{48, 44, 50}
	trtEye     = rgb{170, 150, 70}
)

// The trumps a card may show, and their numerals; Death is kept apart.
// The trumps, painted small: the Sun, the Moon, the Star, the Tower, the
// Wheel, the Hanged Man and the Hermit. Death is kept apart.
var trtTrumps = [][]string{
	{"y.y.y", ".yyy.", "yyyyy", ".yyy.", "y.y.y", ".....", "ggggg"},
	{".www.", "ww...", "w....", "ww...", ".www.", ".....", "bbbbb"},
	{"..y..", ".yyy.", "yyyyy", ".y.y.", ".....", "..b..", "bbbbb"},
	{".r.r.", ".kkk.", ".kyk.", ".kkk.", ".kyk.", ".kkk.", "kkkkk"},
	{".kkk.", "k.k.k", "kkkkk", "k.k.k", ".kkk.", "..k..", ".kkk."},
	{"kkkkk", "..k..", "..k..", ".www.", ".bbb.", ".bbb.", "..w.."},
	{"..k..", ".kkk.", ".kkk.", "ykkkk", ".kkk.", ".kkk.", "kkkkk"},
}

var trtDeath = []string{".www.", "wwwww", "wkwkw", "wwwww", ".w.w.", ".....", "kkkkk"}

var trtPaint = map[byte]rgb{
	'y': {72, 56, 22}, 'r': {64, 18, 16}, 'b': {24, 32, 56}, 'g': {22, 42, 22},
	'k': {18, 14, 11}, 'w': {58, 56, 48},
}

// A hand seen from above, palm down, fingers pointing at us: a lace cuff,
// the back of the hand, knuckles, four fingers and the thumb on the right.
var trtHand = []string{
	"...n.n....",
	".n.#.#.n..",
	".#.#.#.#..",
	".#.#.#.#.#",
	".kkkkkkk##",
	".########.",
	"..######..",
	"...####...",
	"..wwwww...",
}

var trtHandPal = map[byte]rgb{'#': trtSkin, 'k': trtKnuckle, 'n': trtNail, 'w': trtLace}

// Tarot is a fortune-teller's table in a curtained booth, seen from your
// own chair: a velvet cloth lit by one oil lamp, and your own ringed hands
// dealing a spread of five cards from the deck, one at a time, then
// turning each over to show its painted trump. When the spread is read the hands gather it up, shuffle
// and deal again, while incense smoke drifts across the lamp. Now and then
// Death turns up and the lamp dips, a card turns over by itself before the
// hand reaches it, or the curtain lifts and eyes show in the gap.
func Tarot() compose.Backdrop { return &tarot{} }

type tarot struct {
	pix
	table   int
	cw, ch  int
	slots   [5][2]int // card centres
	deck    [2]int
	lamp    [2]int
	incense [2]int
}

func (c *tarot) Interval() time.Duration { return time.Second / 10 }

func (c *tarot) build() {
	b, W, H := c.base, c.pw, c.ph
	c.table = H * 2 / 5

	// The curtain: deep folds.
	for x := 0; x < W; x++ {
		f := 0.55 + 0.45*(0.5+0.5*math.Sin(float64(x)/3.2+math.Sin(float64(x)/11)))
		c.vgrad(b, x, 0, x+1, c.table, trtCurtain.scale(f*0.7), trtCurtain.scale(f))
	}
	c.tex(b, 0, 0, W, c.table, 0.1, 2, 9, 61)

	// The cloth, fringed where it meets the curtain.
	c.vgrad(b, 0, c.table, W, H, trtClothHi, trtCloth)
	c.tex(b, 0, c.table, W, H, 0.12, 6, 3, 62)
	for x := 0; x < W; x += 2 {
		c.set(b, x, c.table, trtFringe)
		c.set(b, x+1, c.table+1, trtFringe.scale(0.6))
	}

	// The spread: a cross of five, with room for the deck on the left.
	area := H - c.table
	c.cw = max(3, min(W/16, area/6))
	c.ch = c.cw * 3 / 2
	gap := max(1, c.cw/3)
	cx, cy := W/2, c.table+area/2+1
	dx, dy := c.cw+gap*2, c.ch+gap
	c.slots = [5][2]int{{cx, cy}, {cx - dx, cy}, {cx + dx, cy}, {cx, cy - dy}, {cx, cy + dy}}
	c.deck = [2]int{max(c.cw, c.slots[1][0]-c.cw*2-2), cy} // close by the spread
	for i := 3; i >= 1; i-- {                              // the deck's depth
		c.cardRect(b, c.deck[0]+i/2, c.deck[1]+i, trtBack.scale(0.6), trtEdge.scale(0.5), 1)
	}

	// The lamp, back right on the cloth: a brass foot and a glass chimney.
	c.lamp = [2]int{W * 82 / 100, c.table + max(3, area/5)}
	lx, ly := c.lamp[0], c.lamp[1]
	c.ellipse(b, float64(lx)+0.5, float64(ly), 3.5, 1.5, trtBrass)
	c.rect(b, lx-1, ly-4, lx+2, ly-1, trtBrass.scale(0.8))
	c.ellipse(b, float64(lx)+0.5, float64(ly-6), 2.5, 2.5, trtGlass)
	c.rect(b, lx-1, ly-11, lx+2, ly-8, trtGlass)

	// The incense holder, front right.
	c.incense = [2]int{W * 90 / 100, H - max(3, area/6)}
	c.rect(b, c.incense[0]-3, c.incense[1], c.incense[0]+4, c.incense[1]+1, trtBrass.scale(0.7))
	c.line(b, float64(c.incense[0])-1, float64(c.incense[1]), float64(c.incense[0])+2, float64(c.incense[1])-5, trtInk.scale(1.4))
}

// cardRect draws a card centred on (x, y), squeezed to frac of its width as
// it turns.
func (c *tarot) cardRect(px []rgb, x, y int, fill, edge rgb, frac float64) {
	hw := int(math.Round(float64(c.cw) / 2 * frac))
	hh := c.ch / 2
	c.rect(px, x-hw, y-hh, x+hw+1, y+hh+1, edge)
	if hw >= 1 {
		c.rect(px, x-hw+1, y-hh+1, x+hw, y+hh, fill)
	}
}

// face paints a trump's picture on a face-up card centred on (x, y), with
// a dark name plate along its foot.
func (c *tarot) face(px []rgb, x, y int, art []string) {
	hh := c.ch / 2
	if c.cw >= 7 && c.ch >= 10 {
		c.sprite(px, x-2, y-hh+2, art, trtPaint, false)
	} else { // too small for a picture: a dot of its main colour
		c.set(px, x, y, trtPaint[art[2][2]])
	}
	c.rect(px, x-c.cw/2+2, y+hh-2, x+c.cw/2-1, y+hh-1, trtInk)
}

// back paints the lattice on the back of a card.
func (c *tarot) back(px []rgb, x, y int) {
	hw, hh := c.cw/2, c.ch/2
	for yy := y - hh + 2; yy <= y+hh-2; yy++ {
		for xx := x - hw + 2; xx <= x+hw-2; xx++ {
			if (xx-x+yy-y+64)%3 == 0 && (xx-x-yy+y+64)%3 == 0 {
				c.set(px, xx, yy, trtEdge.scale(0.8))
			}
		}
	}
}

// hand draws one of the reader's hands with its fingertips at (x, y),
// reaching from a velvet sleeve that comes over the far edge of the table
// at ax. flip mirrors it: the thumb on the left.
func (c *tarot) hand(x, y, ax int, flip bool) {
	n := len(trtHand)
	hx, hy := x-len(trtHand[0])/2, y
	// The sleeve, from the bottom of the screen (our side) to the cuff,
	// wider where it is nearer to us.
	cx, cy := float64(x), float64(hy+n-1)
	fx, fy := float64(ax), float64(c.ph+3)
	steps := int(math.Hypot(cx-fx, cy-fy)) + 1
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		r := 3.6 - 1.2*t
		c.disc(c.px, lerp(fx, cx, t), lerp(fy, cy, t), r, trtSleeve)
		c.set(c.px, int(lerp(fx, cx, t)+r-1), int(lerp(fy, cy, t)), trtSleeveH)
	}
	c.sprite(c.px, hx, hy, trtHand, trtHandPal, flip)
	rx := hx + 5 // a ring on the middle finger
	if flip {
		rx = hx + 4
	}
	c.glyph(c.gl, rx, hy+2, '°', trtRing)
}

func (c *tarot) Render(dst *buffer.Buffer, t time.Duration) {
	if c.prepare(dst) {
		c.build()
	}
	if c.w == 0 || c.h == 0 {
		return
	}
	c.begin()
	px, s := c.px, t.Seconds()
	kind, in := episode(t, 30, 4, 231)
	cycle := int(s / 30)

	// The lamp: steady, but it dips when Death is turned.
	dip := 1.0
	if kind == 0 && in > 20.3 && in < 23 {
		dip = 0.55
	}
	lx, ly := c.lamp[0], c.lamp[1]
	c.light(px, float64(lx)+0.5, float64(ly-7), float64(max(16, c.ph*2/5)), trtGlow, glow(t, 232)*dip)
	c.glyph(c.gl, lx, ly-7, '▴', trtFlame.scale(flicker(t, 233, 0.7)*dip))

	// The deal. Cards go out 2 s in, one every 1.5 s; they turn from 10 s,
	// the centre last; they are gathered at 26 s.
	order := [5]int{1, 2, 3, 4, 0}
	turnAt := func(i int) float64 {
		for k, o := range order {
			if o == i {
				return 10 + float64(k)*2.5
			}
		}
		return 0
	}
	early := -1
	if kind == 1 {
		early = 3 // the top card turns itself, while the hand is elsewhere
	}

	// The dealing hand follows one smooth path through the cycle: to the
	// deck and out to each slot with a card, round the spread turning each
	// card, aside to rest, then sweeping the spread up and back to the deck.
	// Positions are its fingertips, which hold a card by its near edge.
	grip := func(x, y int) [2]float64 { return [2]float64{float64(x), float64(y + c.ch/2 - 3)} }
	deck := grip(c.deck[0], c.deck[1])
	idle := [2]float64{float64(c.slots[2][0] + c.cw + 5), float64(c.slots[2][1])}
	var keys [32][3]float64
	nk := 0
	key := func(at float64, p [2]float64) {
		if nk < len(keys) {
			keys[nk] = [3]float64{at, p[0], p[1]}
			nk++
		}
	}
	key(0, deck)
	key(1.8, deck)
	for i := 0; i < 5; i++ {
		out := 2 + float64(i)*1.5
		key(out, deck)
		key(out+0.8, grip(c.slots[i][0], c.slots[i][1]))
	}
	for k, o := range order {
		if o == early {
			continue
		}
		ta := 10 + float64(k)*2.5
		g := grip(c.slots[o][0]+c.cw/2, c.slots[o][1])
		key(ta-0.5, g)
		key(ta+0.6, g)
	}
	centre := grip(c.slots[0][0], c.slots[0][1])
	key(21.6, idle)
	key(26, idle)
	key(26.5, centre)
	key(27.3, centre)
	key(28.5, deck)
	key(30, deck)
	ease := func(p float64) float64 { p = clamp01(p); return p * p * (3 - 2*p) }
	handX, handY := int(deck[0]), int(deck[1])
	for k := 0; k+1 < nk; k++ {
		a, b := keys[k], keys[k+1]
		if in >= a[0] && in < b[0] {
			e := ease((in - a[0]) / (b[0] - a[0]))
			handX, handY = int(math.Round(lerp(a[1], b[1], e))), int(math.Round(lerp(a[2], b[2], e)))
			break
		}
	}

	for i := 0; i < 5; i++ {
		sl := c.slots[i]
		out := 2 + float64(i)*1.5
		x, y := sl[0], sl[1]
		mv := func(fx, fy, tx, ty int, e float64) (int, int) {
			return int(math.Round(lerp(float64(fx), float64(tx), e))), int(math.Round(lerp(float64(fy), float64(ty), e)))
		}
		cs := c.slots[0]
		switch {
		case in < out || in >= 28.5: // still in the deck, or back in it
			continue
		case in < out+0.8: // carried out from the deck
			x, y = mv(c.deck[0], c.deck[1], sl[0], sl[1], ease((in-out)/0.8))
		case in >= 27.3: // carried back to the deck with the rest
			x, y = mv(cs[0], cs[1], c.deck[0], c.deck[1], ease((in-27.3)/1.2))
		case in >= 26.5: // swept into the middle
			x, y = mv(sl[0], sl[1], cs[0], cs[1], ease((in-26.5)/0.8))
		}
		ta := turnAt(i)
		if i == early {
			ta = 9
		}
		frac, up := 1.0, in >= ta+0.3 && in < 26.5
		if in >= ta && in < ta+0.6 {
			frac = math.Abs(in-ta-0.3) / 0.3
			frac = quantize(frac, 3)
		}
		if up {
			c.cardRect(px, x, y, trtFace, trtEdge, frac)
			art := trtTrumps[int(hash(cycle, i+234)%uint32(len(trtTrumps)))]
			if kind == 0 && i == 0 {
				art = trtDeath
			}
			if frac > 0.6 {
				c.face(px, x, y, art)
			}
		} else {
			c.cardRect(px, x, y, trtBack, trtEdge, frac)
			if frac > 0.6 {
				c.back(px, x, y)
			}
		}
	}
	if in < 1.8 { // shuffling: the top of the deck shifts
		d := int(hash(int(in*6), 235)%3) - 1
		c.cardRect(px, c.deck[0]+d, c.deck[1]-1, trtBack, trtEdge, 1)
	}
	// These are our own hands, reaching up from our side of the table: the
	// left rests by the deck, the right deals and turns. Each sleeve leans
	// only part of the way from its shoulder toward the hand.
	rest := c.deck[0] - c.cw/2 - 6
	c.hand(rest, c.deck[1], rest-4, false)
	shoulder := float64(c.slots[2][0] + c.cw*2)
	c.hand(handX, handY, int(lerp(shoulder, float64(handX), 0.85)), true)

	// Incense smoke, drifting up across the lamp.
	for i := 0; i < 6; i++ {
		p := math.Mod(s*0.1+float64(i)/6, 1)
		x := c.incense[0] + 2 - int(p*float64(c.pw)*0.12) + int(math.Round(math.Sin(p*8+s*0.5)*2))
		y := c.incense[1] - 6 - int(p*float64(c.incense[1])*0.8)
		c.glyph(c.gl, x, y, '~', trtSmoke.scale(0.9*(1-p)))
	}

	if kind == 2 && in > 12 && in < 22 { // the curtain lifts: eyes in the gap
		open := quantize(math.Sin((in-12)/10*math.Pi), 3)
		gx := c.pw * 35 / 100
		gw := int(open * float64(max(3, c.pw/14)))
		for y := 0; y < c.table; y++ {
			w := gw * y / max(1, c.table)
			c.rect(px, gx-w, y, gx+w+1, y+1, rgb{3, 2, 3})
		}
		if open > 0.6 && int(in*2)%7 != 0 {
			ey := c.table * 3 / 5
			c.glyph(c.gl, gx-1, ey, '•', trtEye)
			c.glyph(c.gl, gx+1, ey, '•', trtEye)
		}
	}
	c.compose(dst)
}

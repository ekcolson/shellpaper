package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	winWall    = rgb{20, 14, 12}
	winWallLo  = rgb{14, 10, 9}
	winCurtain = rgb{34, 12, 12}
	winCurtLo  = rgb{22, 8, 8}
	winFrame   = rgb{32, 24, 18}
	winFrameHi = rgb{44, 34, 26}
	winSkyTop  = rgb{6, 8, 16}
	winSkyLow  = rgb{12, 16, 26}
	winSnowGnd = rgb{26, 30, 38}
	winSnowHi  = rgb{34, 38, 46}
	winRoofs   = rgb{8, 9, 14}
	winSnow    = rgb{120, 128, 144}
	winPost    = rgb{10, 10, 14}
	winLampF   = rgb{190, 150, 75}
	winLampGlw = rgb{18, 15, 8}
	winSeat    = rgb{28, 18, 12}
	winCushA   = rgb{40, 24, 16}
	winCushB   = rgb{20, 30, 26}
	winBlanket = rgb{44, 30, 18}
	winBlankB  = rgb{30, 16, 14}
	winMug     = rgb{50, 30, 22}
	winSteam   = rgb{44, 42, 40}
	winBook    = rgb{48, 44, 36}
	winBookCov = rgb{26, 12, 12}
	winFrost   = rgb{40, 50, 62}
	winFox     = rgb{40, 18, 8}
	winFoxTail = rgb{56, 50, 46}
	winCat     = rgb{12, 10, 10}
	winRoomGlw = rgb{18, 11, 5}
)

var winFoxRows = [2][]string{
	{"##.........", "###......t.", ".#######tt.", ".#######...", ".#..#..#...", "#...#...#.."},
	{"##.........", "###.....tt.", ".#######t..", ".#######...", "..#.#.#.#..", "..#..#.#..."},
}

var winCatJump = []string{"....##", "#######", "######.", "#....#."}
var winCatCurl = []string{".......", ".#####.", "#######", ".#####."}

// Windowseat is a window seat on a snowy night: cushions and a knitted
// blanket on the seat, a mug steaming on the sill beside a book left open
// face down, curtains drawn back, and outside, snow falling past a street
// lamp over the white roofs. Now and then frost creeps up the panes, a fox
// trots past outside, or a cat climbs up and curls into the blanket.
func Windowseat() compose.Backdrop { return &windowseat{} }

type windowseat struct {
	pix
	glass  [4]int
	sill   int
	seat   int
	lamp   [2]int
	mug    [2]int
	ground int
	n      int
}

func (w *windowseat) Interval() time.Duration { return time.Second / 10 }

func (w *windowseat) build() {
	b, W, H := w.base, w.pw, w.ph
	w.n = w.scaleN()
	w.vgrad(b, 0, 0, W, H, winWallLo, winWall)

	// The window, a big one, with a deep sill.
	gx0, gx1 := W*24/100, W*76/100
	gy0 := H * 8 / 100
	w.sill = H * 60 / 100
	w.glass = [4]int{gx0, gy0, gx1, w.sill}
	w.vgrad(b, gx0, gy0, gx1, w.sill, winSkyTop, winSkyLow)
	w.ground = w.sill - (w.sill-gy0)/4
	// Snowy roofs across the street, then the snowy ground.
	for x := gx0; x < gx1; x++ {
		top := w.ground - int(float64(H)*0.08*(0.5+0.5*math.Sin(float64(x)*0.35)*math.Cos(float64(x)*0.11)))
		w.rect(b, x, top, x+1, w.ground, winRoofs)
		w.set(b, x, top, winSnowHi)
	}
	w.vgrad(b, gx0, w.ground, gx1, w.sill, winSnowHi, winSnowGnd)
	w.lamp = [2]int{gx0 + (gx1-gx0)*70/100, gy0 + (w.sill-gy0)*30/100}
	w.rect(b, w.lamp[0], w.lamp[1]+1, w.lamp[0]+1, w.ground+2, winPost)
	w.rect(b, w.lamp[0]-1, w.lamp[1]-1, w.lamp[0]+2, w.lamp[1]+1, winPost)
	// The frame: mullions and transom, and the sill.
	w.rect(b, gx0-2, gy0-2, gx1+2, gy0, winFrame)
	w.rect(b, gx0-2, gy0, gx0, w.sill, winFrame)
	w.rect(b, gx1, gy0, gx1+2, w.sill, winFrame)
	w.rect(b, (gx0+gx1)/2-1, gy0, (gx0+gx1)/2+1, w.sill, winFrame)
	for _, f := range []int{1, 2} {
		y := gy0 + (w.sill-gy0)*f/3
		w.rect(b, gx0, y, gx1, y+1, winFrame)
	}
	w.rect(b, gx0-4, w.sill, gx1+4, w.sill+2, winFrameHi)

	// Curtains drawn back to either side, gathered.
	for _, side := range []int{0, 1} {
		x0, x1 := gx0-W/8, gx0+W/40
		if side == 1 {
			x0, x1 = gx1-W/40, gx1+W/8
		}
		for x := x0; x < x1; x++ {
			c := winCurtain
			if (x/2)%2 == 0 {
				c = winCurtLo
			}
			w.rect(b, x, 0, x+1, w.sill+H/8, c)
		}
	}

	// The seat below the sill: cushions and a striped knitted blanket.
	w.seat = w.sill + 2
	w.rect(b, gx0-6, w.seat, gx1+6, H, winSeat)
	w.ellipse(b, float64(gx0+W/14), float64(w.seat+H/14), float64(W)/14, float64(H)/14, winCushA)
	w.ellipse(b, float64(gx1-W/14), float64(w.seat+H/14), float64(W)/14, float64(H)/14, winCushB)
	for y := w.seat + H/10; y < H; y++ {
		c := winBlanket
		if (y/3)%2 == 0 {
			c = winBlankB
		}
		w.rect(b, gx0+W/10, y, gx1-W/10+int(float64(y-w.seat)*0.3), y+1, c)
	}
	// The book, open face down on the sill, and the mug.
	bx := gx0 + (gx1-gx0)*22/100
	for i := 0; i < 5; i++ {
		w.rect(b, bx-i, w.sill-1-(4-i)/2, bx+1+i, w.sill-(4-i)/2, winBookCov)
	}
	w.rect(b, bx-5, w.sill-1, bx+6, w.sill, winBook)
	w.mug = [2]int{gx0 + (gx1-gx0)*80/100, w.sill - 1}
	w.rect(b, w.mug[0]-2, w.sill-4, w.mug[0]+2, w.sill, winMug)
	w.rect(b, w.mug[0]+2, w.sill-3, w.mug[0]+3, w.sill-1, winMug.scale(0.7))
}

func (w *windowseat) Render(dst *buffer.Buffer, t time.Duration) {
	if w.prepare(dst) {
		w.build()
	}
	if w.w == 0 || w.h == 0 {
		return
	}
	w.begin()
	px, s, W, H := w.px, t.Seconds(), w.pw, w.ph
	kind, in := episode(t, 30, 4, 630)
	g := w.glass
	inGlass := func(x, y int) bool {
		// Only where the outside shows: the night, the snow and the roofs
		// are bluish; the frame and the curtains are warm.
		p := w.get(w.base, x, y)
		return x >= g[0] && x < g[2] && y >= g[1] && y < g[3] && p.b > p.r
	}

	// The warm room light on the seat, and the street lamp outside.
	w.light(px, float64(W)/2, float64(H), float64(H)*0.6, winRoomGlw, glow(t, 631))
	l := w.lamp
	w.light(px, float64(l[0]), float64(l[1]), float64(H)/6, winLampGlw, glow(t, 632))
	w.glyph(w.gl, l[0], l[1], '•', winLampF)

	// A fox trotting past outside, on the snow.
	if kind == 1 && in > 4 && in < 18 {
		p := (in - 4) / 14
		x := int(lerp(float64(g[2]), float64(g[0]-11*w.n), p))
		y := w.ground + 1 - 4*w.n
		rows := winFoxRows[int(in*5)%2]
		for j, row := range rows {
			for i := 0; i < len(row); i++ {
				var c rgb
				switch row[i] {
				case '#':
					c = winFox
				case 't':
					c = winFoxTail
				default:
					continue
				}
				for dy := 0; dy < w.n; dy++ {
					for dx := 0; dx < w.n; dx++ {
						if xx, yy := x+i*w.n+dx, y+j*w.n+dy; inGlass(xx, yy) {
							w.set(px, xx, yy, c)
						}
					}
				}
			}
		}
	}

	// Snow falling, drifting a little.
	q := math.Floor(s*4) / 4
	for i := 0; i < (g[2]-g[0])/2; i++ {
		x := g[0] + int(math.Mod(unit(i, 633)*float64(g[2]-g[0])+math.Sin(q*0.7+float64(i))*2, float64(g[2]-g[0])))
		y := g[1] + int(math.Mod(unit(i, 634)*float64(g[3]-g[1])+q*(2+unit(i, 635)*3), float64(g[3]-g[1])))
		if inGlass(x, y) {
			if i%3 == 0 {
				w.glyph(w.gl, x, y, '·', winSnow.scale(0.6+0.4*unit(i, 636)))
			} else {
				w.set(px, x, y, winSnowHi.scale(1.2))
			}
		}
	}

	// Frost creeping up the panes from the bottom corners.
	if kind == 0 && in > 2 {
		f := quantize(math.Min(1, (in-2)/16), 8)
		for y := g[1]; y < g[3]; y++ {
			for x := g[0]; x < g[2]; x++ {
				if !inGlass(x, y) {
					continue
				}
				// Distance from the nearest bottom corner, roughened.
				dl := math.Hypot(float64(x-g[0]), float64(g[3]-y)*1.4)
				dr := math.Hypot(float64(g[2]-x), float64(g[3]-y)*1.4)
				d := math.Min(dl, dr)/float64(g[2]-g[0]) + noise(float64(x)/3, float64(y)/3, 637)*0.25
				if d < f*0.55 {
					w.blend(px, x, y, winFrost, 0.7)
				}
			}
		}
	}

	// The mug's steam.
	m := w.mug
	for j := 0; j < 3; j++ {
		age := math.Mod(q*0.4+float64(j)/3, 1)
		x := float64(m[0]) + math.Sin(age*6+float64(j))*1.2
		y := float64(m[1]) - 4 - age*float64(H)/9
		w.blend(px, int(math.Round(x)), int(y), winSteam, 1-age)
		w.blend(px, int(math.Round(x)), int(y)-1, winSteam, (1-age)*0.6)
	}

	// The cat, climbing up into the blanket.
	if kind == 2 && in > 4 {
		pal := map[byte]rgb{'#': winCat}
		bx := W/2 - 3*w.n
		by := w.seat + H/10 - 3*w.n
		switch {
		case in < 6: // jumping up from the floor at the right
			p := (in - 4) / 2
			x := lerp(float64(W)*0.85, float64(bx), p)
			y := lerp(float64(H), float64(by), p) - math.Sin(p*math.Pi)*float64(H)/8
			w.spriteN(px, int(x), int(y), winCatJump, pal, true, w.n)
		case in < 29:
			w.spriteN(px, bx, by+int(s/2)%2, winCatCurl, pal, false, w.n)
		}
	}
	w.compose(dst)
}

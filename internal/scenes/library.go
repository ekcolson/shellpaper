package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	libWall    = rgb{16, 11, 8}
	libWood    = rgb{34, 22, 13}
	libWoodLit = rgb{44, 29, 17}
	libGilt    = rgb{70, 56, 26}
	libFloor   = rgb{20, 13, 9}
	libRug     = rgb{34, 14, 12}
	libDesk    = rgb{38, 24, 14}
	libCandle  = rgb{46, 42, 34}
	libFlame   = rgb{200, 150, 70}
	libGlow    = rgb{44, 28, 10}
	libCat     = rgb{8, 7, 7}
	libCatEye  = rgb{150, 160, 70}
	libMote    = rgb{90, 74, 50}
	libSpines  = [...]rgb{
		{42, 14, 12}, {16, 30, 20}, {14, 20, 36}, {40, 26, 14},
		{46, 36, 16}, {30, 12, 22}, {22, 24, 26}, {36, 20, 10},
	}
)

var libCatPal = map[byte]rgb{'#': libCat}

var libCatSprite = []string{
	"..........#.#",
	"#........####",
	"#........###.",
	".#########...",
	".#########...",
	".#.#....#.#..",
}

// Library is a reading room at night: shelves of old books from floor to
// ceiling, a ladder, and a candle on a desk with dust turning in its light.
// Now and then a cat walks the top shelf, a moth circles the flame, or a
// book is drawn out and put back.
func Library() compose.Backdrop { return &library{} }

type library struct {
	pix
	floor          int // first floor row, in pixels
	shelfTop       int
	shelfH         int
	deskX, deskY   int
	flameX, flameY int
	bookX, bookY   int // the book that is drawn out
	bookW, bookH   int
	bookC          rgb
}

func (l *library) Interval() time.Duration { return time.Second / 12 }

func (l *library) build() {
	b, W, H := l.base, l.pw, l.ph
	l.floor = H - max(2, H/7)
	l.vgrad(b, 0, 0, W, l.floor, libWall.scale(0.7), libWall)
	l.vgrad(b, 0, l.floor, W, H, libFloor, libFloor.scale(0.6))
	l.tex(b, 0, l.floor, W, H, 0.15, 6, 1.5, 3)

	// Shelving fills the wall: uprights every so often, boards every shelfH.
	l.shelfH = max(6, min(14, H/6))
	l.shelfTop = max(1, H/14)
	bayW := max(10, W/6)
	l.bookW = 0
	for bay := 0; bay*bayW < W; bay++ {
		x0 := bay*bayW + 1
		x1 := min(W, (bay+1)*bayW-1)
		for sy := l.shelfTop; sy+l.shelfH <= l.floor; sy += l.shelfH {
			// Books standing on the board at sy+shelfH-1.
			x := x0
			for x < x1 {
				h := uint32(hash(x*31+bay, sy))
				bw := 1 + int(h%3)
				bh := l.shelfH - 2 - int(h>>4%4)
				if h>>9%11 == 0 { // a gap, or a book leaning
					x += 1 + int(h>>12%2)
					continue
				}
				c := libSpines[h>>14%uint32(len(libSpines))].scale(0.6 + 0.3*unit(x, sy))
				top := sy + l.shelfH - 1 - bh
				l.rect(b, x, top, min(x+bw, x1), sy+l.shelfH-1, c)
				if bh > 5 && h>>18%3 == 0 { // gilt bands on the spine
					l.rect(b, x, top+1, min(x+bw, x1), top+2, c.mix(libGilt, 0.5))
					l.rect(b, x, top+bh-2, min(x+bw, x1), top+bh-1, c.mix(libGilt, 0.35))
				}
				if l.bookW == 0 && bay == 1 && sy > l.shelfTop+l.shelfH && bw >= 2 {
					l.bookX, l.bookY, l.bookW, l.bookH, l.bookC = x, top, min(x+bw, x1)-x, bh, c
				}
				x += bw
			}
			l.rect(b, x0-1, sy+l.shelfH-1, x1+1, sy+l.shelfH, libWood)
		}
		l.rect(b, x0-1, l.shelfTop-1, x0, l.floor, libWood)
		l.rect(b, x1, l.shelfTop-1, x1+1, l.floor, libWoodLit)
	}
	l.rect(b, 0, 0, W, l.shelfTop, libWood.scale(0.8))

	// A rug, and a desk with a candle on the right of centre.
	l.rect(b, W/5, l.floor+1, W*4/5, H, libRug)
	l.tex(b, W/5, l.floor+1, W*4/5, H, 0.25, 2, 1, 9)
	l.deskX, l.deskY = W*3/5, l.floor-max(4, H/9)
	dw := max(8, W/7)
	l.rect(b, l.deskX-dw/2, l.deskY, l.deskX+dw/2, l.deskY+1, libDesk.scale(1.2))
	l.rect(b, l.deskX-dw/2+1, l.deskY+1, l.deskX-dw/2+2, l.floor+1, libDesk)
	l.rect(b, l.deskX+dw/2-2, l.deskY+1, l.deskX+dw/2-1, l.floor+1, libDesk)
	l.rect(b, l.deskX-dw/2+1, l.deskY+1, l.deskX+dw/2-1, l.deskY+3, libDesk.scale(0.8))
	// A stack of books and an open one on the desk.
	l.rect(b, l.deskX+dw/2-6, l.deskY-2, l.deskX+dw/2-2, l.deskY, libSpines[0])
	l.rect(b, l.deskX+dw/2-5, l.deskY-3, l.deskX+dw/2-2, l.deskY-2, libSpines[2])
	l.rect(b, l.deskX-dw/2+3, l.deskY-1, l.deskX-dw/2+8, l.deskY, rgb{52, 46, 34})
	l.flameX, l.flameY = l.deskX-1, l.deskY-4
	l.rect(b, l.flameX, l.flameY+1, l.flameX+1, l.deskY, libCandle)

	// The ladder leans on the shelves on the left.
	lx := W / 5
	for y := l.shelfTop + 2; y < l.floor; y++ {
		off := (l.floor - y) / 6
		l.set(b, lx+off, y, libWoodLit)
		l.set(b, lx+off+5, y, libWoodLit)
		if (l.floor-y)%4 == 0 {
			l.rect(b, lx+off, y, lx+off+6, y+1, libWood.scale(1.2))
		}
	}
}

func (l *library) Render(dst *buffer.Buffer, t time.Duration) {
	if l.prepare(dst) {
		l.build()
	}
	if l.w == 0 || l.h == 0 {
		return
	}
	l.begin()
	px, s := l.px, t.Seconds()

	k := flicker(t, 7, 0.75)
	fx, fy := float64(l.flameX)+0.5, float64(l.flameY)+0.5
	l.light(px, fx, fy, float64(max(10, l.ph/2)), libGlow, glow(t, 7))
	l.glyph(l.gl, l.flameX, l.flameY, '▴', libFlame.scale(k))

	// Dust turning slowly in the candle's light.
	for i := 0; i < 6; i++ {
		a := s*0.15 + float64(i)*1.1
		r := float64(l.ph) / 6 * (0.5 + unit(i, 2))
		mx := fx + math.Cos(a+float64(i))*r*1.6
		my := fy - math.Abs(math.Sin(a*0.7+float64(i)))*r
		if int(s*0.5+float64(i))%3 != 0 {
			l.glyph(l.gl, int(mx), int(my), '·', libMote)
		}
	}

	kind, in := episode(t, 30, 4, 21)
	switch kind {
	case 0: // the cat walks the top shelf, right to left
		if in >= 4 && in < 24 {
			cx := int(float64(l.pw+14) - (in-4)/20*float64(l.pw+28))
			board := l.shelfTop + l.shelfH - 1
			l.sprite(px, cx, board-6, libCatSprite[:5], libCatPal, false)
			if int(in*4)%2 == 0 {
				l.sprite(px, cx, board-1, libCatSprite[5:], libCatPal, false)
			}
			if in > 10 && in < 13 { // it stops and looks
				l.glyph(l.gl, cx+11, board-5, '•', libCatEye)
			}
		}
	case 1: // a moth circles the flame
		if in < 12 {
			a := in * 2.2
			l.glyph(l.gl, int(fx+math.Cos(a)*5), int(fy+math.Sin(a)*3-2), '˄', libMote.scale(0.9))
		}
	case 2: // a book is drawn out a little, then pushed back
		if l.bookW > 0 && in < 10 {
			out := 0.0
			switch {
			case in < 2:
				out = in / 2
			case in < 8:
				out = 1
			default:
				out = (10 - in) / 2
			}
			if out > 0.3 {
				l.rect(px, l.bookX, l.bookY, l.bookX+l.bookW, l.bookY+l.bookH, l.bookC.scale(1.25))
				l.rect(px, l.bookX, l.bookY+l.bookH, l.bookX+l.bookW+1, l.bookY+l.bookH+1, l.bookC.scale(0.5))
			}
		}
	}
	l.compose(dst)
}

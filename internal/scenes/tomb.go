package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	tombWall    = rgb{28, 20, 11}
	tombWallLow = rgb{20, 14, 8}
	tombFloor   = rgb{20, 15, 9}
	tombOchre   = rgb{50, 34, 14}
	tombRed     = rgb{44, 16, 10}
	tombBlue    = rgb{14, 26, 34}
	tombInk     = rgb{12, 9, 6}
	tombGold    = rgb{42, 31, 12}
	tombGoldLit = rgb{52, 39, 15}
	tombFlame   = rgb{210, 140, 50}
	tombGlow    = rgb{40, 22, 6}
	tombDust    = rgb{90, 70, 40}
	tombScarab  = rgb{14, 22, 22}
)

// Hieroglyphs, three pixels wide and four high: an eye, an ankh, a bird, a
// reed, water, a seated figure and a snake.
var tombGlyphs = [][]string{
	{"...", "###", "#.#", ".#."},
	{".#.", "#.#", "###", ".#."},
	{"##.", ".##", ".#.", "#.#"},
	{".#.", ".#.", ".#.", "##."},
	{"...", "#.#", ".#.", "#.#"},
	{"#..", "##.", "###", "#.#"},
	{"..#", ".#.", "#..", ".##"},
}

var tombPaint = []map[byte]rgb{
	{'#': tombInk}, {'#': tombBlue}, {'#': tombRed}, {'#': tombInk},
}

var tombScarabPal = map[byte]rgb{'#': tombScarab}

var tombScarabSprite = []string{"#.#", "###", "#.#"}

// Tomb is a burial chamber by torchlight: a sandstone wall painted in bands
// of hieroglyphs, a gilded coffin standing between two torches, and dust
// hanging in the air. Now and then a scarab crosses the floor, sand trickles
// from a crack in the ceiling, or a bat flutters out of the dark.
func Tomb() compose.Backdrop { return &tomb{} }

type tomb struct {
	pix
	floor  int
	torch  [2][2]int // x, y of each flame
	crackX int
}

func (m *tomb) Interval() time.Duration { return time.Second / 12 }

func (m *tomb) build() {
	b, W, H := m.base, m.pw, m.ph
	m.floor = H - max(2, H/7)
	m.vgrad(b, 0, 0, W, m.floor, tombWallLow, tombWall)
	m.tex(b, 0, 0, W, m.floor, 0.18, 9, 5, 2)
	// Mortar lines between the blocks.
	bh := max(4, H/10)
	for y := bh; y < m.floor; y += bh {
		m.rect(b, 0, y, W, y+1, tombWallLow.scale(0.8))
		row := y / bh
		for x := (row % 2) * 7; x < W; x += 14 {
			m.rect(b, x, y-bh+1, x+1, y, tombWallLow.scale(0.8))
		}
	}
	m.vgrad(b, 0, m.floor, W, H, tombFloor, tombFloor.scale(0.5))
	m.tex(b, 0, m.floor, W, H, 0.2, 5, 1, 4)

	// Bands of hieroglyphs between painted borders, in the upper wall.
	cx := W / 2
	cw := max(7, W/11) // the coffin's half-width keeps the band clear
	for band := 0; band < 3; band++ {
		y0 := max(1, H/12) + band*max(8, H/7)
		if y0+7 >= m.floor-H/6 {
			break
		}
		m.rect(b, 0, y0, W, y0+1, tombRed)
		m.rect(b, 0, y0+1, W, y0+2, tombBlue)
		for x, i := 2, 0; x+3 < W; x, i = x+5, i+1 {
			if x > cx-cw-3 && x < cx+cw {
				continue
			}
			g := tombGlyphs[hash(i, band)%uint32(len(tombGlyphs))]
			m.sprite(b, x, y0+3, g, tombPaint[hash(i, band+9)%uint32(len(tombPaint))], hash(i, 3)%2 == 0)
		}
		m.rect(b, 0, y0+8, W, y0+9, tombBlue)
	}

	// The coffin, standing: a gilded body, a striped headdress, a face.
	top := max(2, H/8)
	ch := m.floor - top
	for y := 0; y < ch; y++ {
		fr := float64(y) / float64(ch)
		// A round head, broad shoulders, then a taper to the feet.
		var half float64
		switch {
		case fr < 0.2:
			d := (fr - 0.11) / 0.11
			half = float64(cw) * 0.7 * math.Sqrt(math.Max(0, 1-d*d*0.6))
		case fr < 0.27:
			half = float64(cw) * lerp(0.7, 1, (fr-0.2)/0.07)
		default:
			half = float64(cw) * (1 - 0.5*(fr-0.27)/0.73)
		}
		c := tombGold
		if fr < 0.32 && int(float64(y)/2)%2 == 0 {
			c = tombBlue // the headdress's stripes
		}
		if fr > 0.42 && fr < 0.62 && (y/2)%3 == 0 {
			c = tombRed // the collar's rows
		}
		m.rect(b, cx-int(half), top+y, cx+int(half)+1, top+y+1, c)
		m.set(b, cx-int(half), top+y, c.scale(0.6))
		m.set(b, cx+int(half), top+y, c.scale(0.6))
	}
	// The face, eyes and the crossed arms.
	fy := top + ch/7
	m.ellipse(b, float64(cx)+0.5, float64(fy+ch/14), float64(cw)*0.38, float64(ch)/10, tombGoldLit)
	m.rect(b, cx-cw/5-1, fy+ch/16, cx-cw/5+1, fy+ch/16+1, tombInk)
	m.rect(b, cx+cw/5, fy+ch/16, cx+cw/5+2, fy+ch/16+1, tombInk)
	ay := top + ch*2/3
	m.line(b, float64(cx-cw/2), float64(ay-3), float64(cx+cw/2), float64(ay+2), tombGoldLit)
	m.line(b, float64(cx+cw/2), float64(ay-3), float64(cx-cw/2), float64(ay+2), tombGoldLit)

	// Two torches in brackets on the wall.
	for i, tx := range []int{W / 6, W - W/6} {
		ty := m.floor - (m.floor-top)*3/5
		m.rect(b, tx, ty, tx+1, ty+5, rgb{28, 18, 10})
		m.rect(b, tx-1, ty+5, tx+2, ty+6, rgb{20, 14, 8})
		m.torch[i] = [2]int{tx, ty - 1}
	}
	m.crackX = W/2 + cw + max(4, W/12)
}

func (m *tomb) Render(dst *buffer.Buffer, t time.Duration) {
	if m.prepare(dst) {
		m.build()
	}
	if m.w == 0 || m.h == 0 {
		return
	}
	m.begin()
	px, s, W, H := m.px, t.Seconds(), m.pw, m.ph

	for i, tc := range m.torch {
		k := flicker(t, 11+i, 0.7)
		m.light(px, float64(tc[0])+0.5, float64(tc[1]), float64(max(10, H*2/5)), tombGlow, glow(t, 11+i))
		m.glyph(m.gl, tc[0], tc[1], '▴', tombFlame.scale(k))
	}

	// Dust drifting through the torchlight.
	for i := 0; i < 8; i++ {
		x := math.Mod(unit(i, 50)*float64(W)+s*(0.4+unit(i, 51)), float64(W))
		y := unit(i, 52)*float64(m.floor) + math.Sin(s*0.3+float64(i))*3
		if (int(s)+i)%4 != 0 {
			m.glyph(m.gl, int(x), int(y), '·', tombDust.scale(0.7))
		}
	}

	kind, in := episode(t, 30, 4, 61)
	switch kind {
	case 0: // a scarab crosses the floor
		if in > 2 && in < 26 {
			x := int((in - 2) / 24 * float64(W+6))
			m.sprite(px, x-3, m.floor+(H-m.floor)/2-1, tombScarabSprite, tombScarabPal, false)
		}
	case 1: // sand trickles from the ceiling and heaps on the floor
		if in < 14 {
			for y := 0; y < m.floor; y += 2 {
				if (y/2+int(s*10))%3 != 0 {
					m.glyph(m.gl, m.crackX, y+(int(s*10)%2), '.', tombDust.scale(0.6))
				}
			}
			heap := int(in / 3)
			m.rect(px, m.crackX-heap, m.floor, m.crackX+heap+1, m.floor+1, tombWall)
		}
	case 2: // a bat flutters across
		if in < 6 {
			x := int(in / 6 * float64(W+4))
			y := H/6 + int(math.Sin(in*5)*3)
			wing := '^'
			if int(in*8)%2 == 0 {
				wing = 'v'
			}
			m.glyph(m.gl, x, y, wing, rgb{10, 8, 8}.mix(tombDust, 0.2))
		}
	}
	m.compose(dst)
}

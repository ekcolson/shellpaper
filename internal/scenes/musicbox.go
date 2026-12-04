package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	mbxWall    = rgb{12, 8, 11}
	mbxWallPat = rgb{16, 10, 14}
	mbxDresser = rgb{16, 10, 7}
	mbxDressHi = rgb{24, 15, 10}
	mbxWood    = rgb{26, 14, 8}
	mbxWoodHi  = rgb{38, 22, 12}
	mbxWoodLo  = rgb{16, 9, 6}
	mbxInlay   = rgb{48, 36, 16}
	mbxVelvet  = rgb{30, 8, 14}
	mbxMirror  = rgb{14, 16, 20}
	mbxMirHi   = rgb{22, 26, 30}
	mbxBrass   = rgb{48, 36, 14}
	mbxBrassHi = rgb{66, 50, 20}
	mbxPin     = rgb{72, 64, 40}
	mbxSteel   = rgb{34, 36, 40}
	mbxSteelHi = rgb{54, 58, 62}
	mbxDancer  = rgb{58, 52, 56}
	mbxTutu    = rgb{56, 34, 44}
	mbxEyes    = rgb{6, 4, 6}
	mbxHair    = rgb{22, 14, 10}
	mbxCandle  = rgb{205, 150, 70}
	mbxGlow    = rgb{18, 12, 5}
)

// The ballerina turning, arms raised in a ring over her head: front, side,
// back, side. h is her hair, s skin, t the tutu.
var mbxDancerRows = [4][]string{
	{".#...#.", "..#.#..", "..hhh..", "..sss..", "...#...", "..###..", ".ttttt.", "ttttttt", "...#...", "...#...", "...#...", "..##..."},
	{"...##..", "...#...", "..hh...", "..hs...", "...#...", "...##..", "..ttt..", ".ttttt.", "...#...", "...##..", "...#.#.", "...#..."},
	{".#...#.", "..#.#..", "..hhh..", "..hhh..", "...#...", "..###..", ".ttttt.", "ttttttt", "...#...", "...#...", "...#...", "...##.."},
	{"..##...", "...#...", "...hh..", "...sh..", "...#...", "..##...", "..ttt..", ".ttttt.", "...#...", "..##...", ".#.#...", "...#..."},
}

// Stopped, facing you, with two dark eyes.
var mbxFacing = []string{".#...#.", "..#.#..", "..hhh..", "..ese..", "...#...", "..###..", ".ttttt.", "ttttttt", "...#...", "...#...", "...#...", "..##..."}

// Musicbox is an open music box on a dresser by candlelight: a pin cylinder
// turning and plucking a steel comb, a tiny dancer turning on a round mirror
// in a velvet bed, a mirror in the lid, and the wind-up key turning at the
// side. Now and then it winds down and the key turns by itself to wind it
// again, the dancer stops and turns to face you, or a second dancer shows
// in the mirror in the lid.
func Musicbox() compose.Backdrop { return &musicbox{} }

type musicbox struct {
	pix
	top    int
	box    [4]int // the box body: x0, y0, x1, y1
	lid    [4]int // the mirror in the lid
	cyl    [4]int // the pin cylinder
	comb   [3]int // x0, x1, y
	dancer [2]int // the dancer's feet
	key    [2]int
	candle [2]int
	n      int
}

func (m *musicbox) Interval() time.Duration { return time.Second / 10 }

func (m *musicbox) build() {
	b, W, H := m.base, m.pw, m.ph
	m.n = max(1, int(math.Round(float64(H)/45))) // the dancer, larger than most figures
	m.top = H * 74 / 100
	// Wallpaper: a faint repeating diamond.
	m.rect(b, 0, 0, W, m.top, mbxWall)
	for y := 0; y < m.top; y++ {
		for x := 0; x < W; x++ {
			if (x+y)%8 == 0 || (x-y+800)%8 == 0 {
				m.set(b, x, y, mbxWallPat)
			}
		}
	}
	m.rect(b, 0, m.top, W, H, mbxDresser)
	m.rect(b, 0, m.top, W, m.top+1, mbxDressHi)
	m.tex(b, 0, m.top, W, H, 0.2, 10, 1, 540)

	// The box body.
	bx0, bx1 := W*28/100, W*72/100
	by0, by1 := H*58/100, m.top+H/14
	m.box = [4]int{bx0, by0, bx1, by1}
	m.rect(b, bx0, by0, bx1, by1, mbxWood)
	m.rect(b, bx0, by0, bx1, by0+1, mbxWoodHi)
	m.rect(b, bx0, by1-1, bx1, by1, mbxWoodLo)
	m.tex(b, bx0, by0, bx1, by1, 0.15, 8, 1, 541)
	// An inlaid border on the front.
	fy := by0 + (by1-by0)/2
	m.rect(b, bx0+2, fy, bx1-2, fy+1, mbxInlay)
	m.rect(b, bx0+2, by1-3, bx1-2, by1-2, mbxInlay)
	m.rect(b, bx0+2, fy, bx0+3, by1-2, mbxInlay)
	m.rect(b, bx1-3, fy, bx1-2, by1-2, mbxInlay)

	// The open lid, tilted back, so it narrows toward its top edge; the
	// mirror set in it with a bevelled gilt frame.
	ly0 := H * 16 / 100
	for y := ly0; y < by0; y++ {
		in := int(float64(by0-y) * 0.12)
		m.rect(b, bx0+in, y, bx1-in, y+1, mbxWood)
		m.set(b, bx0+in, y, mbxWoodHi)
		m.set(b, bx1-in-1, y, mbxWoodLo)
	}
	m.rect(b, bx0+int(float64(by0-ly0)*0.12), ly0, bx1-int(float64(by0-ly0)*0.12), ly0+1, mbxWoodHi)
	m.lid = [4]int{bx0 + 3, ly0 + 3, bx1 - 3, by0 - 2}
	for y := m.lid[1]; y < m.lid[3]; y++ {
		in := int(float64(by0-y)*0.12) + 3
		f := float64(y-m.lid[1]) / float64(m.lid[3]-m.lid[1])
		m.rect(b, bx0+in, y, bx1-in, y+1, mbxMirHi.mix(mbxMirror, f))
		m.set(b, bx0+in-1, y, mbxInlay.scale(0.8))
		m.set(b, bx1-in, y, mbxInlay.scale(0.8))
	}
	m.line(b, float64(bx0+12), float64(m.lid[3]-3), float64(bx0+18), float64(m.lid[1]+4), mbxMirHi.scale(1.3))

	// Inside the box, seen from above the front edge: the velvet bed with
	// the dancer's little round mirror on the left, the works on the right.
	iy0, iy1 := by0+1, fy-1
	mid := (bx0 + bx1) / 2
	m.rect(b, bx0+2, iy0, mid, iy1, mbxVelvet)
	m.ellipse(b, float64(bx0+mid)/2, float64(iy0+iy1)/2+1, float64(mid-bx0)/4, 1.2, mbxMirHi)
	m.dancer = [2]int{(bx0 + mid) / 2, (iy0+iy1)/2 + 1}
	m.cyl = [4]int{mid + 2, iy0, bx1 - 4, iy0 + max(2, (iy1-iy0)/2)}
	m.rect(b, mid+1, iy0, bx1-2, iy1, mbxWoodLo)
	m.comb = [3]int{mid + 2, bx1 - 4, m.cyl[3]}

	// The key at the right side, the candle to the left on the dresser.
	m.key = [2]int{bx1 + 2, (by0 + fy) / 2}
	m.rect(b, bx1, m.key[1], bx1+2, m.key[1]+1, mbxBrass)
	m.candle = [2]int{W * 12 / 100, m.top - H/7}
	m.rect(b, m.candle[0]-1, m.candle[1]+1, m.candle[0]+2, m.top, rgb{40, 36, 30})
	m.rect(b, m.candle[0]-3, m.top-1, m.candle[0]+4, m.top+1, mbxBrass)
}

func (m *musicbox) Render(dst *buffer.Buffer, t time.Duration) {
	if m.prepare(dst) {
		m.build()
	}
	if m.w == 0 || m.h == 0 {
		return
	}
	m.begin()
	px, s, W, H := m.px, t.Seconds(), m.pw, m.ph
	kind, in := episode(t, 30, 4, 550)

	// The candle.
	c := m.candle
	m.light(px, float64(c[0]), float64(c[1]), float64(W)/3, mbxGlow, glow(t, 551))
	m.glyph(m.gl, c[0], c[1], '▴', mbxCandle.scale(flicker(t, 552, 0.7)))

	// How far the mechanism has turned. It slows to a stop when it winds
	// down, and then runs again after the key winds it.
	speed := 1.0
	keySpeed := 1.0
	if kind == 0 {
		switch {
		case in > 6 && in < 12:
			speed = 1 - (in-6)/6
			keySpeed = speed
		case in >= 12 && in < 16:
			speed, keySpeed = 0, 0
		case in >= 16 && in < 19:
			speed, keySpeed = 0, 6 // the key turns by itself, fast
		}
	}
	// Integrate the slow-down so the turn does not jump back.
	turn := s
	if kind == 0 && in > 6 {
		base := s - in + 6
		d := math.Min(in, 12) - 6
		turn = base + d - d*d/12
		if in > 19 {
			turn += in - 19
		}
	}

	// The pin cylinder: brass, with pins scrolling over it as it turns.
	cy := m.cyl
	m.rect(px, cy[0], cy[1], cy[2], cy[3], mbxBrass)
	m.rect(px, cy[0], cy[1], cy[2], cy[1]+1, mbxBrassHi)
	off := int(turn * 6)
	for x := cy[0]; x < cy[2]; x++ {
		for y := cy[1]; y < cy[3]; y++ {
			if (x-cy[0])%2 == 0 && hash(x*31+y+off, 553)%6 == 0 {
				m.set(px, x, y, mbxPin)
			}
		}
	}
	// The comb in front of it: steel teeth, one flicking bright when its pin
	// passes.
	cb := m.comb
	for x := cb[0]; x < cb[1]; x++ {
		col := mbxSteel
		if speed > 0 && hash(x*7+off, 554)%11 == 0 {
			col = mbxSteelHi
		}
		m.rect(px, x, cb[2], x+1, cb[2]+2, col)
	}

	// The key, turning: wide, then edge-on.
	k := m.key
	kph := int(s*keySpeed*2) % 2
	if keySpeed == 0 {
		kph = 0
	}
	if kph == 0 {
		m.rect(px, k[0]+1, k[1]-2, k[0]+2, k[1]+3, mbxBrassHi)
		m.rect(px, k[0], k[1]-2, k[0]+3, k[1]-1, mbxBrassHi)
		m.rect(px, k[0], k[1]+2, k[0]+3, k[1]+3, mbxBrassHi)
	} else {
		m.rect(px, k[0]+1, k[1]-2, k[0]+2, k[1]+3, mbxBrass)
	}

	// The dancer, turning with the mechanism.
	d := m.dancer
	frame := int(turn*3) % 4
	rows := mbxDancerRows[frame]
	if kind == 1 && in > 6 && in < 18 {
		rows = mbxFacing
	}
	// Sometimes a second dancer shows in the lid's mirror, pale, turning
	// out of step with her — and there is no one there to reflect.
	n := m.n
	l := m.lid
	if kind == 2 && in > 5 && in < 22 {
		ry := l[3] - 2 - len(rows)*n
		other := mbxDancerRows[(frame+1)%4]
		pale := rgb{30, 34, 38}
		ghost := map[byte]rgb{'#': pale, 't': pale.scale(0.8), 'h': pale.scale(0.6), 's': pale}
		m.spriteN(px, (l[0]+l[2])/2+4*n, ry, other, ghost, false, n)
	}

	pal := map[byte]rgb{'#': mbxDancer, 't': mbxTutu, 'h': mbxHair, 's': mbxDancer, 'e': mbxEyes}
	m.rect(px, d[0], d[1]-1, d[0]+1, d[1]+1, mbxBrass) // her spindle
	m.spriteN(px, d[0]-3*n, d[1]-1-len(rows)*n, rows, pal, false, n)
	_ = H
	m.compose(dst)
}

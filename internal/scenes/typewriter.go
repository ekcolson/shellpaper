package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	twWall    = rgb{14, 13, 13}
	twDesk    = rgb{28, 19, 12}
	twDeskHi  = rgb{36, 24, 15}
	twBody    = rgb{12, 12, 13}
	twBodyHi  = rgb{26, 26, 28}
	twChrome  = rgb{40, 40, 42}
	twKey     = rgb{30, 29, 27}
	twKeyRim  = rgb{8, 8, 8}
	twPlaten  = rgb{8, 8, 8}
	twPaper   = rgb{33, 31, 27}
	twInk     = rgb{14, 13, 14}
	twShade   = rgb{12, 26, 16}
	twShadeHi = rgb{20, 40, 24}
	twLampLit = rgb{30, 26, 14}
	twMug     = rgb{30, 18, 14}
	twSteam   = rgb{60, 60, 58}
	twBell    = rgb{150, 130, 70}
)

// Typewriter is a writer's desk late at night: an old typewriter under a
// green-shaded lamp, a page in the carriage filling line by line, the
// carriage stepping left with each word and returning with a ding, and a
// mug of coffee steaming beside it. Every so often a finished page rolls
// out and a fresh one goes in.
func Typewriter() compose.Backdrop { return &typewriter{} }

type typewriter struct {
	pix
	desk             int
	cx               int // the machine's centre
	bodyW            int
	carY             int // the platen's row
	paperW, paperTop int
	lamp             [2]int
	mug              [2]int
}

func (m *typewriter) Interval() time.Duration { return time.Second / 10 }

const twLineSecs = 6.0 // seconds to type a line

func (m *typewriter) build() {
	b, W, H := m.base, m.pw, m.ph
	m.desk = H - max(3, H/3)
	m.vgrad(b, 0, 0, W, m.desk, twWall.scale(0.7), twWall)
	m.tex(b, 0, 0, W, m.desk, 0.1, 10, 10, 2)
	m.rect(b, 0, m.desk, W, m.desk+1, twDeskHi)
	m.vgrad(b, 0, m.desk+1, W, H, twDesk, twDesk.scale(0.45))
	m.tex(b, 0, m.desk, W, H, 0.15, 18, 1, 3)

	// The machine: a body that widens toward the keys, keys in four rows,
	// the platen and its knobs on top.
	m.cx = W / 2
	m.bodyW = max(12, min(W/2, H*2))
	bh := max(6, (H-m.desk)+H/6)
	top := m.desk + (H-m.desk)/2 - bh
	for y := 0; y < bh; y++ {
		half := m.bodyW/2 - (bh-y)/3
		m.rect(b, m.cx-half, top+y, m.cx+half, top+y+1, twBody)
		m.set(b, m.cx-half, top+y, twBodyHi)
	}
	m.rect(b, m.cx-m.bodyW/2+bh/3, top, m.cx+m.bodyW/2-bh/3, top+1, twBodyHi)
	rows := 4
	for r := 0; r < rows; r++ {
		y := top + bh*2/5 + r*max(1, bh*3/5/rows)
		half := m.bodyW/2 - (bh-(y-top))/3 - 2
		for x := m.cx - half + r%2; x < m.cx+half; x += 2 {
			m.set(b, x, y, twKey)
			m.set(b, x, y+1, twKeyRim)
		}
	}
	// The space bar.
	m.rect(b, m.cx-m.bodyW/6, top+bh-1, m.cx+m.bodyW/6, top+bh, twKey)
	m.carY = top - 2
	m.paperW = max(8, m.bodyW*2/5)
	m.paperTop = max(1, m.carY-max(8, H/3))

	// The lamp on the left: a base, a stem and a green shade.
	lx := max(4, W/8)
	m.rect(b, lx-3, m.desk-1, lx+4, m.desk+1, twChrome.scale(0.6))
	m.rect(b, lx, m.desk-max(6, H/4), lx+1, m.desk-1, twChrome.scale(0.7))
	sy := m.desk - max(6, H/4)
	for y := 0; y < 4; y++ {
		m.rect(b, lx-2-y, sy-4+y, lx+3+y, sy-3+y, twShade)
	}
	m.rect(b, lx-5, sy-1, lx+6, sy, twShadeHi)
	m.lamp = [2]int{lx, sy}

	// The mug on the right.
	m.mug = [2]int{W - max(6, W/7), m.desk + 1}
	m.rect(b, m.mug[0]-3, m.mug[1]-5, m.mug[0]+3, m.mug[1]+1, twMug)
	m.rect(b, m.mug[0]+3, m.mug[1]-4, m.mug[0]+5, m.mug[1]-1, twMug.scale(0.8))
	m.rect(b, m.mug[0]-3, m.mug[1]-5, m.mug[0]+3, m.mug[1]-4, twMug.scale(0.6))
}

func (m *typewriter) Render(dst *buffer.Buffer, t time.Duration) {
	if m.prepare(dst) {
		m.build()
	}
	if m.w == 0 || m.h == 0 {
		return
	}
	m.begin()
	px, s, H := m.px, t.Seconds(), m.ph

	// The lamp's light on the desk and the machine, steady.
	m.light(px, float64(m.lamp[0]), float64(m.lamp[1]+2), float64(max(16, H*2/3)), twLampLit, 1)

	// Where the typing is: lines per page, the line, and how far along.
	lines := max(1, (m.carY-m.paperTop)/2)
	pageSecs := float64(lines) * twLineSecs
	ps := math.Mod(s, pageSecs+4) // four seconds to change the page
	line := int(ps / twLineSecs)
	along := math.Mod(ps, twLineSecs) / (twLineSecs - 1) // the last second returns
	if along > 1 {
		along = 1
	}
	if line >= lines {
		line, along = lines, 0
	}
	// The carriage moves left as the line fills: the paper moves with it.
	shift := int(along * float64(m.paperW-2))
	x0 := m.cx - 1 - shift
	pTop := m.paperTop
	if line >= lines { // the page rolls up and out, then a new one comes
		pTop -= int((ps - pageSecs) / 4 * float64(m.carY))
	}
	// The paper: the typed lines scroll up as the platen turns.
	for y := max(0, pTop); y < m.carY; y++ {
		m.rect(px, x0, y, x0+m.paperW, y+1, twPaper)
	}
	for l := 0; l <= line && l < lines; l++ {
		y := m.carY - 2 - (line-l)*2
		if y < max(0, pTop) {
			continue
		}
		n := m.paperW - 2
		if l == line {
			n = int(along * float64(n))
		}
		for x := 0; x < n; x++ {
			if hash(x/4+l*13, l+int(s/(pageSecs+4))*7)%6 != 0 {
				m.set(px, x0+1+x, y, twInk.mix(twPaper, 0.3))
			}
		}
	}
	// The platen and carriage, with knobs, over the paper.
	m.rect(px, x0-3, m.carY, x0+m.paperW+3, m.carY+2, twPlaten)
	m.rect(px, x0-5, m.carY, x0-3, m.carY+2, twChrome)
	m.rect(px, x0+m.paperW+3, m.carY, x0+m.paperW+5, m.carY+2, twChrome)
	m.rect(px, x0-3, m.carY+2, x0+m.paperW+3, m.carY+3, twChrome.scale(0.6))
	// A ding at the end of each line.
	if lt := math.Mod(ps, twLineSecs); line < lines && lt > twLineSecs-1.2 && lt < twLineSecs-0.7 {
		m.glyph(m.gl, x0+m.paperW+5, m.carY-2, '♪', twBell)
	}
	// A typebar strikes now and then while typing.
	if line < lines && int(s*7)%3 == 0 && along < 1 {
		m.glyph(m.gl, m.cx, m.carY+3, '╵', twChrome.scale(1.5))
	}

	// Steam off the coffee.
	for i := 0; i < 3; i++ {
		p := math.Mod(s*0.2+float64(i)/3, 1)
		x := m.mug[0] + int(math.Round(math.Sin(p*6+float64(i)*2)*1.5))
		y := m.mug[1] - 7 - int(p*float64(max(6, H/4)))
		m.glyph(m.gl, x, y, '~', twSteam.scale(0.8*(1-p)))
	}
	m.compose(dst)
}

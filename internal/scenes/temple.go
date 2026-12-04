package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	tplSkyTop  = rgb{4, 8, 14}
	tplSkyLow  = rgb{10, 18, 22}
	tplMoon    = rgb{54, 56, 48}
	tplStone   = rgb{26, 27, 21}
	tplStoneHi = rgb{34, 34, 26}
	tplStoneLo = rgb{15, 16, 12}
	tplStair   = rgb{30, 30, 24}
	tplJungle  = rgb{5, 12, 7}
	tplLeaf    = rgb{9, 20, 11}
	tplDoor    = rgb{6, 5, 4}
	tplFire    = rgb{40, 20, 6}
	tplFlame   = rgb{210, 140, 50}
	tplStar    = rgb{80, 86, 96}
	tplFly     = rgb{110, 120, 50}
	tplJaguar  = rgb{160, 150, 60}
	tplSmoke   = rgb{40, 44, 46}
)

// Temple is a stepped pyramid in the jungle at night: a moon over the
// treetops, torches burning at the foot of the stair and fire glowing in
// the shrine on top, and fireflies in the trees. Now and then smoke rises
// from the shrine, bats cross the moon, or a jaguar's eyes show in the
// undergrowth.
func Temple() compose.Backdrop { return &temple{} }

type temple struct {
	pix
	ground       int
	topY         int // the shrine's floor
	doorX, doorY int
	torches      [4][2]int
	nTorch       int
}

func (m *temple) Interval() time.Duration { return time.Second / 12 }

func (m *temple) build() {
	b, W, H := m.base, m.pw, m.ph
	m.ground = H - max(2, H/9)
	m.vgrad(b, 0, 0, W, m.ground, tplSkyTop, tplSkyLow)
	// Stars, in the base: they twinkle as glyphs in Render.
	// The moon, upper right.
	mr := float64(max(2, H/12))
	m.disc(b, float64(W)*0.8, float64(H)*0.16, mr, tplMoon)
	m.disc(b, float64(W)*0.8+mr*0.5, float64(H)*0.16-mr*0.2, mr*0.85, tplSkyTop.mix(tplSkyLow, 0.2))

	// The pyramid: steps narrowing upward, a stair down the middle.
	cx := W / 2
	steps := max(3, min(7, H/7))
	stepH := max(2, (m.ground-H/4)/(steps+1))
	baseHalf := min(W*2/5, (steps+1)*stepH*2)
	for i := 0; i < steps; i++ {
		y1 := m.ground - i*stepH
		y0 := y1 - stepH
		half := baseHalf - i*(baseHalf-baseHalf/5)/steps
		m.rect(b, cx-half, y0, cx+half, y1, tplStone)
		m.rect(b, cx-half, y0, cx+half, y0+1, tplStoneHi)
		m.rect(b, cx-half, y1-1, cx+half, y1, tplStoneLo)
		m.tex(b, cx-half, y0, cx+half, y1, 0.18, 3, 2, i)
	}
	m.topY = m.ground - steps*stepH
	stairHalf := max(2, baseHalf/7)
	for y := m.topY; y < m.ground; y++ {
		c := tplStair
		if (y-m.topY)%2 == 1 {
			c = tplStoneLo
		}
		m.rect(b, cx-stairHalf, y, cx+stairHalf, y+1, c)
	}
	m.rect(b, cx-stairHalf-1, m.topY, cx-stairHalf, m.ground, tplStoneLo)
	m.rect(b, cx+stairHalf, m.topY, cx+stairHalf+1, m.ground, tplStoneLo)
	// The shrine on top: walls, a roof comb and a dark door.
	sh := max(3, stepH*2)
	sw := max(4, baseHalf/4)
	m.rect(b, cx-sw, m.topY-sh, cx+sw, m.topY, tplStone)
	m.rect(b, cx-sw-1, m.topY-sh-1, cx+sw+1, m.topY-sh, tplStoneHi)
	m.rect(b, cx-sw/2, m.topY-sh-1-max(2, sh/2), cx+sw/2, m.topY-sh-1, tplStoneLo)
	m.doorX, m.doorY = cx, m.topY-1
	m.rect(b, cx-max(1, sw/3), m.topY-sh+1, cx+max(1, sw/3), m.topY, tplDoor)

	// Jungle on both sides: a ragged canopy line, darker below.
	for x := 0; x < W; x++ {
		d := math.Abs(float64(x-cx)) / float64(max(1, baseHalf))
		if d < 0.9 {
			continue
		}
		top := m.ground - int(float64(H)*(0.2+0.35*noise(float64(x)/7, 1, 9))*math.Min(1, (d-0.9)*5))
		m.vgrad(b, x, top, x+1, H, tplLeaf, tplJungle)
		for y := top; y < top+3 && y < H; y++ {
			if hash(x, y)%3 == 0 {
				m.set(b, x, y, tplLeaf.scale(1.3))
			}
		}
	}
	// Ground.
	m.vgrad(b, 0, m.ground, W, H, tplJungle.scale(1.2), tplJungle.scale(0.6))

	// Torches at the foot and halfway up the stair.
	m.nTorch = 0
	for _, p := range [][2]int{{cx - stairHalf - 2, m.ground - 1}, {cx + stairHalf + 1, m.ground - 1}, {cx - stairHalf - 2, m.topY + (m.ground-m.topY)/2}, {cx + stairHalf + 1, m.topY + (m.ground-m.topY)/2}} {
		m.rect(b, p[0], p[1]-3, p[0]+1, p[1], tplStoneLo.scale(0.7))
		m.torches[m.nTorch] = [2]int{p[0], p[1] - 4}
		m.nTorch++
	}
}

func (m *temple) Render(dst *buffer.Buffer, t time.Duration) {
	if m.prepare(dst) {
		m.build()
	}
	if m.w == 0 || m.h == 0 {
		return
	}
	m.begin()
	px, s, W, H := m.px, t.Seconds(), m.pw, m.ph

	// Stars, twinkling a step at a time.
	for i := 0; i < W/4; i++ {
		x, y := int(unit(i, 90)*float64(W)), int(unit(i, 91)*float64(m.topY))
		k := quantize(noise(s*0.6, float64(i), 3), 3)
		if p := m.get(m.base, x, y); k > 0 && p.b > p.g { // open sky only
			m.glyph(m.gl, x, y, '·', tplStar.scale(0.4+0.6*k))
		}
	}

	// Fire in the shrine, and the torches.
	m.light(px, float64(m.doorX)+0.5, float64(m.doorY), float64(max(5, H/6)), tplFire, glow(t, 31))
	for i := 0; i < m.nTorch; i++ {
		tc := m.torches[i]
		k := flicker(t, 32+i, 0.7)
		m.light(px, float64(tc[0])+0.5, float64(tc[1]), float64(max(5, H/7)), tplFire, glow(t, 32+i))
		m.glyph(m.gl, tc[0], tc[1], '▴', tplFlame.scale(k))
	}

	// Fireflies in the trees.
	for i := 0; i < 7; i++ {
		side := float64(i%2)*0.75 + 0.05
		x := int((side + 0.2*noise(s*0.1, float64(i), 7)) * float64(W))
		y := m.ground - int(float64(H)*0.25*noise(float64(i), s*0.1, 8))
		if math.Mod(s*0.7+unit(i, 9)*5, 3) < 1 {
			m.glyph(m.gl, x, y, '·', tplFly)
		}
	}

	kind, in := episode(t, 30, 4, 91)
	switch kind {
	case 0: // smoke rises from the shrine
		if in < 24 {
			for i := 0; i < 6; i++ {
				p := math.Mod(in*0.08+float64(i)/6, 1)
				x := m.doorX + int(math.Sin(p*6+in*0.3)*3*p)
				y := m.doorY - 4 - int(p*float64(m.doorY))
				m.glyph(m.gl, x, y, '~', tplSmoke.scale(1-p))
			}
		}
	case 1: // bats cross the sky
		if in < 8 {
			for j := 0; j < 3; j++ {
				x := int((in/8)*float64(W+20)) - j*5
				y := H/6 + j*2 + int(math.Sin(in*6+float64(j))*2)
				r := 'v'
				if int(in*8+float64(j))%2 == 0 {
					r = '^'
				}
				m.glyph(m.gl, W-x, y, r, rgb{6, 8, 10}.mix(tplStar, 0.25))
			}
		}
	case 2: // a jaguar's eyes in the undergrowth
		if in > 2 && in < 14 && int(in*2)%7 != 0 {
			x := W / 8
			m.glyph(m.gl, x, m.ground-3, '•', tplJaguar)
			m.glyph(m.gl, x+2, m.ground-3, '•', tplJaguar)
		}
	}
	m.compose(dst)
}

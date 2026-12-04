package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	mapTable   = rgb{22, 13, 8}
	mapTableHi = rgb{30, 18, 10}
	mapSea     = rgb{12, 18, 24}
	mapSeaDeep = rgb{8, 12, 18}
	mapLand    = rgb{22, 22, 13}
	mapLandHi  = rgb{27, 26, 16}
	mapCoast   = rgb{33, 30, 19}
	mapGrid    = rgb{20, 26, 32}
	mapRed     = rgb{70, 18, 14}
	mapBlue    = rgb{18, 34, 66}
	mapArrow   = rgb{80, 26, 18}
	mapCity    = rgb{120, 110, 80}
	mapBrass   = rgb{58, 44, 18}
	mapLamp    = rgb{12, 10, 4}
	mapPin     = rgb{150, 40, 30}
)

// WarMap is a general's map table under a hanging lamp: coastlines and
// hills on a dark chart, a grid, towns, the red and blue armies' blocks,
// and the arrows of an advance crawling across it. Now and then a block is
// pushed to a new position, a pin is set in a town, or the front pulses.
func WarMap() compose.Backdrop { return &warMap{} }

type warMap struct {
	pix
	x0, y0, x1, y1 int // the chart on the table
	routes         [3][4]float64
	towns          [8][2]int
	nTown          int
	units          [10][3]int // x, y, side
	nUnit          int
}

func (m *warMap) Interval() time.Duration { return time.Second / 10 }

func (m *warMap) land(x, y int) float64 {
	return noise(float64(x)/16, float64(y)/9, 41)*0.7 + noise(float64(x)/6, float64(y)/4, 42)*0.3
}

func (m *warMap) build() {
	b, W, H := m.base, m.pw, m.ph
	m.rect(b, 0, 0, W, H, mapTable)
	m.tex(b, 0, 0, W, H, 0.2, 14, 1, 7)
	m.x0, m.y0, m.x1, m.y1 = max(1, W/24), max(1, H/14), W-max(1, W/24), H-max(1, H/14)
	m.rect(b, m.x0-1, m.y0-1, m.x1+1, m.y1+1, mapTableHi)
	// Sea and land: land where the noise is high, hills where higher.
	for y := m.y0; y < m.y1; y++ {
		for x := m.x0; x < m.x1; x++ {
			v := m.land(x, y)
			var c rgb
			switch {
			case v > 0.62:
				c = mapLandHi
			case v > 0.5:
				c = mapLand
			case v > 0.47:
				c = mapCoast
			case v > 0.38:
				c = mapSea
			default:
				c = mapSeaDeep
			}
			m.set(b, x, y, c)
		}
	}
	// Contour lines on the hills.
	for y := m.y0; y < m.y1; y++ {
		for x := m.x0; x < m.x1; x++ {
			v := m.land(x, y)
			if v > 0.62 && math.Mod(v*40, 2) < 0.3 {
				m.set(b, x, y, mapLand.scale(0.8))
			}
		}
	}
	// The grid.
	gs := max(12, W/8)
	for x := m.x0 + gs; x < m.x1; x += gs {
		for y := m.y0; y < m.y1; y++ {
			m.blend(b, x, y, mapGrid, 0.35)
		}
	}
	for y := m.y0 + gs/2; y < m.y1; y += gs / 2 {
		for x := m.x0; x < m.x1; x++ {
			m.blend(b, x, y, mapGrid, 0.35)
		}
	}
	// A compass rose in the sea, bottom left.
	cx, cy := float64(m.x0+max(5, W/12)), float64(m.y1-max(5, H/6))
	r := float64(max(3, H/10))
	m.line(b, cx, cy-r, cx, cy+r, mapBrass)
	m.line(b, cx-r*1.2, cy, cx+r*1.2, cy, mapBrass)
	m.line(b, cx-r*0.5, cy-r*0.4, cx+r*0.5, cy+r*0.4, mapBrass.scale(0.6))
	m.line(b, cx-r*0.5, cy+r*0.4, cx+r*0.5, cy-r*0.4, mapBrass.scale(0.6))
	m.ring(b, cx, cy, r*0.7, r*0.6, 1, mapBrass.scale(0.7))

	// Towns on land, and the armies' blocks either side of a front.
	m.nTown, m.nUnit = 0, 0
	for i := 0; i < 400 && (m.nTown < len(m.towns) || m.nUnit < len(m.units)); i++ {
		x := m.x0 + 3 + int(unit(i, 1)*float64(max(1, m.x1-m.x0-6)))
		y := m.y0 + 3 + int(unit(i, 2)*float64(max(1, m.y1-m.y0-6)))
		if m.land(x, y) < 0.52 {
			continue
		}
		if i%3 == 0 && m.nTown < len(m.towns) {
			m.towns[m.nTown] = [2]int{x, y}
			m.nTown++
		} else if m.nUnit < len(m.units) {
			side := 0
			if x > W/2 {
				side = 1
			}
			m.units[m.nUnit] = [3]int{x, y, side}
			m.nUnit++
		}
	}
	for i := 0; i < m.nUnit; i++ {
		u := m.units[i]
		c := mapRed
		if u[2] == 1 {
			c = mapBlue
		}
		m.rect(b, u[0], u[1], u[0]+3, u[1]+2, c)
		m.set(b, u[0], u[1], c.scale(1.3))
	}
	// Routes of advance: from the red side toward the blue.
	for i := range m.routes {
		ax := float64(m.x0) + float64(m.x1-m.x0)*(0.2+0.1*float64(i))
		ay := float64(m.y0) + float64(m.y1-m.y0)*(0.25+0.25*float64(i))
		m.routes[i] = [4]float64{ax, ay, ax + float64(m.x1-m.x0)*0.35, ay + (unit(i, 5)-0.5)*float64(m.y1-m.y0)*0.3}
	}
}

func (m *warMap) Render(dst *buffer.Buffer, t time.Duration) {
	if m.prepare(dst) {
		m.build()
	}
	if m.w == 0 || m.h == 0 {
		return
	}
	m.begin()
	px, s, W, H := m.px, t.Seconds(), m.pw, m.ph

	// The lamp's pool of light, steady, on the middle of the chart.
	m.light(px, float64(W)/2, float64(H)*0.45, float64(max(W/2, H)), mapLamp, 1)

	kind, in := episode(t, 30, 4, 101)
	pulse := 0.0
	if kind == 2 && in < 8 {
		pulse = quantize(math.Sin(in/8*math.Pi), 3)
	}
	// Arrows crawl along their routes: a dashed line whose dashes march.
	step := int(s * 4)
	for i, r := range m.routes {
		dx, dy := r[2]-r[0], r[3]-r[1]
		n := int(math.Hypot(dx, dy))
		grow := math.Mod(s/40+float64(i)*0.3, 1)
		for j := 0; j < int(float64(n)*grow); j++ {
			if (j+step)%4 < 2 {
				f := float64(j) / float64(max(1, n))
				bow := math.Sin(f*math.Pi) * float64(n) * 0.12
				x := r[0] + dx*f - dy/float64(max(1, n))*bow
				y := r[1] + dy*f + dx/float64(max(1, n))*bow*0.5
				m.set(px, int(x), int(y), mapArrow.scale(0.8+0.4*pulse))
			}
		}
		// The arrowhead.
		f := grow
		bow := math.Sin(f*math.Pi) * float64(n) * 0.12
		hx := r[0] + dx*f - dy/float64(max(1, n))*bow
		hy := r[1] + dy*f + dx/float64(max(1, n))*bow*0.5
		m.glyph(m.gl, int(hx), int(hy), '►', mapArrow.scale(1.6))
	}
	// Towns.
	for i := 0; i < m.nTown; i++ {
		tw := m.towns[i]
		m.glyph(m.gl, tw[0], tw[1], '◦', mapCity.scale(0.7))
	}

	switch kind {
	case 0: // a block is pushed to a new square
		if m.nUnit > 0 && in > 3 && in < 27 {
			u := m.units[int(s/30)%m.nUnit]
			d := math.Min(1, (in-3)/4)
			nx := u[0] + int(d*8)
			c := mapRed
			if u[2] == 1 {
				c = mapBlue
				nx = u[0] - int(d*8)
			}
			m.rect(px, u[0], u[1], u[0]+3, u[1]+2, m.get(m.base, u[0]-1, u[1]-1))
			m.rect(px, nx, u[1], nx+3, u[1]+2, c.scale(1.2))
		}
	case 1: // a pin goes into a town
		if m.nTown > 0 && in > 2 && in < 26 {
			tw := m.towns[int(s/30)%m.nTown]
			m.glyph(m.gl, tw[0], tw[1], '•', mapPin)
			m.glyph(m.gl, tw[0], tw[1]-2, '╷', mapPin.scale(0.6))
		}
	}
	m.compose(dst)
}

package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	engWall    = rgb{12, 9, 8}
	engWallLo  = rgb{8, 6, 6}
	engFloor   = rgb{9, 8, 8}
	engBrass   = rgb{44, 32, 13}
	engBrassHi = rgb{54, 40, 16}
	engBrassLo = rgb{26, 18, 8}
	engTick    = rgb{14, 10, 6}
	engIron    = rgb{18, 18, 20}
	engIronHi  = rgb{28, 28, 30}
	engPipe    = rgb{30, 18, 12}
	engPipeHi  = rgb{44, 26, 16}
	engFace    = rgb{32, 30, 26}
	engNeedle  = rgb{70, 16, 12}
	engPaper   = rgb{50, 48, 42}
	engInk     = rgb{24, 22, 20}
	engSteam   = rgb{40, 40, 42}
	engLamp    = rgb{200, 150, 70}
	engGlow    = rgb{20, 14, 6}
	engBell    = rgb{150, 120, 50}
)

// Engine is a room-sized calculating engine: columns of brass number
// wheels, drawn as banded drums with tick marks, turning in a ripple from
// one column to the next; a crank turning at the side; steam pipes along
// the wall with gauges whose needles waver. Now and then it finishes a sum
// — a bell rings and a slip of paper curls out — a valve vents a jet of
// steam, or the gauges spike and the whole engine shudders.
func Engine() compose.Backdrop { return &engine{} }

type engine struct {
	pix
	floor       int
	frame       [4]int // the engine's frame: x0, y0, x1, y1
	cols, drums int
	dw, dh      int
	gauges      [3][3]float64
	crank       [3]float64
	valve       [2]int
	slot        [2]int
	bell        [2]int
	lamp        [2]int
}

func (e *engine) Interval() time.Duration { return time.Second / 10 }

func (e *engine) build() {
	b, W, H := e.base, e.pw, e.ph
	e.floor = H * 84 / 100
	e.vgrad(b, 0, 0, W, e.floor, engWallLo, engWall)
	for x := 0; x < W; x += max(8, W/10) { // panelling
		e.rect(b, x, 0, x+1, e.floor, engWallLo)
	}
	e.rect(b, 0, e.floor, W, H, engFloor)
	e.tex(b, 0, e.floor, W, H, 0.2, 4, 2, 500)

	// Steam pipes along the top of the wall, with a valve and gauges.
	py := H * 12 / 100
	e.rect(b, 0, py, W, py+2, engPipe)
	e.rect(b, 0, py, W, py+1, engPipeHi)
	for _, f := range []float64{0.06, 0.94} {
		x := int(f * float64(W))
		e.rect(b, x, py, x+2, e.floor, engPipe)
		e.rect(b, x, py, x+1, e.floor, engPipeHi)
	}
	e.valve = [2]int{W * 78 / 100, py}
	e.disc(b, float64(e.valve[0]), float64(py)-1, 2, engIronHi)
	gr := math.Max(2.5, float64(H)/18)
	for i, f := range []float64{0.2, 0.32, 0.68} {
		x, y := f*float64(W), float64(py)+gr+3
		e.gauges[i] = [3]float64{x, y, gr}
		e.line(b, x, float64(py+1), x, y-gr, engPipe)
		e.disc(b, x, y, gr+1, engBrassLo)
		e.disc(b, x, y, gr, engFace)
	}

	// The engine: a brass frame, columns of drums inside it.
	x0, x1 := W*22/100, W*78/100
	y0, y1 := H*34/100, e.floor
	e.frame = [4]int{x0, y0, x1, y1}
	e.rect(b, x0-2, y0-3, x1+2, y0, engBrassLo)
	e.rect(b, x0-2, y0-3, x1+2, y0-2, engBrassHi)
	e.rect(b, x0-2, y1-3, x1+2, y1, engBrassLo)
	e.rect(b, x0-2, y1-3, x1+2, y1-2, engBrassHi)
	e.cols = max(4, (x1-x0)/max(5, W/20))
	e.drums = 5
	e.dw = (x1 - x0) / e.cols
	e.dh = (y1 - 3 - y0) / e.drums
	for c := 0; c <= e.cols; c++ { // the iron spindles between columns
		x := x0 + c*e.dw - 1
		e.rect(b, x, y0, x+1, y1-3, engIron)
	}
	// The output slot and the bell on the frame.
	e.slot = [2]int{(x0 + x1) / 2, y1 - 3}
	e.rect(b, e.slot[0]-3, e.slot[1]+1, e.slot[0]+4, e.slot[1]+2, engTick)
	e.bell = [2]int{x1 - 4, y0 - 6}
	// A lamp on a bracket.
	e.lamp = [2]int{W * 12 / 100, H * 40 / 100}
	e.line(b, float64(W*6/100), float64(e.lamp[1]), float64(e.lamp[0]), float64(e.lamp[1]), engIron)
	// The crank at the right of the frame.
	e.crank = [3]float64{float64(x1) + float64(W)*0.06, float64((y0 + y1) / 2), math.Max(3, float64(H)/12)}
	e.line(b, float64(x1), e.crank[1], e.crank[0], e.crank[1], engIron)
	e.disc(b, e.crank[0], e.crank[1], 2, engIronHi)
}

func (e *engine) Render(dst *buffer.Buffer, t time.Duration) {
	if e.prepare(dst) {
		e.build()
	}
	if e.w == 0 || e.h == 0 {
		return
	}
	e.begin()
	px, s, W, H := e.px, t.Seconds(), e.pw, e.ph
	kind, in := episode(t, 30, 4, 501)
	shudder := kind == 2 && in > 6 && in < 10
	jig := 0
	if shudder {
		jig = int(s*10)%2*2 - 1
	}

	// The lamp.
	e.light(px, float64(e.lamp[0]), float64(e.lamp[1]), float64(H)/3, engGlow, glow(t, 502))
	e.glyph(e.gl, e.lamp[0], e.lamp[1], '•', engLamp.scale(flicker(t, 503, 0.85)))

	// The drums. A carry ripples along: each column turns for a moment
	// after the one to its right; each drum's turn is how far its ticks
	// have scrolled.
	f := e.frame
	for c := 0; c < e.cols; c++ {
		for d := 0; d < e.drums; d++ {
			// A drum's position: whole steps, from how many ripples have
			// passed it, lower drums turning less often.
			rip := s/1.8 - float64(e.cols-1-c)*0.12 - float64(d)*0.4
			steps := math.Floor(rip) + math.Floor(rip/float64(d+1))
			moving := rip-math.Floor(rip) < 0.25
			off := int(steps) * 2
			if moving {
				off++
			}
			// A wheel seen edge-on round its upright spindle: a band,
			// rounded (lit in the middle, dark at the sides), with notches
			// round its rim that slide sideways as it turns.
			x0 := f[0] + c*e.dw + jig
			yc := f[1] + d*e.dh + e.dh/2
			bh := max(2, e.dh/2)
			ww := e.dw - 1
			for i := 0; i < ww; i++ {
				u := (float64(i)+0.5)/float64(ww)*2 - 1 // -1..1 across the wheel
				lit := math.Sqrt(math.Max(0, 1-u*u))
				col := engBrassLo.mix(engBrassHi, lit)
				e.rect(px, x0+i, yc-bh/2, x0+i+1, yc+bh-bh/2, col)
				// Notches: evenly round the rim, crowding at the sides.
				ang := math.Asin(u) + float64(off)*0.35
				if math.Mod(ang+10*math.Pi, 0.7) < 0.22 && lit > 0.25 {
					e.rect(px, x0+i, yc-bh/2, x0+i+1, yc+bh-bh/2-1, engTick)
				}
			}
			e.rect(px, x0, yc-bh/2-1, x0+ww, yc-bh/2, engBrassLo.scale(0.6)) // its shadow edge
		}
	}

	// The crank turns, a quarter at a time.
	cr := e.crank
	a := math.Floor(s*4) * math.Pi / 4
	hx, hy := cr[0]+math.Cos(a)*cr[2], cr[1]+math.Sin(a)*cr[2]
	e.line(px, cr[0], cr[1], hx, hy, engIronHi)
	e.disc(px, math.Round(hx), math.Round(hy), 1, engBrassHi)

	// The gauges' needles waver; they spike when the engine shudders.
	for i, g := range e.gauges {
		v := 0.35 + 0.15*quantize(noise(s*0.6, float64(i), 504), 4)
		if kind == 2 && in > 5 && in < 11 {
			v = 0.95 - 0.04*float64(int(s*10)%2)
		}
		an := math.Pi*0.75 + v*math.Pi*1.5
		e.line(px, g[0], g[1], g[0]+math.Cos(an)*(g[2]-0.5), g[1]+math.Sin(an)*(g[2]-0.5), engNeedle)
	}

	switch kind {
	case 0: // the sum done: the bell rings and a slip of paper curls out
		if in > 6 && in < 9 {
			e.glyph(e.gl, e.bell[0]+int(s*10)%2, e.bell[1], '•', engBell)
		} else {
			e.set(px, e.bell[0], e.bell[1], engBrassHi)
		}
		if in > 8 && in < 26 {
			l := math.Min(float64(H)/6, (in-8)*2)
			x, y := e.slot[0]-2, e.slot[1]+2
			e.rect(px, x, y, x+5, y+int(l), engPaper)
			for k := 2; k < int(l)-1; k += 2 {
				e.rect(px, x+1, y+k, x+1+int(hash(k, 505)%4), y+k+1, engInk)
			}
			if l >= float64(H)/6 { // curling at the end
				e.rect(px, x+1, y+int(l), x+5, y+int(l)+1, engPaper.scale(0.7))
			}
		}
	case 1: // a valve vents a jet of steam
		if in > 5 && in < 13 {
			p := (in - 5) / 8
			q := math.Floor(in*5) / 5
			v := e.valve
			for j := 0; j < 6; j++ {
				age := math.Mod(q*1.5+float64(j)*0.17, 1)
				cx := float64(v[0]) + age*float64(W)*0.12
				cy := float64(v[1]) - 2 - age*float64(H)*0.08
				r := 1 + age*float64(H)/14
				for y := int(cy - r); y <= int(cy+r); y++ {
					for x := int(cx - r); x <= int(cx+r); x++ {
						d := math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy) / r
						if d < 1 {
							e.blend(px, x, y, engSteam, (1-d)*(1-age)*(1-p*0.5))
						}
					}
				}
			}
		}
	}
	e.compose(dst)
}

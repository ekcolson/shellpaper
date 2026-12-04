package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	subWall    = rgb{16, 12, 8}
	subWallLo  = rgb{10, 8, 6}
	subRivet   = rgb{34, 26, 12}
	subBrass   = rgb{44, 32, 13}
	subBrassHi = rgb{62, 46, 18}
	subSeaTop  = rgb{3, 10, 14}
	subSeaLow  = rgb{1, 4, 7}
	subBeam    = rgb{6, 14, 16}
	subSpeck   = rgb{60, 90, 90}
	subJelly   = rgb{16, 30, 36}
	subJellyHi = rgb{90, 140, 160}
	subJellyB  = rgb{36, 18, 34}
	subJellyBH = rgb{160, 90, 150}
	subPipe    = rgb{26, 20, 14}
	subDrip    = rgb{60, 80, 90}
	subFace    = rgb{30, 30, 26}
	subNeedle  = rgb{70, 16, 12}
	subLamp    = rgb{40, 140, 60}
	subEye     = rgb{30, 34, 22}
	subIris    = rgb{60, 54, 14}
	subPupil   = rgb{2, 2, 2}
	subLure    = rgb{110, 160, 100}
	subFish    = rgb{8, 12, 12}
	subTeeth   = rgb{50, 54, 50}
	subWreck   = rgb{7, 12, 14}
	subWreckHi = rgb{12, 20, 22}
)

// Submersible is the inside of a brass diving vessel, looking out through a
// big riveted porthole into the deep: a searchlight's beam slanting through
// the water, specks drifting in it, jellyfish pulsing past, a pipe dripping
// inside the cabin and gauges on the wall. Now and then a giant eye slides
// past the glass, an anglerfish's lure bobs in the dark and the fish shows
// for a moment, or a shipwreck passes through the beam.
func Submersible() compose.Backdrop { return &submersible{} }

type submersible struct {
	pix
	cx, cy, r float64 // the porthole
	pipeY     int
	gauge     [3]float64
	lamp      [2]int
	n         int
}

func (u *submersible) Interval() time.Duration { return time.Second / 10 }

func (u *submersible) inGlass(x, y int) bool {
	dx, dy := float64(x)+0.5-u.cx, float64(y)+0.5-u.cy
	return dx*dx+dy*dy < u.r*u.r
}

// put sets a pixel only if it is inside the glass.
func (u *submersible) put(x, y int, c rgb) {
	if u.inGlass(x, y) {
		u.set(u.px, x, y, c)
	}
}

func (u *submersible) build() {
	b, W, H := u.base, u.pw, u.ph
	u.n = u.scaleN()
	u.vgrad(b, 0, 0, W, H, subWall, subWallLo)
	// Riveted plates.
	ps := max(10, W/8)
	for x := 0; x < W; x += ps {
		u.rect(b, x, 0, x+1, H, subWallLo)
		for y := 3; y < H; y += 6 {
			u.set(b, x+2, y, subRivet)
		}
	}
	for y := max(1, H/3); y < H; y += max(1, H/3) {
		u.rect(b, 0, y, W, y+1, subWallLo)
	}

	// The porthole: the sea, a slanting beam, a brass ring with rivets.
	u.cx, u.cy = float64(W)*0.5, float64(H)*0.48
	u.r = math.Min(float64(W)*0.28, float64(H)*0.38)
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			if !u.inGlass(x, y) {
				continue
			}
			f := (float64(y) - (u.cy - u.r)) / (2 * u.r)
			c := subSeaTop.mix(subSeaLow, f)
			// The beam: from the top right, widening downward-left.
			bx := float64(x) - (u.cx + u.r*0.9) + (float64(y)-(u.cy-u.r))*0.8
			if w := 3 + (float64(y)-(u.cy-u.r))*0.25; math.Abs(bx) < w {
				c = c.mix(subBeam, 1-math.Abs(bx)/w)
			}
			u.set(b, x, y, c)
		}
	}
	u.ring(b, u.cx, u.cy, u.r+2, u.r+2, 3, subBrass)
	u.ring(b, u.cx, u.cy, u.r+0.5, u.r+0.5, 1, subBrassHi)
	for k := 0; k < 16; k++ {
		a := float64(k) / 16 * 2 * math.Pi
		u.set(b, int(u.cx+math.Cos(a)*(u.r+2)), int(u.cy+math.Sin(a)*(u.r+2)), subRivet.scale(1.4))
	}

	// A pipe along the top, a gauge and a lamp on the left wall.
	u.pipeY = H * 8 / 100
	u.rect(b, 0, u.pipeY, W, u.pipeY+2, subPipe)
	u.rect(b, W*70/100, u.pipeY-1, W*70/100+3, u.pipeY+3, subBrass) // a joint, which drips
	gr := math.Max(2.5, float64(H)/14)
	u.gauge = [3]float64{float64(W) * 0.12, float64(H) * 0.45, gr}
	u.disc(b, u.gauge[0], u.gauge[1], gr+1, subBrass)
	u.disc(b, u.gauge[0], u.gauge[1], gr, subFace)
	u.lamp = [2]int{W * 88 / 100, H * 30 / 100}
	u.rect(b, u.lamp[0]-1, u.lamp[1]-1, u.lamp[0]+2, u.lamp[1]+2, subBrass)
}

func (u *submersible) Render(dst *buffer.Buffer, t time.Duration) {
	if u.prepare(dst) {
		u.build()
	}
	if u.w == 0 || u.h == 0 {
		return
	}
	u.begin()
	px, s, W, H := u.px, t.Seconds(), u.pw, u.ph
	kind, in := episode(t, 30, 4, 520)
	r := u.r

	// Specks drifting slowly up and across: bright in the beam.
	q := math.Floor(s*3) / 3
	for i := 0; i < int(r); i++ {
		x := u.cx - r + math.Mod(unit(i, 521)*2*r+q*0.6, 2*r)
		y := u.cy + r - math.Mod(unit(i, 522)*2*r+q*(0.4+unit(i, 523)), 2*r)
		xi, yi := int(x), int(y)
		if !u.inGlass(xi, yi) {
			continue
		}
		if u.get(u.base, xi, yi).b > 12 {
			u.glyph(u.gl, xi, yi, '·', subSpeck)
		} else if i%3 == 0 {
			u.put(xi, yi, subSpeck.scale(0.25))
		}
	}

	// Two jellyfish drifting, their bells pulsing.
	for j := 0; j < 2; j++ {
		c, ch := subJelly, subJellyHi
		if j == 1 {
			c, ch = subJellyB, subJellyBH
		}
		p := math.Mod(s/40+float64(j)*0.5, 1)
		jx := u.cx - r*0.8 + p*r*1.6
		jy := u.cy + r*0.5 - p*r*1.1 + float64(j)*r*0.3
		pulse := quantize(0.5+0.5*math.Sin(s*2+float64(j)), 2)
		bw := (2.5 + pulse) * float64(u.n)
		for y := 0; y <= int(bw*0.8); y++ {
			hw := bw * math.Sqrt(1-math.Pow(float64(y)/(bw*0.8+0.1), 2))
			for x := -int(hw); x <= int(hw); x++ {
				u.put(int(jx)+x, int(jy)-y, c)
			}
		}
		for k := -1; k <= 1; k++ { // tentacles, waving
			for l := 1; l < int(3+bw); l++ {
				wv := int(math.Round(math.Sin(s*2+float64(l)*0.7+float64(k)) * 0.6))
				u.put(int(jx)+k*int(bw*0.6)+wv, int(jy)+l, c.scale(0.8))
			}
		}
		if u.inGlass(int(jx), int(jy)-1) {
			u.glyph(u.gl, int(jx), int(jy)-1, '·', ch.scale(0.6+0.4*pulse))
		}
	}

	// The drip from the pipe joint: falls every 3 s.
	dp := math.Mod(s, 3)
	dx := W*70/100 + 1
	if dp < 1 {
		y := u.pipeY + 3 + int(dp*dp*float64(H))
		if y < H {
			u.glyph(u.gl, dx, y, '·', subDrip)
		}
	} else {
		u.glyph(u.gl, dx, u.pipeY+3, '·', subDrip.scale(0.6))
	}

	// The gauge's needle: depth, wavering; the lamp blinks green.
	g := u.gauge
	an := math.Pi*0.75 + (0.6+0.05*quantize(noise(s*0.4, 0, 524), 3))*math.Pi*1.5
	u.line(px, g[0], g[1], g[0]+math.Cos(an)*(g[2]-0.5), g[1]+math.Sin(an)*(g[2]-0.5), subNeedle)
	if int(s)%2 == 0 {
		u.glyph(u.gl, u.lamp[0], u.lamp[1], '•', subLamp)
	}

	switch kind {
	case 0: // a giant eye slides past the glass
		if in > 3 && in < 21 {
			p := (in - 3) / 18
			ex := lerp(u.cx+r*1.8, u.cx-r*1.8, p)
			ey := u.cy + math.Sin(p*math.Pi)*r*0.1
			erx, ery := r*0.9, r*0.45
			look := math.Max(-1, math.Min(1, (u.cx-ex)/r)) * 0.25 // it watches the window
			for y := int(ey - ery); y <= int(ey+ery); y++ {
				for x := int(ex - erx); x <= int(ex+erx); x++ {
					dx, dy := (float64(x)-ex)/erx, (float64(y)-ey)/ery
					d := dx*dx + dy*dy
					if d > 1 {
						continue
					}
					c := subEye
					ix, iy := (float64(x)-ex)/erx-look, (float64(y)-ey)/ery
					if id := ix*ix*2.2 + iy*iy*0.9; id < 0.35 {
						c = subIris
						if math.Abs(ix) < 0.06 && math.Abs(iy) < 0.9 {
							c = subPupil // a slit
						}
					}
					if d > 0.82 {
						c = c.scale(0.6) // the lid's edge
					}
					u.put(x, y, c)
				}
			}
		}
	case 1: // a lure bobs in the dark; for a moment the fish shows
		if in > 3 && in < 24 {
			lx := u.cx - r*0.35 + math.Sin(in*0.5)*r*0.15
			ly := u.cy + r*0.35 + math.Sin(in*1.3)*2
			if in > 12 && in < 15 { // the angler, under its lure
				fx, fy := lx+3, ly+float64(4*u.n)
				for y := -int(3 * float64(u.n)); y <= int(3*float64(u.n)); y++ {
					for x := -int(5 * float64(u.n)); x <= int(5*float64(u.n)); x++ {
						if float64(x*x)/25+float64(y*y)/9 < float64(u.n*u.n) {
							u.put(int(fx)+x, int(fy)+y, subFish)
						}
					}
				}
				for k := 0; k < 5*u.n; k += 2 { // its teeth
					u.put(int(fx)-4*u.n+k, int(fy), subTeeth)
				}
				u.line(px, lx, ly, fx-2, fy-2, subFish)
			}
			if u.inGlass(int(lx), int(ly)) {
				u.glyph(u.gl, int(lx), int(ly), '•', subLure.scale(flicker(t, 525, 0.6)))
			}
		}
	case 2: // a shipwreck passes slowly through the beam
		if in > 2 && in < 28 {
			p := (in - 2) / 26
			wx := lerp(u.cx+r*1.5, u.cx-r*2.5, p)
			wy := u.cy + r*0.55
			hl := r * 1.2
			for x := 0; x < int(hl); x++ {
				f := float64(x) / hl
				top := wy - r*0.2*math.Sin(f*math.Pi)*0.7 - f*r*0.08 // tilted, broken
				for y := int(top); y < int(wy+r*0.15); y++ {
					c := subWreck
					if y == int(top) {
						c = subWreckHi
					}
					u.put(int(wx)+x, y, c)
				}
			}
			mx := int(wx + hl*0.4)
			for y := int(wy - r*0.75); y < int(wy-r*0.1); y++ { // a broken mast
				u.put(mx+(int(wy)-y)/6, y, subWreck)
			}
		}
	}
	u.compose(dst)
}

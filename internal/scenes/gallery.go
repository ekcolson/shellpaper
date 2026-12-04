package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	galWall    = rgb{17, 13, 16}
	galPanel   = rgb{12, 9, 11}
	galCeil    = rgb{8, 7, 8}
	galFloor   = rgb{14, 10, 8}
	galFloorHi = rgb{19, 14, 10}
	galEnd     = rgb{9, 8, 10}
	galGilt    = rgb{44, 34, 14}
	galCanvas  = rgb{10, 9, 8}
	galFace    = rgb{34, 27, 22}
	galCoat    = rgb{6, 6, 8}
	galPane    = rgb{18, 23, 32}
	galMullion = rgb{8, 8, 10}
	galMoon    = rgb{30, 36, 48}
	galSteel   = rgb{30, 31, 34}
	galSteelHi = rgb{42, 43, 47}
	galSteelLo = rgb{17, 17, 20}
	galPlume   = rgb{40, 12, 12}
	galBlade   = rgb{46, 48, 52}
	galVisorEy = rgb{140, 32, 26}
	galGhost   = rgb{34, 40, 48}
	galEye     = rgb{150, 130, 60}
	galDust    = rgb{70, 76, 90}
)

// A suit of armour standing with a sword point down, its gauntlets on the
// pommel: lit from the windows on the right ('h'), in shadow on the left
// ('s'). Its visor is raised: 'o' is the dark inside the helm.
var galArmour = []string{
	".....p.....",
	"....ppp....",
	"....s#h....",
	"...ss#hh...",
	"...ooooo...",
	"...ooooo...",
	"...ss#hh...",
	"....s#h....",
	".sss#h#hhh.",
	"ssss#h#hhhh",
	"ss.s#h#h.hh",
	"s#.s#h#h.#h",
	"s#.ss#hh.#h",
	".#s.s#h.h#.",
	"..ggsbhgg..",
	"..bbbbbbb..",
	"..s#.b.#h..",
	"..s#.b.#h..",
	"..ss.b.hh..",
	"..s#.b.#h..",
	"..s#.b.#h..",
	".sss.b.hhh.",
}

var galArmourPal = map[byte]rgb{
	'#': galSteel, 'h': galSteelHi, 's': galSteelLo, 'p': galPlume,
	'o': rgb{5, 5, 7}, 'g': galSteel.mix(galSteelHi, 0.5), 'b': galBlade,
}

// Gallery is a long portrait gallery by moonlight, seen down its length:
// gilt-framed portraits along the left wall, tall windows on the right
// throwing pale bars across the floor, and a suit of armour at the far end.
// Dust turns in the moonlight, and the bars fade and return as clouds pass
// the moon. Now and then a portrait's eyes move, a figure walks through the
// bars of light and casts no shadow, or the armour's visor creaks shut.
func Gallery() compose.Backdrop { return &gallery{} }

type gallery struct {
	pix
	vx, vy, ew, eh float64
	bars           []float32 // moonlight on each floor pixel, 0..1
	eyes           [2][2]int // the nearest portrait's eyes
	armour         [2]int
}

const galFar = 10.0 // the end wall's distance, in the gallery's units

func (g *gallery) Interval() time.Duration { return time.Second / 10 }

func (g *gallery) build() {
	b, W, H := g.base, g.pw, g.ph
	g.vx, g.vy = float64(W)*0.5, float64(H)*0.42
	g.ew, g.eh = math.Max(3, float64(W)*0.09), math.Max(2, float64(H)*0.17)
	g.bars = make([]float32, W*H)

	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			ux := (float64(x) + 0.5 - g.vx) / g.ew
			uy := (float64(y) + 0.5 - g.vy) / g.eh
			ax, ay := math.Abs(ux), math.Abs(uy)
			if ax <= 1 && ay <= 1 { // the end wall
				g.set(b, x, y, galEnd)
				continue
			}
			var c rgb
			if ax > ay { // a side wall
				d := ax
				z := galFar / d
				v := uy / ax // -1 ceiling .. 1 floor
				fade := math.Min(1, 0.45+2.5/z)
				if ux < 0 { // left: panelling and portraits
					c = galWall
					if v > 0.45 {
						c = galPanel
					}
					zz := math.Mod(z, 2.4)
					if z > 1.2 && zz > 0.4 && zz < 1.8 && v > -0.62 && v < 0.2 {
						lz, lv := (zz-0.4)/1.4, (v+0.62)/0.82
						edge := math.Min(math.Min(lz, 1-lz)*1.4/0.12, math.Min(lv, 1-lv)*0.82/0.1)
						switch {
						case edge < 1:
							c = galGilt
						default:
							c = galCanvas
							fx, fy := (lz-0.5)/0.22, (lv-0.42)/0.2
							if fx*fx+fy*fy < 1 {
								c = galFace
							} else if lv > 0.62 && math.Abs(lz-0.5) < 0.4 {
								c = galCoat
							}
						}
					}
				} else { // right: tall windows
					c = galWall
					zz := math.Mod(z, 2.4)
					if zz > 0.7 && zz < 1.7 && v > -0.75 && v < 0.4 {
						c = galPane
						if math.Abs(zz-1.2) < 0.05 || math.Abs(v+0.17) < 0.03*d {
							c = galMullion
						}
					}
				}
				c = c.scale(fade)
			} else if uy < 0 { // the ceiling, beamed
				z := galFar / ay
				c = galCeil
				if math.Mod(z, 1.2) < 0.15 {
					c = galCeil.scale(1.6)
				}
			} else { // the floor: boards, and where the moon falls
				z := galFar / ay
				h := ux / ay // -1 left wall .. 1 right wall
				c = galFloor
				if int(math.Floor(h*6))%2 == 0 {
					c = galFloorHi
				}
				c = c.scale(math.Min(1, 0.45+2.5/z))
				zz := math.Mod(z-(1-h)*0.9+24, 2.4)
				if zz > 0.7 && zz < 1.7 && z > 1 {
					g.bars[y*W+x] = float32(math.Min(1, 0.4+1.5/z))
				}
			}
			g.set(b, x, y, c)
		}
	}
	g.tex(b, 0, 0, W, H, 0.08, 3, 3, 81)

	// The nearest portrait whose middle is on screen, and its eyes,
	// projected from where it hangs.
	near := 3.5
	for k := 0; k < 5; k++ {
		z := float64(k)*2.4 + 1.1
		if z > 1.2 && g.vx-galFar/z*g.ew >= 4 {
			near = z
			break
		}
	}
	d := galFar / near
	lv := -0.62 + 0.82*0.4
	ey := g.vy + lv*d*g.eh
	ex := g.vx - d*g.ew
	g.eyes = [2][2]int{{int(ex) - 1, int(ey)}, {int(ex) + 1, int(ey)}}

	// The armour at the far end, on the floor.
	floor := int(g.vy + g.eh)
	g.armour = [2]int{int(g.vx) - 5, floor - 2 - len(galArmour)}
	g.rect(b, int(g.vx)-6, floor-2, int(g.vx)+7, floor, galSteelLo.scale(0.9)) // a plinth
	g.rect(b, int(g.vx)-6, floor-2, int(g.vx)+7, floor-1, galSteelLo.scale(1.3))
	g.sprite(b, g.armour[0], g.armour[1], galArmour, galArmourPal, false)
}

func (g *gallery) Render(dst *buffer.Buffer, t time.Duration) {
	if g.prepare(dst) {
		g.build()
	}
	if g.w == 0 || g.h == 0 {
		return
	}
	g.begin()
	px, s, W, H := g.px, t.Seconds(), g.pw, g.ph
	kind, in := episode(t, 30, 4, 251)

	// Moonlight on the floor, dimming as clouds pass: a step every few
	// seconds.
	moon := 0.5 + 0.5*quantize(noise(math.Floor(s/3)*0.4, 1, 252), 2)
	for i, k := range g.bars {
		if k > 0 {
			px[i] = px[i].mix(galMoon, float64(k)*0.6*moon)
		}
	}

	// Dust turning in the moonlight on the right.
	for i := 0; i < 10; i++ {
		p := math.Mod(s*0.03+unit(i, 253), 1)
		x := int(float64(W) * (0.62 + 0.3*unit(i, 254) + 0.04*math.Sin(s*0.3+float64(i))))
		y := int(float64(H) * (0.15 + 0.7*p))
		if int(s*0.7+float64(i))%4 != 0 {
			g.glyph(g.gl, x, y, '·', galDust.scale(0.5+0.4*moon))
		}
	}

	switch kind {
	case 0: // the portrait's eyes move
		if in > 3 && in < 21 {
			off := []int{0, -1, 0, 1}[int(in/1.5)%4]
			for _, e := range g.eyes {
				g.glyph(g.gl, e[0]+off, e[1], '•', galEye)
			}
		}
	case 1: // a figure walks across through the bars, and casts no shadow
		if in > 4 && in < 18 {
			p := (in - 4) / 14
			z := 4.0
			d := galFar / z
			h := lerp(0.85, -0.85, p)
			fx := g.vx + h*d*g.ew
			fy := g.vy + d*g.eh
			fh := d * g.eh * 1.1
			step := math.Abs(math.Sin(in * 3))
			g.disc(px, fx, fy-fh+fh*0.09, fh*0.09, galGhost)
			for y := int(fy - fh*0.8); y < int(fy); y++ {
				f := (float64(y) - (fy - fh*0.8)) / (fh * 0.8)
				half := fh*0.1 + fh*0.12*f
				for x := int(fx - half); x <= int(fx+half); x++ {
					g.blend(px, x, y, galGhost, 0.55+0.2*step)
				}
			}
		}
	case 2: // the visor creaks shut, and something looks out through the slit
		a := g.armour
		if in > 6 {
			shut := int(math.Min(5, (in-6)*2))
			for i := 0; i < shut; i++ {
				c := galSteel
				if i == 0 {
					c = galSteelLo
				} else if i >= 3 {
					c = galSteelHi
				}
				g.set(px, a[0]+3+i, a[1]+4, c)
			}
		}
		if in > 9 && in < 16 && int(in*2)%7 != 0 {
			g.glyph(g.gl, a[0]+4, a[1]+5, '·', galVisorEy)
			g.glyph(g.gl, a[0]+6, a[1]+5, '·', galVisorEy)
		}
	}
	g.compose(dst)
}

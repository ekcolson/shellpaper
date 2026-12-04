package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	catStone = rgb{21, 19, 16}
	catRib   = rgb{28, 25, 20}
	catNiche = rgb{10, 9, 7}
	catBone  = rgb{30, 27, 21}
	catFloor = rgb{16, 14, 11}
	catSeam  = rgb{9, 8, 6}
	catTorch = rgb{48, 24, 6}
	catFlame = rgb{210, 140, 50}
	catDrip  = rgb{60, 74, 80}
	catRat   = rgb{12, 10, 9}
	catWisp  = rgb{50, 70, 80}
)

var catRatSprite = []string{
	"..##...",
	"######.",
	"#######",
	"..#..#.",
}

var catRatPal = map[byte]rgb{'#': catRat}

// Catacombs is a vaulted passage under a city: walls of niches stacked with
// skulls, stone ribs receding into the dark, and torches in brackets along
// the way. Water drips from the vault. Now and then a rat runs across, a
// pale wisp drifts far down the passage, or the torches lean in a draught.
func Catacombs() compose.Backdrop { return &catacombs{} }

type catacombs struct {
	pix
	cx, cy, sc float64
	torches    [4][2]int
	nTorch     int
	floorY     int
}

func (c *catacombs) Interval() time.Duration { return time.Second / 10 }

// The passage: walls at x = ±1, floor at y = +0.8, a round vault of radius
// 1 springing from y = -0.2; z is the distance along it.
const (
	catFloorY = 0.8
	catSpring = -0.2
)

var catTorchZ = [...]float64{1.6, 3.2, 5.6, 8.8}

func (c *catacombs) build() {
	b, W, H := c.base, c.pw, c.ph
	c.cx, c.cy = float64(W)/2, float64(H)*0.42
	c.sc = math.Min(float64(W)/2.1, float64(H)*0.62)
	// Torches in the world: alternate sides.
	var tw [len(catTorchZ)][3]float64
	for i, z := range catTorchZ {
		side := 1.0
		if i%2 == 1 {
			side = -1
		}
		tw[i] = [3]float64{side * 0.97, -0.05, z}
	}
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			u := (float64(x) + 0.5 - c.cx) / c.sc
			v := (float64(y) + 0.5 - c.cy) / c.sc
			z, kind := math.Inf(1), 0 // 0 wall, 1 floor, 2 vault
			if u != 0 {
				z = 1 / math.Abs(u)
			}
			if v > 0 && catFloorY/v < z {
				z, kind = catFloorY/v, 1
			}
			if kind == 0 && v*z < catSpring { // above the spring: the vault
				a := u*u + v*v
				bq := -2 * v * catSpring
				cq := catSpring*catSpring - 1
				z, kind = (-bq+math.Sqrt(bq*bq-4*a*cq))/(2*a), 2
			}
			wx, wy := u*z, v*z
			fog := 1 / (1 + z*z*0.06)
			var col rgb
			switch kind {
			case 1: // flagstones
				col = catFloor
				if math.Mod(z*2, 1) < 0.08 || math.Mod(wx*2+10, 1) < 0.06 {
					col = catSeam
				}
			case 2: // the vault, with ribs
				col = catStone.scale(0.85)
				if math.Mod(z, 2) < 0.18 {
					col = catRib
				}
			default: // niches of skulls between the ribs
				col = catStone
				zf := math.Mod(z, 2)
				switch {
				case zf < 0.18:
					col = catRib
				case wy > -0.1 && wy < 0.7 && zf > 0.3 && zf < 1.9:
					band := math.Mod((wy+0.1)/0.16, 1)
					if band > 0.18 {
						col = catNiche
						// Skulls: round heads with dark eyes, in rows.
						sz := math.Mod(zf*7, 1)
						sb := (band - 0.18) / 0.82
						dx, dy := (sz-0.5)/0.4, (sb-0.55)/0.42
						if dx*dx+dy*dy < 1 {
							col = catBone
							if dy > -0.4 && dy < 0.05 && math.Abs(math.Abs(dx)-0.38) < 0.2 {
								col = catNiche
							}
						}
					}
				}
			}
			// Torchlight, baked: falls off with the distance to each torch.
			lit := 0.0
			for _, t := range tw {
				d := (wx-t[0])*(wx-t[0]) + (wy-t[1])*(wy-t[1]) + (z-t[2])*(z-t[2])
				lit += 0.5 / (1 + d*3)
			}
			col = col.scale(fog * (0.55 + 0.45*fog))
			col = rgb{col.r + catTorch.r*lit*fog, col.g + catTorch.g*lit*fog, col.b + catTorch.b*lit*fog}
			c.set(b, x, y, col)
		}
	}
	c.tex(b, 0, 0, W, H, 0.12, 2, 2, 7)
	// Where the torches show on screen.
	c.nTorch = 0
	for _, t := range tw {
		sx := c.cx + t[0]/t[2]*c.sc
		sy := c.cy + t[1]/t[2]*c.sc
		if sx >= 0 && sx < float64(W) && sy >= 0 && sy < float64(H) {
			c.torches[c.nTorch] = [2]int{int(sx), int(sy)}
			c.nTorch++
			c.set(b, int(sx), int(sy)+1, catSeam)
		}
	}
	c.floorY = int(c.cy + catFloorY/1.4*c.sc)
}

func (c *catacombs) Render(dst *buffer.Buffer, t time.Duration) {
	if c.prepare(dst) {
		c.build()
	}
	if c.w == 0 || c.h == 0 {
		return
	}
	c.begin()
	px, s, W := c.px, t.Seconds(), c.pw
	kind, in := episode(t, 30, 4, 151)

	lean := 0
	if kind == 3 && in < 4 {
		lean = 1
	}
	for i := 0; i < c.nTorch; i++ {
		tc := c.torches[i]
		k := flicker(t, 40+i, 0.65)
		c.glyph(c.gl, tc[0]+lean, tc[1], '▴', catFlame.scale(k*(1-0.15*float64(i))))
	}

	// A drop falls from the vault every three seconds, near the front.
	if p := math.Mod(s, 3) / 3; p < 0.4 {
		x := int(c.cx - c.sc*0.35)
		y0 := int(c.cy - c.sc*0.9)
		y := y0 + int(p/0.4*float64(c.floorY-y0))
		c.glyph(c.gl, x, max(0, y), '\'', catDrip)
	} else if p < 0.5 {
		c.glyph(c.gl, int(c.cx-c.sc*0.35), c.floorY, '-', catDrip.scale(0.7))
	}

	switch kind {
	case 0: // a pale wisp drifts far down the passage
		if in > 2 && in < 26 {
			x := int(c.cx + math.Sin(in*0.4)*c.sc*0.08)
			y := int(c.cy + math.Sin(in*0.9)*2)
			c.glyph(c.gl, x, y, '∘', catWisp.scale(0.6+0.3*math.Sin(in)))
		}
	case 1: // a rat runs across the floor
		if in < 3 {
			x := int(in/3*float64(W+14)) - 7
			c.sprite(px, x, c.ph-5, catRatSprite, catRatPal, false)
		}
	}
	c.compose(dst)
}

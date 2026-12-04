package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	frgWall    = rgb{11, 9, 9}
	frgWallLo  = rgb{6, 5, 6}
	frgPillar  = rgb{16, 13, 12}
	frgPillHi  = rgb{24, 18, 14}
	frgFloor   = rgb{9, 7, 7}
	frgIron    = rgb{20, 20, 24}
	frgIronHi  = rgb{34, 32, 36}
	frgMolten  = rgb{70, 26, 6}
	frgMoltHi  = rgb{96, 42, 8}
	frgGlow    = rgb{28, 10, 2}
	frgCoal    = rgb{40, 12, 4}
	frgBlade   = rgb{80, 30, 8}
	frgWood    = rgb{20, 13, 8}
	frgLeather = rgb{26, 15, 10}
	frgSpark   = rgb{205, 125, 40}
	frgSteam   = rgb{46, 44, 44}
	frgRune    = rgb{70, 60, 22}
	frgWater   = rgb{8, 12, 16}
)

// Forge is a dwarven forge deep under a mountain: carved stone pillars, an
// anvil with a glowing blade on it, a hearth of coals with bellows pumping,
// and a channel of molten metal running across the floor. A hammer rises
// and falls on the blade, throwing sparks. Now and then the blade is
// plunged into the quench barrel in a billow of steam, a rune on the anvil
// lights and fades, or the molten channel surges and the room flushes
// orange.
func Forge() compose.Backdrop { return &forge{} }

type forge struct {
	pix
	floor, chanY int
	anvil        [4]int // x0, y0 (top), x1, y1
	hearth       [2]int // centre of the coals
	barrel       [3]int // x0, y0, x1
	smith        [2]float64
	pivot        [2]float64
	hlen         float64
	strikeA      float64 // the hammer's angle on the anvil
	n            int     // sprite block size
}

func (f *forge) Interval() time.Duration { return time.Second / 10 }

func (f *forge) build() {
	b, W, H := f.base, f.pw, f.ph
	f.floor = H * 72 / 100
	f.n = f.scaleN()
	f.vgrad(b, 0, 0, W, f.floor, frgWallLo, frgWall)
	f.tex(b, 0, 0, W, f.floor, 0.25, 7, 3, 301)
	// Courses of stone in the wall.
	for y := 4; y < f.floor; y += max(3, H/12) {
		f.rect(b, 0, y, W, y+1, frgWallLo)
	}
	// Carved pillars, with a rim of light on the side toward the hearth.
	pw := max(3, W/22)
	for _, fx := range []float64{0.08, 0.34, 0.66, 0.92} {
		x := int(fx*float64(W)) - pw/2
		f.rect(b, x, 0, x+pw, f.floor, frgPillar)
		f.rect(b, x, 0, x+1, f.floor, frgPillHi)
		for y := 3; y < f.floor; y += max(4, H/9) { // carved bands
			f.rect(b, x, y, x+pw, y+1, frgPillar.scale(0.6))
		}
		f.rect(b, x-1, f.floor-3, x+pw+1, f.floor, frgPillHi.scale(0.8))
	}
	f.vgrad(b, 0, f.floor, W, H, frgFloor.scale(1.2), frgFloor.scale(0.7))
	f.tex(b, 0, f.floor, W, H, 0.2, 5, 2, 302)

	// The molten channel across the floor.
	f.chanY = f.floor + (H-f.floor)*45/100
	ch := max(1, H/40)
	f.rect(b, 0, f.chanY-1, W, f.chanY+ch+1, frgIron.scale(0.6))
	f.rect(b, 0, f.chanY, W, f.chanY+ch, frgMolten)

	// The hearth on the left: a stone hood and coals, with bellows.
	hx, hy := W*18/100, f.floor-1
	f.hearth = [2]int{hx, hy - 1}
	hw := max(6, W/9)
	f.rect(b, hx-hw/2-1, hy-2, hx+hw/2+1, hy+2, frgPillar)
	f.rect(b, hx-hw/2, hy-2, hx+hw/2, hy, frgCoal)
	for i := 0; i < H/5; i++ { // the hood, narrowing upward
		w := hw/2 + 2 - i/2
		if w < 2 {
			w = 2
		}
		f.rect(b, hx-w, hy-4-i, hx+w, hy-3-i, frgPillar.scale(0.8))
	}

	// The anvil, centre right of middle.
	ax, aw := W*52/100, 13*f.n
	ay := f.floor - 8*f.n
	f.anvil = [4]int{ax - aw/2, ay, ax + aw/2, f.floor + 2}
	f.rect(b, ax-aw/2, ay, ax+aw/2, ay+2, frgIronHi)           // face
	f.rect(b, ax-aw/2-3, ay, ax-aw/2, ay+1, frgIron)           // horn
	f.rect(b, ax-aw/4, ay+2, ax+aw/4, f.floor, frgIron)        // waist
	f.rect(b, ax-aw/3, f.floor-1, ax+aw/3, f.floor+2, frgIron) // foot
	f.rect(b, ax-aw/2+1, f.floor+2, ax+aw/2-1, f.floor+4, frgWood)

	// The quench barrel, right.
	bx, bw := max(W*76/100, ax+aw/2+16*f.n), 7*f.n
	by := f.floor - 9*f.n
	f.barrel = [3]int{bx, by, bx + bw}
	f.rect(b, bx, by, bx+bw, f.floor+3, frgWood)
	for _, y := range []int{by + 1, f.floor} {
		f.rect(b, bx, y, bx+bw, y+1, frgIron)
	}
	f.rect(b, bx+1, by, bx+bw-1, by+1, frgWater)

	// The smith stands between the anvil and the barrel; the hammer swings
	// from his shoulder down onto the middle of the anvil's face.
	n := float64(f.n)
	sx := float64(ax + aw/2 + 1)
	sy := float64(f.floor+3) - float64(len(frgDwarf))*n
	f.smith = [2]float64{sx, sy}
	f.pivot = [2]float64{sx + 4*n, sy + 6*n}

	// A rack of tools on the wall above the anvil: tongs and hammers.
	ry := f.floor - H*30/100
	rx0, rx1 := W*38/100, W*48/100
	f.rect(b, rx0, ry, rx1, ry+1, frgWood)
	for i, x := 0, rx0+2; x < rx1-1; i, x = i+1, x+max(3, W/40) {
		l := float64(max(4, H/10)) * (0.7 + 0.5*unit(i, 310))
		if i%2 == 0 { // tongs: two long jaws
			f.line(b, float64(x), float64(ry+1), float64(x)-1, float64(ry)+l, frgIron)
			f.line(b, float64(x), float64(ry+1), float64(x)+1, float64(ry)+l, frgIron)
		} else { // a hammer, head down
			f.line(b, float64(x), float64(ry+1), float64(x), float64(ry)+l, frgWood)
			f.rect(b, x-1, ry+int(l), x+2, ry+int(l)+2, frgIron)
		}
	}
	dx, dy := float64(ax)-f.pivot[0], float64(ay-2)-f.pivot[1]
	f.hlen = math.Hypot(dx, dy)
	f.strikeA = math.Atan2(dy, dx)
}

// The dwarf, facing left: helm, a big beard, a leather apron, stout legs.
var frgDwarf = []string{
	"..kkkk......",
	".khhhhk.....",
	".hhhhhhh....",
	"kkkkkkkk....",
	".ff#ff##....",
	"bbbbbf###...",
	"bbbbbb####..",
	"bbbbbba###..",
	".bbbbaa####.",
	"..bbaaa####.",
	"...aaaa####.",
	"...aaaa####.",
	"...aaaa###..",
	"...##..##...",
	"...##..##...",
	"..###.###...",
}

var frgDwarfPal = map[byte]rgb{
	'#': {16, 12, 11},
	'h': {24, 22, 25},
	'k': {36, 30, 26},
	'f': {44, 26, 17},
	'b': {38, 18, 8},
	'a': {24, 15, 10},
}

func (f *forge) Render(dst *buffer.Buffer, t time.Duration) {
	if f.prepare(dst) {
		f.build()
	}
	if f.w == 0 || f.h == 0 {
		return
	}
	f.begin()
	px, s, W, H := f.px, t.Seconds(), f.pw, f.ph
	kind, in := episode(t, 30, 4, 303)

	// The light of the forge: the coals and the channel, twice a second.
	k := glow(t, 304)
	surge := 0.0
	if kind == 2 && in > 5 && in < 14 {
		surge = quantize(math.Sin((in-5)/9*math.Pi), 2)
	}
	f.light(px, float64(f.hearth[0]), float64(f.hearth[1]), float64(H)/3, frgGlow, k)
	f.light(px, float64(W)/2, float64(f.chanY), float64(W)/2, frgGlow.scale(0.6), k*(0.5+0.6*surge))

	// The bellows pump every three seconds and the coals brighten.
	bp := 0.5 + 0.5*math.Cos(s/3*2*math.Pi)
	bp = quantize(bp, 3)
	hx, hy := f.hearth[0], f.hearth[1]
	bw := max(4, W/16)
	bx := hx - bw - max(4, W/12)
	bh := 1 + int(bp*2)
	f.rect(px, bx, hy-bh, bx+bw, hy+1, frgLeather)
	f.line(px, float64(bx+bw), float64(hy), float64(hx-3), float64(hy), frgIron)
	for i := -2; i <= 2; i++ {
		if hash(int(s*4)+i, 305)%3 != 0 {
			f.glyph(f.gl, hx+i*2, hy-1, '▴', frgCoal.mix(frgSpark, 0.3+0.4*bp))
		}
	}

	// The channel shimmers, a few pixels at a time.
	step := int(s * 4)
	ch := max(1, H/40)
	for x := 0; x < W; x++ {
		if hash(x+step*7, 306)%9 == 0 {
			f.rect(px, x, f.chanY, x+1, f.chanY+ch, frgMoltHi.mix(frgMolten, 0.4*(1-surge)))
		}
	}

	// The blade on the anvil, unless it is in the barrel.
	a := f.anvil
	quenched := kind == 0 && in >= 6 && in < 14
	if !quenched {
		f.rect(px, a[0]+1, a[1]-1, a[2]-2, a[1], frgBlade)
		f.rect(px, a[2]-2, a[1]-1, a[2]+1, a[1], frgWood) // the tang, wrapped
	}

	// The smith, a stout dwarf facing the anvil, and his hammer swinging
	// from the shoulder: up, then a fast strike every 1.2 s. While the
	// blade is in the barrel he rests the hammer.
	f.spriteN(px, int(f.smith[0]), int(f.smith[1]), frgDwarf, frgDwarfPal, false, f.n)
	ph := math.Mod(s, 1.2) / 1.2
	up := f.strikeA + 1.5 // swung back over his head
	ang := up
	strike := false
	switch {
	case quenched:
		ang = math.Pi/2 - 0.35 // hanging at his side
	case ph < 0.12:
		ang = lerp(up, f.strikeA, ph/0.12)
	case ph < 0.3:
		ang, strike = f.strikeA, true
	default:
		ang = lerp(f.strikeA, up, math.Min(1, (ph-0.3)/0.5))
	}
	ang = math.Round(ang*6) / 6
	pvx, pvy := f.pivot[0], f.pivot[1]
	ex, ey := pvx+math.Cos(ang)*f.hlen*0.45, pvy+math.Sin(ang)*f.hlen*0.45 // the fist
	tipx, tipy := pvx+math.Cos(ang)*f.hlen, pvy+math.Sin(ang)*f.hlen
	f.line(px, pvx, pvy, ex, ey, frgDwarfPal['#'])
	f.line(px, ex, ey, tipx, tipy, frgWood)
	f.disc(px, math.Round(ex), math.Round(ey), 1.2, frgDwarfPal['f'])
	// The hammer head lies across the haft.
	nx, ny := -math.Sin(ang), math.Cos(ang)
	f.line(px, tipx-nx*2, tipy-ny*2, tipx+nx*2, tipy+ny*2, frgIronHi)
	f.line(px, tipx-nx*2+math.Cos(ang), tipy-ny*2+math.Sin(ang), tipx+nx*2+math.Cos(ang), tipy+ny*2+math.Sin(ang), frgIron)
	if strike {
		cx, cy := float64(a[0]+a[2])/2, float64(a[1]-1)
		for i := 0; i < 6; i++ {
			d := ph * 30 * (0.5 + unit(i+int(s/1.2)*6, 307))
			an := math.Pi * (0.1 + 0.8*unit(i, 308+int(s/1.2)))
			f.glyph(f.gl, int(cx+math.Cos(an)*d), int(cy-math.Sin(an)*d*0.6), '·', frgSpark)
		}
	}

	switch kind {
	case 0: // the quench
		b := f.barrel
		if in >= 4 && in < 6 { // carried over
			p := (in - 4) / 2
			x := int(lerp(float64(a[0]), float64(b[0]), p))
			y := int(lerp(float64(a[1]-1), float64(b[1]-3), math.Sin(p*math.Pi*0.5)))
			f.rect(px, x, y, x+(a[2]-a[0])-1, y+1, frgBlade)
		}
		if in >= 6 && in < 16 {
			p := (in - 6) / 10
			// Wisps of steam: soft puffs, rising and spreading, thinning out.
			q := math.Floor(in*4) / 4
			for j := 0; j < 7; j++ {
				age := math.Mod(q-6+float64(j)*0.9, 6.3) / 6.3
				if q-6 < float64(j)*0.9 {
					continue
				}
				r := 1.5 + age*float64(H)/14
				cy := float64(b[1]) - 2 - age*float64(H)*0.45
				cx := float64(b[0]+b[2])/2 + math.Sin(age*5+float64(j))*3
				for y := int(cy - r); y <= int(cy+r); y++ {
					for x := int(cx - r); x <= int(cx+r); x++ {
						d := math.Hypot(float64(x)+0.5-cx, (float64(y)+0.5-cy)*1.4) / r
						if d < 1 && noise(float64(x)/3, float64(y)/3+q, 309) > 0.35 {
							f.blend(px, x, y, frgSteam, (1-d)*(1-age)*(1-p*0.6))
						}
					}
				}
			}
			if in < 8 {
				f.glyph(f.gl, (b[0]+b[2])/2, b[1]-1, '~', frgSteam.scale(2.6))
			}
		}
	case 1: // a rune on the anvil's waist lights and fades
		if in > 4 && in < 16 {
			r := quantize(math.Sin((in-4)/12*math.Pi), 3)
			cx, cy := (a[0]+a[2])/2, a[1]+3
			c := frgIron.mix(frgRune, r)
			f.rect(px, cx, cy, cx+1, cy+4, c)
			f.set(px, cx-1, cy+1, c)
			f.set(px, cx+1, cy+1, c)
			f.set(px, cx-1, cy+3, c)
			f.set(px, cx+1, cy+2, c)
			if r > 0.6 {
				f.glyph(f.gl, cx, cy-2, '·', frgSpark.scale(0.6))
			}
		}
	}
	f.compose(dst)
}

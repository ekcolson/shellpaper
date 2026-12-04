package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/compose"
)

var (
	alcWall    = rgb{18, 16, 14}
	alcStone   = rgb{24, 21, 18}
	alcShelf   = rgb{32, 20, 11}
	alcTable   = rgb{36, 23, 13}
	alcTableHi = rgb{44, 29, 16}
	alcGlass   = rgb{22, 27, 28}
	alcBrass   = rgb{48, 36, 16}
	alcFlame   = rgb{80, 140, 200}
	alcGlow    = rgb{10, 18, 30}
	alcEmber   = rgb{36, 18, 6}
	alcSteam   = rgb{70, 80, 74}
	alcBone    = rgb{46, 43, 36}
	alcPotions = [...]rgb{
		{14, 44, 22}, {48, 30, 8}, {34, 14, 40}, {44, 12, 12}, {12, 30, 42}, {38, 40, 12},
	}
)

var alcSkull = []string{
	".###.",
	"#####",
	"#.#.#",
	"#####",
	".#.#.",
}

var alcSkullPal = map[byte]rgb{'#': alcBone, '.': alcBone.scale(0.25)}

// Alchemy is an alchemist's workbench by a blue burner flame: shelves of
// bottles, a skull and old books on the wall, and a round flask bubbling
// over the burner, its vapour running down a coil into a second vessel.
// Now and then the brew changes colour, puffs a cloud, or throws a spark.
func Alchemy() compose.Backdrop { return &alchemy{} }

type alchemy struct {
	pix
	table          int
	flaskX, flaskY int
	flaskR         int
	burnerY        int
	dripX, dripY0  int
	dripY1         int
}

func (a *alchemy) Interval() time.Duration { return time.Second / 12 }

func (a *alchemy) build() {
	b, W, H := a.base, a.pw, a.ph
	a.table = H - max(3, H/4)
	a.rect(b, 0, 0, W, a.table, alcWall)
	// Rough stone blocks.
	bh := max(4, H/9)
	for y := 0; y < a.table; y += bh {
		for x := (y / bh % 2) * 6; x < W; x += 12 {
			c := alcStone.scale(0.8 + 0.3*unit(x, y))
			a.rect(b, x+1, y+1, x+12, y+bh, c)
		}
	}
	a.tex(b, 0, 0, W, a.table, 0.15, 3, 2, 6)

	// Two shelves of bottles on the left and right thirds.
	for s := 0; s < 2; s++ {
		sy := max(4, H/6) + s*max(8, H/5)
		for _, span := range [][2]int{{W / 20, W * 2 / 5}, {W * 3 / 5, W - W/20}} {
			if sy+1 >= a.table {
				continue
			}
			a.rect(b, span[0], sy, span[1], sy+1, alcShelf)
			x := span[0] + 1
			for i := 0; x+3 < span[1]; i++ {
				h := hash(x, sy)
				switch h % 7 {
				case 0: // a gap
					x += 2
				case 1: // books lying flat
					for j := 0; j < 3; j++ {
						a.rect(b, x, sy-1-j, x+5, sy-j, alcPotions[(int(h)+j)%len(alcPotions)].scale(0.6))
					}
					x += 6
				case 2: // a skull
					if s == 0 && span[0] < W/2 {
						a.sprite(b, x, sy-5, alcSkull, alcSkullPal, false)
						x += 6
						continue
					}
					fallthrough
				default: // a bottle: body, neck, stopper
					bw := 2 + int(h>>4%3)
					bh := 3 + int(h>>7%4)
					c := alcPotions[h>>10%uint32(len(alcPotions))]
					a.rect(b, x, sy-bh, x+bw, sy, c)
					a.rect(b, x, sy-bh, x+1, sy-1, c.mix(alcGlass, 0.6))
					nx := x + bw/2
					a.rect(b, nx, sy-bh-2, nx+1, sy-bh, alcGlass)
					a.set(b, nx, sy-bh-3, alcShelf)
					x += bw + 1
				}
			}
		}
	}

	// The table.
	a.rect(b, 0, a.table, W, a.table+1, alcTableHi)
	a.vgrad(b, 0, a.table+1, W, H, alcTable, alcTable.scale(0.4))
	a.tex(b, 0, a.table, W, H, 0.15, 8, 1, 3)

	// The burner, the flask on its ring stand, a coil and a receiver.
	a.flaskR = max(3, H/10)
	a.flaskX = W * 2 / 5
	a.burnerY = a.table - 1
	a.flaskY = a.burnerY - 4 - a.flaskR
	a.rect(b, a.flaskX-2, a.burnerY-1, a.flaskX+3, a.burnerY+1, alcBrass)
	a.line(b, float64(a.flaskX-a.flaskR-1), float64(a.flaskY+a.flaskR), float64(a.flaskX-a.flaskR-3), float64(a.table), alcBrass.scale(0.8))
	a.line(b, float64(a.flaskX+a.flaskR+1), float64(a.flaskY+a.flaskR), float64(a.flaskX+a.flaskR+3), float64(a.table), alcBrass.scale(0.8))
	a.rect(b, a.flaskX-a.flaskR-1, a.flaskY+a.flaskR, a.flaskX+a.flaskR+2, a.flaskY+a.flaskR+1, alcBrass.scale(0.8))
	a.disc(b, float64(a.flaskX)+0.5, float64(a.flaskY)+0.5, float64(a.flaskR), alcGlass)
	a.rect(b, a.flaskX, a.flaskY-a.flaskR-4, a.flaskX+1, a.flaskY-a.flaskR+1, alcGlass)
	// The arm from the neck across to the receiver.
	rx := a.flaskX + max(10, W/6)
	ny := a.flaskY - a.flaskR - 4
	a.line(b, float64(a.flaskX), float64(ny), float64(rx), float64(ny+(a.table-ny)/3), alcGlass)
	a.dripX, a.dripY0 = rx, ny+(a.table-ny)/3+1
	rr := max(2, a.flaskR*2/3)
	a.ellipse(b, float64(rx)+0.5, float64(a.table-rr), float64(rr), float64(rr), alcGlass)
	a.dripY1 = a.table - rr*2 + 1
	a.ellipse(b, float64(rx)+0.5, float64(a.table-rr/2), float64(rr)-0.5, float64(rr)/2, alcPotions[1])
	// An open book and a candle stub on the far right of the table.
	bx := W * 4 / 5
	a.rect(b, bx-5, a.table+2, bx, a.table+4, rgb{46, 42, 32})
	a.rect(b, bx, a.table+2, bx+5, a.table+4, rgb{42, 38, 30})
	a.rect(b, bx, a.table+2, bx+1, a.table+4, rgb{20, 16, 12})
}

func (a *alchemy) Render(dst *buffer.Buffer, t time.Duration) {
	if a.prepare(dst) {
		a.build()
	}
	if a.w == 0 || a.h == 0 {
		return
	}
	a.begin()
	px, s := a.px, t.Seconds()
	kind, in := episode(t, 30, 4, 71)

	// The brew: its colour, and a change of colour as an episode.
	brew := alcPotions[0]
	if kind == 0 && in > 8 && in < 22 {
		brew = brew.mix(alcPotions[2], quantize(math.Min(1, (in-8)/3)*math.Min(1, (22-in)/3), 4))
	}
	fx, fy, fr := float64(a.flaskX)+0.5, float64(a.flaskY)+0.5, float64(a.flaskR)
	for y := a.flaskY; y <= a.flaskY+a.flaskR; y++ {
		for x := a.flaskX - a.flaskR; x <= a.flaskX+a.flaskR; x++ {
			dx, dy := float64(x)+0.5-fx, float64(y)+0.5-fy
			if dx*dx+dy*dy <= (fr-0.6)*(fr-0.6) {
				a.set(px, x, y, brew)
			}
		}
	}
	// Bubbles rising in the brew.
	for i := 0; i < 3; i++ {
		p := math.Mod(s*0.9+float64(i)/3, 1)
		bx := a.flaskX + int(math.Round(math.Sin(float64(i)*2.1+s)*fr*0.4))
		by := a.flaskY + a.flaskR - 1 - int(p*fr)
		a.set(px, bx, by, brew.scale(1.6))
	}

	// The burner's flame, and its cold light.
	k := flicker(t, 3, 0.8)
	a.light(px, float64(a.flaskX)+0.5, float64(a.burnerY-2), float64(max(10, a.ph/3)), alcGlow, glow(t, 3))
	a.glyph(a.gl, a.flaskX, a.burnerY-2, '▴', alcFlame.scale(k))

	// Vapour from the neck, drifting up.
	neck := a.flaskY - a.flaskR - 4
	for i := 0; i < 4; i++ {
		p := math.Mod(s*0.25+float64(i)/4, 1)
		vx := a.flaskX + int(math.Round(math.Sin(p*5+float64(i))*2))
		vy := neck - 2 - int(p*float64(max(4, neck)))
		if p < 0.8 {
			a.glyph(a.gl, vx, vy, '~', alcSteam.scale(0.8-p*0.6))
		}
	}
	// A drop falls from the coil into the receiver every two seconds.
	if p := math.Mod(s, 2) / 2; p < 0.5 {
		a.set(px, a.dripX, a.dripY0+int(p*2*float64(a.dripY1-a.dripY0)), alcPotions[1].scale(1.3))
	}

	switch kind {
	case 1: // a cloud puffs up out of the flask
		if in < 8 {
			r := in * 2
			for i := 0; i < 10; i++ {
				ang := float64(i) * 0.63
				cx := a.flaskX + int(math.Cos(ang)*r*1.4)
				cy := neck - int(r) + int(math.Sin(ang)*r*0.6)
				a.glyph(a.gl, cx, cy, '░', alcSteam.scale(0.5*(1-in/8)+0.1))
			}
		}
	case 2: // a spark jumps from the burner
		if in < 1.5 {
			a.glyph(a.gl, a.flaskX+int(in*6), a.burnerY-2-int(in*8)+int(in*in*4), '*', alcEmber.scale(4))
		}
	}
	a.compose(dst)
}

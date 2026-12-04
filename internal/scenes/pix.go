package scenes

import (
	"math"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/cell"
)

// pix is the canvas the room scenes (library, tomb, fish tank and the rest)
// draw on: pixels two to a cell, stacked, so a cell is one ▀ with the upper
// pixel as its foreground and the lower as its background, plus at most one
// glyph per cell for the small things (a flame, a rune, an eye).
//
// A scene paints what does not move into base and gbase once per window
// size; each frame copies them into px and gl, draws what moves on top, and
// composes. Nothing in a frame allocates.
type pix struct {
	grid
	pw, ph    int // pixels: pw = w, ph = 2h
	base, px  []rgb
	gbase, gl []glyph
}

type glyph struct {
	r  rune
	fg rgb
}

// prepare sizes the canvas to dst and reports whether it changed, in which
// case the scene must paint base and gbase again.
func (p *pix) prepare(dst *buffer.Buffer) bool {
	if !p.resized(dst) {
		return false
	}
	p.pw, p.ph = p.w, p.h*2
	n := p.pw * p.ph
	p.base, p.px = make([]rgb, n), make([]rgb, n)
	p.gbase, p.gl = make([]glyph, p.w*p.h), make([]glyph, p.w*p.h)
	return true
}

// begin starts a frame from the still picture.
func (p *pix) begin() {
	copy(p.px, p.base)
	copy(p.gl, p.gbase)
}

// compose turns the frame's pixels and glyphs into cells.
func (p *pix) compose(dst *buffer.Buffer) {
	for y := 0; y < p.h; y++ {
		up, lo := p.px[2*y*p.pw:], p.px[(2*y+1)*p.pw:]
		for x := 0; x < p.w; x++ {
			i := y*p.w + x
			if g := p.gl[i]; g.r != 0 {
				dst.Content[i] = glyphCell(g.r, g.fg, up[x].mix(lo[x], 0.5))
				continue
			}
			tc, bc := up[x].color(), lo[x].color()
			if tc == bc {
				dst.Content[i] = cell.Cell{Content: ' ', Style: cell.Style{Bg: bc}}
			} else {
				dst.Content[i] = cell.Cell{Content: '▀', Style: cell.Style{Fg: tc, Bg: bc}}
			}
		}
	}
}

// ── drawing, on base or px ────────────────────────────────────────────────

func (p *pix) in(x, y int) bool { return x >= 0 && y >= 0 && x < p.pw && y < p.ph }

func (p *pix) set(b []rgb, x, y int, c rgb) {
	if p.in(x, y) {
		b[y*p.pw+x] = c
	}
}

func (p *pix) get(b []rgb, x, y int) rgb {
	if p.in(x, y) {
		return b[y*p.pw+x]
	}
	return rgb{}
}

// blend lays c over the pixel at opacity a.
func (p *pix) blend(b []rgb, x, y int, c rgb, a float64) {
	if p.in(x, y) {
		i := y*p.pw + x
		b[i] = b[i].mix(c, a)
	}
}

// rect fills [x0,x1)×[y0,y1).
func (p *pix) rect(b []rgb, x0, y0, x1, y1 int, c rgb) {
	x0, y0 = max(x0, 0), max(y0, 0)
	x1, y1 = min(x1, p.pw), min(y1, p.ph)
	for y := y0; y < y1; y++ {
		row := b[y*p.pw:]
		for x := x0; x < x1; x++ {
			row[x] = c
		}
	}
}

// vgrad fills [x0,x1)×[y0,y1) with a vertical gradient from top to bottom.
func (p *pix) vgrad(b []rgb, x0, y0, x1, y1 int, top, bot rgb) {
	for y := max(y0, 0); y < min(y1, p.ph); y++ {
		c := top.mix(bot, float64(y-y0)/float64(max(1, y1-y0-1)))
		p.rect(b, x0, y, x1, y+1, c)
	}
}

// tex shades [x0,x1)×[y0,y1) with value noise: each pixel is scaled by
// 1±amp. sx and sy are the noise cell's size in pixels.
func (p *pix) tex(b []rgb, x0, y0, x1, y1 int, amp, sx, sy float64, seed int) {
	x0, y0 = max(x0, 0), max(y0, 0)
	x1, y1 = min(x1, p.pw), min(y1, p.ph)
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			n := noise(float64(x)/sx, float64(y)/sy, seed)
			i := y*p.pw + x
			b[i] = b[i].scale(1 - amp + 2*amp*n)
		}
	}
}

// disc fills a circle.
func (p *pix) disc(b []rgb, cx, cy, r float64, c rgb) {
	for y := int(cy - r - 1); y <= int(cy+r+1); y++ {
		for x := int(cx - r - 1); x <= int(cx+r+1); x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			if dx*dx+dy*dy <= r*r {
				p.set(b, x, y, c)
			}
		}
	}
}

// ellipse fills an axis-aligned ellipse.
func (p *pix) ellipse(b []rgb, cx, cy, rx, ry float64, c rgb) {
	for y := int(cy - ry - 1); y <= int(cy+ry+1); y++ {
		for x := int(cx - rx - 1); x <= int(cx+rx+1); x++ {
			dx, dy := (float64(x)+0.5-cx)/rx, (float64(y)+0.5-cy)/ry
			if dx*dx+dy*dy <= 1 {
				p.set(b, x, y, c)
			}
		}
	}
}

// ring draws an ellipse's outline, th pixels thick (in units of ry).
func (p *pix) ring(b []rgb, cx, cy, rx, ry, th float64, c rgb) {
	for y := int(cy - ry - 2); y <= int(cy+ry+2); y++ {
		for x := int(cx - rx - 2); x <= int(cx+rx+2); x++ {
			dx, dy := (float64(x)+0.5-cx)/rx, (float64(y)+0.5-cy)/ry
			d := math.Sqrt(dx*dx+dy*dy) - 1
			if d >= -th/ry/2 && d <= th/ry/2 {
				p.set(b, x, y, c)
			}
		}
	}
}

// line draws a one-pixel line.
func (p *pix) line(b []rgb, x0, y0, x1, y1 float64, c rgb) {
	n := int(math.Max(math.Abs(x1-x0), math.Abs(y1-y0))) + 1
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		p.set(b, int(x0+(x1-x0)*t), int(y0+(y1-y0)*t), c)
	}
}

// light adds a warm pool of light around (cx, cy): strength k at the centre,
// falling to nothing at radius r. Keep k quantised, or every pixel in reach
// changes every frame.
func (p *pix) light(b []rgb, cx, cy, r float64, c rgb, k float64) {
	if k <= 0 {
		return
	}
	for y := max(0, int(cy-r)); y <= min(p.ph-1, int(cy+r)); y++ {
		for x := max(0, int(cx-r)); x <= min(p.pw-1, int(cx+r)); x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			d := math.Sqrt(dx*dx+dy*dy) / r
			if d >= 1 {
				continue
			}
			f := (1 - d) * (1 - d) * k
			i := y*p.pw + x
			b[i] = rgb{b[i].r + c.r*f, b[i].g + c.g*f, b[i].b + c.b*f}
		}
	}
}

// sprite draws rows of characters, each looked up in pal; a character not in
// pal is transparent. With flip the rows are drawn mirrored.
func (p *pix) sprite(b []rgb, x, y int, rows []string, pal map[byte]rgb, flip bool) {
	for j, row := range rows {
		n := len(row)
		for i := 0; i < n; i++ {
			ch := row[i]
			if flip {
				ch = row[n-1-i]
			}
			if c, ok := pal[ch]; ok {
				p.set(b, x+i, y+j, c)
			}
		}
	}
}

// spriteN is sprite with each character drawn as an n×n block, so a figure
// keeps its size against the room when the window is large.
func (p *pix) spriteN(b []rgb, x, y int, rows []string, pal map[byte]rgb, flip bool, n int) {
	if n <= 1 {
		p.sprite(b, x, y, rows, pal, flip)
		return
	}
	for j, row := range rows {
		m := len(row)
		for i := 0; i < m; i++ {
			ch := row[i]
			if flip {
				ch = row[m-1-i]
			}
			if c, ok := pal[ch]; ok {
				p.rect(b, x+i*n, y+j*n, x+i*n+n, y+j*n+n, c)
			}
		}
	}
}

// scaleN is the block size for spriteN: 1 up to about 45 rows, then more.
func (p *pix) scaleN() int { return max(1, int(math.Round(float64(p.ph)/60))) }

// glyph puts r in the cell that holds pixel (x, y).
func (p *pix) glyph(g []glyph, x, y int, r rune, fg rgb) {
	cx, cy := x, y/2
	if x < 0 || y < 0 || cx >= p.w || cy >= p.h {
		return
	}
	g[cy*p.w+cx] = glyph{r, fg}
}

// ── time ──────────────────────────────────────────────────────────────────

// flicker is a candle's brightness in [lo, 1], quantised to a few levels.
func flicker(t time.Duration, seed int, lo float64) float64 {
	s := t.Seconds()
	n := 0.6*noise(s*5, float64(seed), seed) + 0.4*noise(s*13, float64(seed)+3, seed+1)
	return lo + (1-lo)*quantize(n, 4)
}

// glow is the strength of a flame's pool of light: it follows the flame
// slowly, twice a second and in three small steps, because a pool covers
// many cells and every change repaints them all. The flame glyph itself
// flickers with flicker, which costs one cell.
func glow(t time.Duration, seed int) float64 {
	s := math.Floor(t.Seconds()*2) / 2
	return 0.86 + 0.14*quantize(noise(s*1.3, float64(seed), seed), 2)
}

// episode splits time into periods of the given length and says which
// episode is playing (one of n, chosen by hash, the same for a period) and
// how many seconds into its period t is. Period 0 always plays episode 0,
// so the still picture (taken twenty seconds in) shows a scene's best one.
func episode(t time.Duration, period float64, n, salt int) (kind int, in float64) {
	s := t.Seconds()
	c := int(s / period)
	in = s - float64(c)*period
	if c == 0 {
		return 0, in
	}
	return int(hash(c, salt) % uint32(n)), in
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

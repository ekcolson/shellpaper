package scenes

import (
	"math"
	"math/rand"
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/cell"
	"github.com/ekcolson/shellpaper/internal/compose"
)

const forestFPS = 15

var (
	forestAirTop    = rgb{10, 14, 12}
	forestAirMid    = rgb{30, 34, 28}
	forestAirLow    = rgb{22, 22, 17}
	forestShaft     = rgb{78, 80, 62}
	forestFar       = rgb{17, 19, 16}
	forestMid       = rgb{21, 17, 13}
	forestBark      = rgb{29, 20, 13}
	forestBarkLit   = rgb{38, 28, 19}
	forestBarkLine  = rgb{48, 36, 24}
	forestMoss      = rgb{40, 54, 28}
	forestLeaf      = rgb{10, 18, 11}
	forestLeafLight = rgb{22, 34, 19}
	forestVine      = rgb{26, 38, 21}
	forestFloorTop  = rgb{27, 19, 12}
	forestFloorLow  = rgb{13, 9, 6}
	forestLitter    = rgb{52, 37, 22}
	forestFern      = rgb{34, 56, 30}
	forestBracken   = rgb{74, 48, 24}
	forestMist      = rgb{58, 62, 54}
	forestShadow    = rgb{9, 8, 7} // the deer and the birds, against the haze
	forestOwl       = rgb{46, 36, 27}
	forestOwlBeak   = rgb{76, 62, 42}
	forestOwlEye    = rgb{196, 140, 44}
	forestEyes      = rgb{150, 160, 60}
	forestAutumn    = [...]rgb{{100, 66, 30}, {92, 44, 22}, {78, 72, 34}}
)

// How near a cell of the forest is: the mist thins as it comes forward, and
// an animal walking between the trees passes behind whatever is near.
const (
	forestAir  uint8 = iota // open air and the far trees
	forestBack              // the middle trees and the forest floor
	forestNear              // the near trunks, the canopy and the ferns
)

// A deer facing left, two rows of the bitmap to a cell, walking on two
// frames of legs.
var forestDeer = [2][10]string{{
	"#.#........",
	".#.#.......",
	"..##.......",
	".###.......",
	"...##......",
	"...#######.",
	"...########",
	"...#######.",
	"...#.#..#.#",
	"...#.#..#.#",
}, {
	"#.#........",
	".#.#.......",
	"..##.......",
	".###.......",
	"...##......",
	"...#######.",
	"...########",
	"...#######.",
	"....##..##.",
	"....##..##.",
}}

const forestDeerW, forestDeerH = 11, 5

// Forest is a deep wood at dusk: dark trunks at three depths under a heavy
// canopy, faint shafts of light, ferns and bracken on the floor, mist that
// drifts between the trees and leaves that fall now and then. Every half
// minute something may show itself — an owl on a branch, a deer crossing
// behind the near trees, eyes in the ferns, or nothing at all — and a bird
// or a few cross under the canopy from time to time.
//
// The colours are the wood's own, kept low: bark, moss, earth and haze.
// Nearly all of it is still; the mist is quantised to six levels and drifts
// slowly. Measured at 120×40 in truecolor over ten seconds
// (TestSceneTraffic): 4 KB a second, 0.5% of repainting every frame; 53 µs
// to draw a frame.
func Forest() compose.Backdrop { return &forest{} }

type forestSpot struct{ x, y int }

type forestLeafFall struct {
	x0             int
	period, offset int
	tint           uint8
}

type forest struct {
	grid
	ground  int         // the first row of the forest floor
	edgeMax int         // the lowest row the canopy reaches
	edge    []int       // per column: the first row below the canopy
	base    []cell.Cell // everything that does not move
	depth   []uint8     // per cell: forestAir, forestBack or forestNear
	mistW   []float64   // per row: how thick the mist can get there
	mistTop int
	mistEnd int
	perches []forestSpot // the owl's top-left cell, over a branch
	dens    []forestSpot // the left eye, in a fern
	leaves  []forestLeafFall
}

func (f *forest) Interval() time.Duration { return time.Second / forestFPS }

func (f *forest) airAt(y int) rgb {
	t := float64(y) / float64(max(1, f.ground))
	if t < 0.6 {
		return forestAirTop.mix(forestAirMid, t/0.6)
	}
	return forestAirMid.mix(forestAirLow, (t-0.6)/0.4)
}

// build lays out the wood for a new window size, always from the same seed,
// so a size always gets the same wood.
func (f *forest) build() {
	w, h := f.w, f.h
	rng := rand.New(rand.NewSource(11))
	g := h - max(1, h/5)
	f.ground = g
	f.base = make([]cell.Cell, w*h)
	f.depth = make([]uint8, w*h)
	f.edge = make([]int, w)
	f.mistW = make([]float64, h)
	f.perches, f.dens, f.leaves = f.perches[:0], f.dens[:0], f.leaves[:0]

	in := func(x, y int) bool { return x >= 0 && y >= 0 && x < w && y < h }
	set := func(x, y int, c cell.Cell, d uint8) {
		if in(x, y) {
			f.base[y*w+x] = c
			f.depth[y*w+x] = d
		}
	}
	bg := func(x, y int) rgb { return toRGB(f.base[y*w+x].Style.Bg) }

	// The canopy's ragged lower edge, worked out first: branches and the
	// owl keep below it.
	f.edgeMax = 0
	for x := 0; x < w; x++ {
		fx := float64(x)
		e := int(float64(h) * (0.08 + 0.12*noise(fx/9, 0, 21) + 0.05*noise(fx/3, 1, 23)))
		f.edge[x] = min(e, max(0, g-2))
		f.edgeMax = max(f.edgeMax, f.edge[x])
	}

	// Air, with faint shafts of light slanting down from gaps overhead.
	var shafts [3]float64
	for i := range shafts {
		shafts[i] = rng.Float64()*float64(w)*1.2 - float64(w)*0.3
	}
	for y := 0; y < g; y++ {
		air := f.airAt(y)
		fade := 1 - 0.6*float64(y)/float64(max(1, g))
		for x := 0; x < w; x++ {
			c := air
			for _, sx := range shafts {
				if d := math.Abs(float64(x)-(sx+float64(y)*0.7)) / 3.5; d < 1 {
					c = c.mix(forestShaft, (1-d)*0.10*fade)
				}
			}
			set(x, y, bgCell(c), forestAir)
		}
	}

	// Far trunks, half lost in the haze.
	for n := 0; n < w/5; n++ {
		x0, tw := rng.Intn(max(1, w)), 1+rng.Intn(2)
		for y := 0; y < g; y++ {
			for x := x0; x < min(w, x0+tw); x++ {
				set(x, y, bgCell(bg(x, y).mix(forestFar, 0.55)), forestAir)
			}
		}
	}

	// The forest floor: earth, litter and the odd fallen leaf.
	for y := g; y < h; y++ {
		t := float64(y-g) / float64(max(1, h-1-g))
		c := forestFloorTop.mix(forestFloorLow, t)
		for x := 0; x < w; x++ {
			switch r := hash(x*31+y, 5) % 23; {
			case r == 0:
				set(x, y, glyphCell(',', forestAutumn[hash(x, y)%3].scale(0.7), c), forestBack)
			case r < 4:
				set(x, y, glyphCell([...]rune{'.', ',', '\''}[r-1], forestLitter.scale(1-0.4*t), c), forestBack)
			default:
				set(x, y, bgCell(c), forestBack)
			}
		}
	}

	// Middle trunks, standing on the back of the floor.
	for n := 0; n < max(1, w/12); n++ {
		x0, tw := rng.Intn(max(1, w)), 2+rng.Intn(2)
		c := forestMid.scale(0.85 + rng.Float64()*0.3)
		for y := 0; y <= min(g, h-1); y++ {
			for x := x0; x < min(w, x0+tw); x++ {
				cc := c
				if x == x0 {
					cc = c.mix(forestShaft, 0.06)
				}
				set(x, y, bgCell(cc), forestBack)
			}
		}
	}

	// A fern is a fan of fronds, r cells to each side, standing on row base.
	fern := func(cx, base, r int, col rgb) {
		for dx := -r; dx <= r; dx++ {
			tall := r - abs(dx) + 1
			for k := 0; k < tall; k++ {
				x, y := cx+dx, base-k
				if !in(x, y) {
					continue
				}
				gl := '|'
				if dx < 0 {
					gl = '\\'
				} else if dx > 0 {
					gl = '/'
				}
				set(x, y, glyphCell(gl, col.scale(0.75+0.35*float64(k)/float64(tall)), bg(x, y)), forestNear)
			}
		}
		if r >= 2 && in(cx-1, base-1) && in(cx+1, base-1) {
			f.dens = append(f.dens, forestSpot{cx - 1, base - 1})
		}
	}
	fernColour := func() rgb {
		if rng.Intn(3) == 0 {
			return forestBracken
		}
		return forestFern
	}

	// Small ferns along the back of the floor.
	for x := rng.Intn(4); x < w; x += 3 + rng.Intn(6) {
		fern(x, g, 1+rng.Intn(2), fernColour().scale(0.75))
	}

	// Near trunks: bark, moss on the lit side, roots, and a branch each.
	near := max(1, w/28)
	seg := max(1, w/near)
	base := min(h-1, g+(h-g)/2)
	type branch struct{ start, dir, length, y int }
	var branches []branch
	for i := 0; i < near; i++ {
		tw := 4 + rng.Intn(3)
		// Somewhere in the middle of its share of the width, so that two
		// near trunks never stand side by side.
		x0 := i*seg + seg/6 + rng.Intn(max(1, seg*2/3-tw))
		x1 := min(w, x0+tw)
		for y := 0; y <= base; y++ {
			for x := x0; x < x1; x++ {
				c := forestBark
				switch x {
				case x0:
					c = forestBarkLit
				case x1 - 1:
					c = forestBark.scale(0.7)
				}
				cl := bgCell(c)
				hv := hash(x*7+y*13, i+40) % 9
				switch {
				case x == x0 && hv < 3:
					cl = glyphCell('░', forestMoss, c)
				case x > x0 && x < x1-1 && hash(x, i+50)%2 == 0 && hv > 1:
					cl = glyphCell('│', forestBarkLine, c)
				case x > x0 && x < x1-1 && hv == 0:
					cl = glyphCell('╎', forestBarkLine, c)
				}
				set(x, y, cl, forestNear)
			}
		}
		if in(x0-1, base) {
			set(x0-1, base, glyphCell('▟', forestBark, bg(x0-1, base)), forestNear)
		}
		if in(x1, base) {
			set(x1, base, glyphCell('▙', forestBark.scale(0.7), bg(x1, base)), forestNear)
		}
		lo, hi := f.edgeMax+4, g-3
		if hi <= lo {
			continue
		}
		b := branch{y: lo + rng.Intn(hi-lo), length: 5 + rng.Intn(4), dir: 1, start: x1}
		if x0 > w-x1 {
			b.dir, b.start = -1, x0-1
		}
		branches = append(branches, b)
	}
	for _, b := range branches {
		for k := 0; k < b.length; k++ {
			x := b.start + b.dir*k
			if !in(x, b.y) || f.depth[b.y*w+x] == forestNear {
				continue
			}
			gl := '▄'
			if k == b.length-1 {
				gl = '▖'
				if b.dir < 0 {
					gl = '▗'
				}
			}
			set(x, b.y, glyphCell(gl, forestBark, bg(x, b.y)), forestNear)
		}
		// The owl sits on the branch, clear of the trunk.
		ox := b.start + 1 + rng.Intn(max(1, b.length-4))
		if b.dir < 0 {
			ox = b.start - 3 - rng.Intn(max(1, b.length-4))
		}
		f.perches = append(f.perches, forestSpot{ox, b.y - 3})
	}

	// Ferns at the front, bigger the nearer they stand.
	if h-g >= 2 {
		for x := rng.Intn(5); x < w; x += 4 + rng.Intn(7) {
			fb := min(h-1, g+1+rng.Intn(h-g-1))
			r := 1 + (fb-g)*2/max(1, h-g) + rng.Intn(2)
			fern(x, fb, r, fernColour())
		}
	}

	// The canopy, with leaves hanging below its edge and a few vines.
	for x := 0; x < w; x++ {
		for y := 0; y < f.edge[x]; y++ {
			n := noise(float64(x)/5, float64(y)/2.5, 31)
			c := forestLeaf.mix(forestLeafLight, n*0.7)
			if n > 0.62 {
				set(x, y, glyphCell('░', forestLeafLight.scale(1.2), c), forestNear)
			} else {
				set(x, y, bgCell(c), forestNear)
			}
		}
		if e := f.edge[x]; e > 0 && in(x, e) && f.depth[e*w+x] != forestNear && hash(x, 61)%3 == 0 {
			set(x, e, glyphCell('▀', forestLeaf.mix(forestLeafLight, 0.3), bg(x, e)), forestNear)
		}
	}
	for n := 0; n < w/25; n++ {
		x := rng.Intn(w)
		for y, end := f.edge[x], f.edge[x]+2+rng.Intn(5); y < min(end, g-1); y++ {
			if in(x, y) && f.depth[y*w+x] != forestNear {
				set(x, y, glyphCell('╎', forestVine, bg(x, y)), forestNear)
			}
		}
	}

	// Keep the perches the owl fits on, clear of trunks, canopy and vines.
	n := 0
	for _, p := range f.perches {
		ok := true
		for dy := 0; dy < 3 && ok; dy++ {
			for dx := 0; dx < 3; dx++ {
				if x, y := p.x+dx, p.y+dy; !in(x, y) || f.depth[y*w+x] != forestAir {
					ok = false
					break
				}
			}
		}
		if ok {
			f.perches[n] = p
			n++
		}
	}
	f.perches = f.perches[:n]

	// Mist gathers low between the trees, thickest just above the floor.
	f.mistTop, f.mistEnd = max(0, g-max(2, g*2/5)), min(h, g+2)
	for y := f.mistTop; y < f.mistEnd; y++ {
		peak := float64(g - 1)
		span := math.Max(1, peak-float64(f.mistTop))
		if float64(y) <= peak {
			f.mistW[y] = 1 - (peak-float64(y))/span
		} else {
			f.mistW[y] = 1 - (float64(y)-peak)/3
		}
	}

	for i := 0; i < max(1, w/14); i++ {
		period := forestFPS * (8 + rng.Intn(14))
		f.leaves = append(f.leaves, forestLeafFall{
			x0: rng.Intn(max(1, w)), period: period, offset: rng.Intn(period), tint: uint8(rng.Intn(len(forestAutumn))),
		})
	}
}

func (f *forest) Render(dst *buffer.Buffer, t time.Duration) {
	if f.resized(dst) {
		f.build()
	}
	w, h, g := f.w, f.h, f.ground
	if w == 0 || h == 0 {
		return
	}
	frame := frames(t, forestFPS)
	out := dst.Content
	copy(out, f.base)
	in := func(x, y int) bool { return x >= 0 && y >= 0 && x < w && y < h }
	set := func(x, y int, r rune, fg, bg rgb) {
		if in(x, y) {
			out[y*w+x] = glyphCell(r, fg, bg)
		}
	}
	bgAt := func(x, y int) rgb { return toRGB(out[y*w+x].Style.Bg) }

	// Mist, drifting slowly to the right, thinner over what is nearer.
	drift := float64(frame) / forestFPS * 0.5
	for y := f.mistTop; y < f.mistEnd; y++ {
		wt := f.mistW[y]
		for x := 0; x < w; x++ {
			i := y*w + x
			d := f.depth[i]
			if d == forestNear {
				continue
			}
			v := noise((float64(x)-drift)/16, float64(y)/2.5, 41)*0.7 +
				noise((float64(x)-drift*0.6)/7, float64(y)/1.5, 43)*0.3
			m := quantize(clamp01((v-0.3)*1.8)*wt, 6)
			if m == 0 {
				continue
			}
			k := m * 0.55
			if d == forestBack {
				k *= 0.5
			}
			s := &out[i].Style
			s.Bg = toRGB(f.base[i].Style.Bg).mix(forestMist, k).color()
			if out[i].Content != ' ' {
				s.Fg = toRGB(f.base[i].Style.Fg).mix(forestMist, k).color()
			}
		}
	}

	// Leaves come down one at a time, swaying, from under the canopy.
	for n, l := range f.leaves {
		phase := (frame + l.offset) % l.period
		x := l.x0 + int(math.Round(1.5*math.Sin(float64(phase)*0.15+float64(n))))
		if x < 0 || x >= w {
			continue
		}
		y := f.edge[l.x0] + phase/5
		if y >= g+n%max(1, h-g) || !in(x, y) {
			continue
		}
		gl := [...]rune{',', '\'', '`'}[(phase/3)%3]
		set(x, y, gl, forestAutumn[l.tint], bgAt(x, y))
	}

	// Every half minute, maybe something shows itself. The owl opens the
	// scene, so that a still picture (taken twenty seconds in) has it.
	const window = forestFPS * 30
	k, at := frame/window, frame%window
	kind := hash(k, 71) % 4
	if k == 0 {
		kind = 0
	}
	switch kind {
	case 0: // an owl on a branch, blinking
		if len(f.perches) == 0 || at < window/6 || at >= window*5/6 {
			break
		}
		p := f.perches[hash(k, 72)%uint32(len(f.perches))]
		ox, oy := p.x, p.y
		set(ox, oy, '▙', forestOwl, bgAt(ox, oy))
		set(ox+1, oy, '▄', forestOwl, bgAt(ox+1, oy))
		set(ox+2, oy, '▟', forestOwl, bgAt(ox+2, oy))
		eye, eyeFg := '•', forestOwlEye
		if (at+int(hash(k, 73)%60))%(forestFPS*4) < 2 {
			eye, eyeFg = '-', forestOwl.scale(0.6)
		}
		set(ox, oy+1, eye, eyeFg, forestOwl)
		set(ox+1, oy+1, 'v', forestOwlBeak, forestOwl)
		set(ox+2, oy+1, eye, eyeFg, forestOwl)
		set(ox, oy+2, '▐', forestOwl, bgAt(ox, oy+2))
		set(ox+1, oy+2, ' ', forestOwl, forestOwl)
		set(ox+2, oy+2, '▌', forestOwl, bgAt(ox+2, oy+2))

	case 1: // a deer walking across, behind the near trees
		top := g - forestDeerH + 1
		if top < 0 || g >= h {
			break
		}
		speed := math.Max(0.3, float64(w+forestDeerW+4)/float64(window*9/10))
		left := hash(k, 74)%2 == 0
		var x0 int
		if left {
			x0 = int(float64(w+2) - speed*float64(at))
		} else {
			x0 = int(-float64(forestDeerW+2) + speed*float64(at))
		}
		bmp := &forestDeer[(at/5)%2]
		for r := 0; r < forestDeerH; r++ {
			for c := 0; c < forestDeerW; c++ {
				x, y := x0+c, top+r
				if !in(x, y) || f.depth[y*w+x] == forestNear {
					continue
				}
				bc := c
				if !left {
					bc = forestDeerW - 1 - c
				}
				up, down := bmp[2*r][bc] == '#', bmp[2*r+1][bc] == '#'
				switch {
				case up && down:
					set(x, y, '█', forestShadow, forestShadow)
				case up:
					set(x, y, '▀', forestShadow, bgAt(x, y))
				case down:
					set(x, y, '▄', forestShadow, bgAt(x, y))
				}
			}
		}

	case 2: // eyes in the ferns
		if len(f.dens) == 0 || at < window/5 || at >= window*4/5 {
			break
		}
		p := f.dens[hash(k, 75)%uint32(len(f.dens))]
		if (at+int(hash(k, 76)%90))%(forestFPS*3) < 2 {
			break // a blink
		}
		set(p.x, p.y, '•', forestEyes, bgAt(p.x, p.y))
		set(p.x+2, p.y, '•', forestEyes, bgAt(p.x+2, p.y))
	}

	// Now and then a bird or a few cross under the canopy.
	const flight = forestFPS * 10
	if bk, at := frame/flight, frame%flight; hash(bk, 81)%3 == 0 {
		lo, hi := f.edgeMax+1, g-3
		if hi > lo {
			speed := math.Max(1.2, float64(w+12)/float64(flight*8/10))
			y0 := lo + int(hash(bk, 82)%uint32(hi-lo))
			right := hash(bk, 83)%2 == 0
			for i := 0; i < 1+int(hash(bk, 84)%3); i++ {
				d := speed*float64(at) - float64(i*3)
				x := int(d) - 2
				if !right {
					x = w + 1 - int(d)
				}
				y := y0 + i%2 + int(math.Round(0.6*math.Sin(float64(at+i*7)*0.2)))
				if !in(x, y) || f.depth[y*w+x] == forestNear {
					continue
				}
				gl := 'v'
				if (at/3+i)%2 == 1 {
					gl = '-'
				}
				set(x, y, gl, forestShadow, bgAt(x, y))
			}
		}
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

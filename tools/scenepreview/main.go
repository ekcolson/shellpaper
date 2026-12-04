// scenepreview renders frames of a backdrop scene to PNG, faded the way
// shellpaper shows it, with optional sample shell text laid over it to
// judge readability.
//
//	go run . -scene forest -t 20 -o /tmp/forest.png
//	go run . -scene forest -t 0,10,20,30 -o /tmp/forest.png   # a strip of frames
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/cell"
	"github.com/ekcolson/shellpaper/internal/scenes"
)

var sample = []string{
	"you@host ~/shellpaper $ ls -la",
	"drwxr-xr-x  12 you     you      4096 Dec  2 14:02 .",
	"-rw-r--r--   1 you     you     11357 Dec  2 14:02 LICENSE",
	"-rw-r--r--   1 you     you      8812 Dec  2 14:02 README.md",
	"drwxr-xr-x   2 you     you      4096 Dec  2 14:05 backdrop",
	"you@host ~/shellpaper $ git log --oneline -3",
	"a1b2c3d backdrop: add the library scene",
	"9f8e7d6 backdrop: add the fish tank",
	"you@host ~/shellpaper $ _",
}

func main() {
	name := flag.String("scene", "forest", "scene name")
	times := flag.String("t", "20", "comma-separated times in seconds")
	w := flag.Int("w", 120, "columns")
	h := flag.Int("h", 40, "rows")
	opacity := flag.Float64("opacity", 1, "fade toward the base colour, 0..1")
	base := flag.String("base", "141714", "terminal background, hex")
	fgHex := flag.String("fg", "EBDBB2", "text colour, hex")
	text := flag.Bool("text", true, "lay sample shell text over the scene")
	out := flag.String("o", "preview.png", "output PNG")
	fontPath := flag.String("font", "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf", "monospace TTF")
	flag.Parse()

	scene := scenes.New(*name)
	if scene == nil {
		log.Fatalf("no scene %q (have %v)", *name, scenes.Names())
	}
	br, bg, bb := hex(*base)
	scene = scenes.Fade(scene, cell.NewColorRGB(br, bg, bb), *opacity)
	fr, fgc, fb := hex(*fgHex)
	fg := color.RGBA{fr, fgc, fb, 255}

	data, err := os.ReadFile(*fontPath)
	if err != nil {
		log.Fatal(err)
	}
	ft, err := opentype.Parse(data)
	if err != nil {
		log.Fatal(err)
	}
	face, err := opentype.NewFace(ft, &opentype.FaceOptions{Size: 14, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		log.Fatal(err)
	}
	adv, _ := face.GlyphAdvance('M')
	cw := adv.Ceil()
	met := face.Metrics()
	ch := (met.Ascent + met.Descent).Ceil()

	var ts []float64
	for _, s := range strings.Split(*times, ",") {
		v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
		if err != nil {
			log.Fatal(err)
		}
		ts = append(ts, v)
	}

	gap := 6
	img := image.NewRGBA(image.Rect(0, 0, *w*cw, len(ts)*(*h*ch+gap)-gap))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.RGBA{60, 60, 60, 255}}, image.Point{}, draw.Src)
	buf := buffer.NewBuffer(cell.Rect{Width: uint16(*w), Height: uint16(*h)})
	d := &font.Drawer{Dst: img, Face: face}

	for fi, sec := range ts {
		// Step up to the time so scenes that keep state see a run of frames.
		iv := scene.Interval()
		if iv <= 0 {
			iv = time.Second / 10
		}
		target := time.Duration(sec * float64(time.Second))
		start := target - 3*time.Second
		if start < 0 {
			start = 0
		}
		for at := start; at < target; at += iv {
			scene.Render(buf, at)
		}
		scene.Render(buf, target)
		oy := fi * (*h*ch + gap)
		for y := 0; y < *h; y++ {
			for x := 0; x < *w; x++ {
				c := buf.Content[y*(*w)+x]
				cbg := rgba(c.Style.Bg, color.RGBA{br, bg, bb, 255})
				cfg := rgba(c.Style.Fg, fg)
				r := c.Content
				if *text && y < len(sample) && x < len([]rune(sample[y])) {
					r = []rune(sample[y])[x]
					cfg = fg
				}
				px, py := x*cw, oy+y*ch
				draw.Draw(img, image.Rect(px, py, px+cw, py+ch), &image.Uniform{cbg}, image.Point{}, draw.Src)
				if r != ' ' && r != 0 {
					if blockGlyph(img, r, px, py, cw, ch, cfg) {
						continue
					}
					d.Src = &image.Uniform{cfg}
					d.Dot = fixed.P(px, py+met.Ascent.Ceil())
					d.DrawString(string(r))
				}
			}
		}
	}
	f, err := os.Create(*out)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
	fmt.Println(*out)
}

// blockGlyph draws the block elements as exact rectangles, as a terminal does.
func blockGlyph(img *image.RGBA, r rune, px, py, cw, ch int, c color.RGBA) bool {
	fill := func(x0, y0, x1, y1 int) {
		draw.Draw(img, image.Rect(px+x0, py+y0, px+x1, py+y1), &image.Uniform{c}, image.Point{}, draw.Src)
	}
	switch r {
	case '█':
		fill(0, 0, cw, ch)
	case '▀':
		fill(0, 0, cw, ch/2)
	case '▄':
		fill(0, ch/2, cw, ch)
	case '▌':
		fill(0, 0, cw/2, ch)
	case '▐':
		fill(cw/2, 0, cw, ch)
	case '▁':
		fill(0, ch*7/8, cw, ch)
	case '▂':
		fill(0, ch*6/8, cw, ch)
	case '▃':
		fill(0, ch*5/8, cw, ch)
	case '▅':
		fill(0, ch*3/8, cw, ch)
	case '▆':
		fill(0, ch*2/8, cw, ch)
	case '▇':
		fill(0, ch/8, cw, ch)
	case '▔':
		fill(0, 0, cw, ch/8)
	case '▏':
		fill(0, 0, cw/8+1, ch)
	case '▕':
		fill(cw-cw/8-1, 0, cw, ch)
	default:
		return false
	}
	return true
}

func rgba(c cell.Color, def color.RGBA) color.RGBA {
	if c.Type() != cell.ColorRGB {
		return def
	}
	r, g, b := c.RGB()
	return color.RGBA{r, g, b, 255}
}

func hex(s string) (uint8, uint8, uint8) {
	v, err := strconv.ParseUint(strings.TrimPrefix(s, "#"), 16, 32)
	if err != nil {
		log.Fatal(err)
	}
	return uint8(v >> 16), uint8(v >> 8), uint8(v)
}

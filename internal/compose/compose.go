// Package compose lays a terminal's cells over an animated scene.
package compose

import (
	"time"

	"github.com/ekcolson/shellpaper/internal/buffer"
	"github.com/ekcolson/shellpaper/internal/cell"
)

// Backdrop is an animated scene drawn behind the shell. It works in every
// terminal that has 256 colours or more: the scene is made of ordinary cells,
// so there is no image protocol to support.
//
// The shell's cells are laid over the scene by one rule: a cell whose
// background is the terminal default is transparent. A blank cell takes the
// scene's cell whole, glyph and all; a cell with text keeps its glyph and
// foreground and takes the scene's background colour. A cell with a
// background colour of its own, a reversed cell and an image cell hide the
// scene.
//
// What reaches the terminal is a cell diff, so a scene costs only the cells it
// changes from one frame to the next.
type Backdrop interface {
	// Render paints the scene at time t, measured from when the backdrop
	// was set, into dst, which covers the whole screen. Every cell must be
	// painted: dst still holds the previous frame. Glyphs must be one column
	// wide. Render runs once per frame and must not allocate once dst has
	// kept its size.
	Render(dst *buffer.Buffer, t time.Duration)

	// Interval is how often the scene changes. Zero means the scene is
	// still.
	Interval() time.Duration
}

// ComposeBackdrop lays the cells in dst over the scene in bg, cell for cell,
// by the rule described on Backdrop. The two slices must be the same length.
func ComposeBackdrop(dst, bg []cell.Cell) {
	bg = bg[:len(dst)]
	for i := range dst {
		c := &dst[i]
		if c.Style.Bg.Type() != cell.ColorDefault || c.Style.Modifier&cell.ModifierReverse != 0 || c.Content == cell.RuneImage {
			continue
		}
		if c.Content == ' ' && c.Style == (cell.Style{}) {
			*c = bg[i]
			continue
		}
		c.Style.Bg = bg[i].Style.Bg
	}
}

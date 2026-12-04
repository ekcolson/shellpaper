package vt

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func irmLine(e *Emulator, y int) string {
	var b strings.Builder
	for x := 0; x < e.Width(); x++ {
		c := e.CellAt(x, y)
		switch {
		case c != nil && c.Content == "" && c.Width == 0:
			// the second column of a wide character
		case c != nil && c.Content != "":
			b.WriteString(c.Content)
		default:
			b.WriteByte(' ')
		}
	}
	return strings.TrimRight(b.String(), " ")
}

func TestInsertReplaceMode(t *testing.T) {
	cases := []struct {
		name, in, want string
	}{
		{"insert pushes the line right", "abcdef\r\x1b[2C\x1b[4hXY\x1b[4l", "abXYcdef"},
		{"replace is the default", "abcdef\r\x1b[2CXY", "abXYef"},
		{"reset returns to replace", "abcdef\r\x1b[4h\x1b[4l\x1b[2CX", "abXdef"},
		{"text pushed past the edge is lost", "abcdefghij\r\x1b[4hX\x1b[4l", "Xabcdefghi"},
		{"a wide character takes two cells", "abcd\r\x1b[1C\x1b[4h世\x1b[4l", "a世bcd"},
	}
	for _, c := range cases {
		e := NewEmulator(10, 2)
		_, _ = e.Write([]byte(c.in))
		if got := irmLine(e, 0); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestInsertReplaceModeIsTracked(t *testing.T) {
	e := NewEmulator(10, 2)
	_, _ = e.Write([]byte("\x1b[4h"))
	if !e.isModeSet(ansi.ModeInsertReplace) {
		t.Fatal("IRM not set after CSI 4 h")
	}
	_, _ = e.Write([]byte("\x1bc")) // RIS
	if e.isModeSet(ansi.ModeInsertReplace) {
		t.Fatal("IRM still set after a reset")
	}
}

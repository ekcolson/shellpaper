package main

import (
	"encoding/base64"
	"strings"
)

// registerOscHandlers sets up the OSC sequences from the shell that the
// wrapper acts on itself rather than leaving to the emulator.
func (s *session) registerOscHandlers() {
	s.emu.RegisterOscHandler(oscLive, s.markLive)
	s.emu.RegisterOscHandler(52, s.programCopy)
}

// programCopy handles OSC 52 from a program in the shell: herdr or tmux
// finishing a mouse selection, an editor's yank, a copy over SSH. The
// emulator has nowhere to put it, so without this the copy was lost. The
// text goes to the clipboard the way the wrapper's own selection does.
//
// Only writes are honoured. A query ("?") would hand the user's clipboard to
// whatever program asked, perhaps one on another machine, so it is dropped.
func (s *session) programCopy(data []byte) bool {
	f := strings.SplitN(string(data), ";", 3)
	if len(f) != 3 || f[2] == "?" {
		return true
	}
	b, err := base64.StdEncoding.DecodeString(f[2])
	if err != nil {
		if b, err = base64.RawStdEncoding.DecodeString(f[2]); err != nil {
			return true
		}
	}
	s.copyText(string(b))
	return true
}

// copyText puts text on the user's clipboard: through the system's clipboard
// tool on this machine, or else as OSC 52 to the terminal (see copySelection).
func (s *session) copyText(text string) {
	if text == "" {
		return
	}
	if copyLocal(text) {
		return
	}
	s.write("\x1b]52;c;" + base64.StdEncoding.EncodeToString([]byte(text)) + "\x07")
}

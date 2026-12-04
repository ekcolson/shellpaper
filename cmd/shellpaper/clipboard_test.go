package main

import (
	"encoding/base64"
	"os"
	"runtime"
	"strings"
	"testing"
)

func osc52(text string) string {
	return "\x1b]52;c;" + base64.StdEncoding.EncodeToString([]byte(text)) + "\a"
}

// A program in the shell that copies with OSC 52 — herdr or tmux finishing a
// mouse selection, Claude Code, vim over SSH — reaches the user's clipboard.
// The emulator used to swallow the sequence, so nothing was copied.
func TestProgramCopiesReachTheClipboard(t *testing.T) {
	s, out := testSession(t, "")
	s.registerOscHandlers()
	_, _ = s.emu.Write([]byte(osc52("copied in herdr")))
	if got := clipboard(t, sent(t, out)); got != "copied in herdr" {
		t.Fatalf("copied %q", got)
	}

	// ST as the terminator works as BEL does.
	_, _ = s.emu.Write([]byte("\x1b]52;c;" + base64.StdEncoding.EncodeToString([]byte("st ended")) + "\x1b\\"))
	if got := clipboard(t, sent(t, out)); got != "st ended" {
		t.Fatalf("copied %q", got)
	}
}

// Reading the clipboard is not passed on: a program in the shell, perhaps on
// another machine, has no business reading what the user copied. Nor is a
// payload that is not base64.
func TestProgramsCannotReadTheClipboard(t *testing.T) {
	s, out := testSession(t, "")
	s.registerOscHandlers()
	_, _ = s.emu.Write([]byte("\x1b]52;c;?\a\x1b]52;c;not*base64\a"))
	if got := sent(t, out); strings.Contains(got, "\x1b]52") {
		t.Fatalf("passed on %q", got)
	}
}

// On this machine a program's copy goes through the system clipboard tool,
// as the wrapper's own selection does, and is not sent as OSC 52 as well.
func TestProgramCopiesUseTheSystemClipboard(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake clipboard tool is a POSIX shell script")
	}
	dir := t.TempDir()
	log := dir + "/calls"
	tool := "#!/bin/sh\nprintf '%s|' \"$*\" >> '" + log + "'\n/bin/cat >> '" + log + "'\necho >> '" + log + "'\n"
	if err := os.WriteFile(dir+"/wl-copy", []byte(tool), 0o755); err != nil {
		t.Fatal(err)
	}
	s, out := testSession(t, "")
	s.registerOscHandlers()
	t.Setenv("PATH", dir)
	t.Setenv("WAYLAND_DISPLAY", "wayland-test")
	t.Setenv("SSH_TTY", "")
	t.Setenv("SSH_CONNECTION", "")
	_, _ = s.emu.Write([]byte(osc52("hello")))
	calls, _ := os.ReadFile(log)
	if string(calls) != "|hello\n--primary|hello\n" {
		t.Fatalf("clipboard tool called as %q", calls)
	}
	if strings.Contains(sent(t, out), "\x1b]52") {
		t.Fatal("OSC 52 sent as well")
	}
}

// Package termcaps guesses what the outer terminal can draw, from the
// environment.
package termcaps

import (
	"os"
	"runtime"
	"strconv"
	"strings"
)

// CapabilityProfile holds what the outer terminal is known to support.
type CapabilityProfile struct {
	TrueColor bool
	Colors256 bool

	// EraseChar enables ECH (CSI n X) for runs of blanks. It is ECMA-48 and
	// implemented essentially everywhere, so it is on by default.
	EraseChar bool
	// RepeatChar enables REP (CSI n b) for runs of one glyph. Also ECMA-48, but
	// unevenly implemented — a terminal without it would print the escape and
	// corrupt the frame — so it stays off unless the terminal is recognised.
	RepeatChar bool
	// Hyperlinks enables OSC 8. A terminal that does not implement it is
	// supposed to swallow the sequence, but the ones that do not would print
	// the URL into the frame, so it stays off unless the terminal is
	// recognised.
	Hyperlinks bool
}

// DetectCapabilities guesses the outer terminal's capabilities from
// environment variables.
func DetectCapabilities() CapabilityProfile {
	profile := CapabilityProfile{EraseChar: true}

	term := os.Getenv("TERM")
	if term == "dumb" {
		profile.EraseChar = false
	}

	colorterm := os.Getenv("COLORTERM")
	if colorterm == "truecolor" || colorterm == "24bit" {
		profile.TrueColor = true
		profile.Colors256 = true
	}

	if strings.Contains(term, "direct") {
		profile.TrueColor = true
		profile.Colors256 = true
	} else if strings.Contains(term, "256color") {
		profile.Colors256 = true
	}

	termProg := os.Getenv("TERM_PROGRAM")
	if termProg == "kitty" || termProg == "WezTerm" || termProg == "Ghostty" || termProg == "iTerm.app" || appleTrueColor(termProg) {
		profile.TrueColor = true
		profile.Colors256 = true
	}
	// Windows Terminal sets neither COLORTERM nor TERM, only WT_SESSION
	// (passed on into WSL too), and draws 24-bit colour; so does the Windows
	// console itself with VT processing on, which the driver requires —
	// on Windows, a terminal that names itself nowhere is one of the two.
	if os.Getenv("WT_SESSION") != "" || runtime.GOOS == "windows" && term == "" && termProg == "" {
		profile.TrueColor = true
		profile.Colors256 = true
	}
	// WSL started outside Windows Terminal (wsl.exe from a shortcut, the
	// Start menu, Run) arrives with no WT_SESSION and only the xterm-256color
	// TERM that WSL sets by default. Its window is still a Windows console
	// host, which draws 24-bit colour; without this the dark scenes collapse
	// onto the 256-colour grey ramp. A terminal that names itself in
	// TERM_PROGRAM (tmux, VS Code) is left to the checks above.
	if os.Getenv("WSL_DISTRO_NAME") != "" && termProg == "" && term != "dumb" {
		profile.TrueColor = true
		profile.Colors256 = true
	}
	if termProg == "Apple_Terminal" {
		profile.Colors256 = true
	}

	// REP is only enabled where it is known to work. Apple's Terminal says
	// xterm but ignores REP for box drawing, so it is left out.
	switch {
	case termProg == "Apple_Terminal":
	case termProg == "kitty", termProg == "WezTerm", termProg == "Ghostty",
		termProg == "foot", termProg == "iTerm.app":
		profile.RepeatChar = true
	case strings.HasPrefix(term, "xterm"), strings.HasPrefix(term, "vte"),
		strings.HasPrefix(term, "kitty"), strings.HasPrefix(term, "foot"),
		strings.HasPrefix(term, "alacritty"), strings.HasPrefix(term, "wezterm"):
		profile.RepeatChar = true
	}

	switch {
	case termProg == "kitty", termProg == "WezTerm", termProg == "Ghostty",
		termProg == "foot", termProg == "iTerm.app", termProg == "vscode":
		profile.Hyperlinks = true
	}
	// Matched anywhere in TERM: kitty sets TERM to "xterm-kitty" and Ghostty
	// to "xterm-ghostty".
	for _, name := range hyperlinkTerms {
		if strings.Contains(term, name) {
			profile.Hyperlinks = true
			break
		}
	}
	if os.Getenv("VTE_VERSION") != "" || os.Getenv("WT_SESSION") != "" ||
		os.Getenv("KONSOLE_VERSION") != "" {
		profile.Hyperlinks = true
	}

	switch os.Getenv("SHELLPAPER_HYPERLINKS") {
	case "1":
		profile.Hyperlinks = true
	case "0":
		profile.Hyperlinks = false
	}
	switch os.Getenv("SHELLPAPER_REP") {
	case "1":
		profile.RepeatChar = true
	case "0":
		profile.RepeatChar = false
	}

	return profile
}

// appleTrueColor reports whether this is Apple's Terminal at a version with
// 24-bit colour (470 and later).
func appleTrueColor(termProg string) bool {
	if termProg != "Apple_Terminal" {
		return false
	}
	v := os.Getenv("TERM_PROGRAM_VERSION")
	if i := strings.IndexByte(v, '.'); i >= 0 {
		v = v[:i]
	}
	n, err := strconv.Atoi(v)
	return err == nil && n >= 470
}

// hyperlinkTerms are the TERM fragments of terminals that implement OSC 8.
var hyperlinkTerms = []string{"kitty", "ghostty", "foot", "wezterm", "alacritty", "konsole", "contour", "vte", "gnome"}

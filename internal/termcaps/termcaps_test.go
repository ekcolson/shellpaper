package termcaps

import "testing"

// clearEnv blanks every variable DetectCapabilities reads, so the host
// running the tests does not leak into them.
func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"TERM", "COLORTERM", "TERM_PROGRAM", "TERM_PROGRAM_VERSION", "WT_SESSION", "WSL_DISTRO_NAME"} {
		t.Setenv(k, "")
	}
}

func TestWSLWithoutWindowsTerminalIsTrueColor(t *testing.T) {
	clearEnv(t)
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("WSL_DISTRO_NAME", "Ubuntu")
	p := DetectCapabilities()
	if !p.TrueColor || !p.Colors256 {
		t.Fatalf("WSL console: TrueColor=%v Colors256=%v, want both", p.TrueColor, p.Colors256)
	}
}

func TestWSLLeavesNamedTerminalsAlone(t *testing.T) {
	clearEnv(t)
	t.Setenv("TERM", "screen-256color")
	t.Setenv("TERM_PROGRAM", "tmux")
	t.Setenv("WSL_DISTRO_NAME", "Ubuntu")
	if p := DetectCapabilities(); p.TrueColor {
		t.Fatal("tmux under WSL without COLORTERM: TrueColor on, want the 256-colour fallback")
	}
}

func TestPlain256ColorStays256(t *testing.T) {
	clearEnv(t)
	t.Setenv("TERM", "xterm-256color")
	p := DetectCapabilities()
	if p.TrueColor || !p.Colors256 {
		t.Fatalf("plain xterm-256color: TrueColor=%v Colors256=%v, want false/true", p.TrueColor, p.Colors256)
	}
}

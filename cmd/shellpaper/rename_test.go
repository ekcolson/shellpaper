package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestSettingsPath(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/x")
	if got := settingsPath(); got != filepath.FromSlash("/x/shellpaper/shellpaper.conf") {
		t.Fatalf("settingsPath() = %q", got)
	}
	if got := userScenesDir(); got != filepath.FromSlash("/x/shellpaper/scenes") {
		t.Fatalf("userScenesDir() = %q", got)
	}
}

func TestSocketDirLength(t *testing.T) {
	sock := "4194304.sock"
	room := 100 - len("/shellpaper/"+sock)
	fits := "/" + strings.Repeat("r", room-1)
	t.Setenv("XDG_RUNTIME_DIR", fits)
	if d := controlDir(); d != filepath.Join(fits, "shellpaper") {
		t.Fatalf("a runtime dir of %d bytes was not used: %q", len(fits), d)
	}
	if n := len(filepath.Join(controlDir(), sock)); n > 100 {
		t.Fatalf("socket path is %d bytes", n)
	}
	t.Setenv("XDG_RUNTIME_DIR", fits+"r")
	d := controlDir()
	if strings.HasPrefix(d, fits) || !strings.Contains(filepath.Base(d), "shellpaper") {
		t.Fatalf("a too-long runtime dir was not avoided: %q", d)
	}
}

var legacyEnv = regexp.MustCompile(`LIMONI_BACKDROP(_SHELL)?\b`)

func TestHookBlocks(t *testing.T) {
	for _, sh := range []string{"bash", "zsh", "fish", "pwsh"} {
		text := hookText(sh, "/bin/shellpaper")
		if !strings.Contains(text, "shellpaper") {
			t.Errorf("%s hook does not name shellpaper", sh)
		}
		if sh != "fish" && !strings.Contains(text, blockStart) {
			t.Errorf("%s hook has no %q", sh, blockStart)
		}
		if sh == "pwsh" && !strings.Contains(text, "SHELLPAPER_HOOK") {
			t.Errorf("pwsh hook has no SHELLPAPER_HOOK marker")
		}
		rest := legacyEnv.ReplaceAllString(text, "")
		if strings.Contains(rest, "LIMONI") || strings.Contains(rest, "backdrop-shell") {
			t.Errorf("%s hook still names limoni/backdrop-shell:\n%s", sh, text)
		}
	}
	if blockStart != "# >>> shellpaper >>>" || blockEnd != "# <<< shellpaper <<<" {
		t.Fatalf("markers %q %q", blockStart, blockEnd)
	}
}

// A shellpaper started inside a still-running old backdrop-shell counts as
// nested, so the switch-over never draws two scenes.
func TestNestedLegacy(t *testing.T) {
	const tty = "/dev/pts/7"
	t.Setenv("SHELLPAPER_SHELL", tty)
	t.Setenv("LIMONI_BACKDROP_SHELL", "")
	if !nestedOn(tty) {
		t.Error("SHELLPAPER_SHELL on this tty is not nested")
	}
	t.Setenv("SHELLPAPER_SHELL", "")
	t.Setenv("LIMONI_BACKDROP_SHELL", tty)
	if !nestedOn(tty) {
		t.Error("legacy LIMONI_BACKDROP_SHELL on this tty is not nested")
	}
	if nestedOn("/dev/pts/8") {
		t.Error("another tty counts as nested")
	}
}

func TestHookSkipsLegacyOff(t *testing.T) {
	for _, sh := range []string{"bash", "zsh", "fish"} {
		text := hookText(sh, "/bin/shellpaper")
		for _, want := range []string{"SHELLPAPER", "LIMONI_BACKDROP", "SHELLPAPER_SHELL", "LIMONI_BACKDROP_SHELL"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s hook does not check %s", sh, want)
			}
		}
	}
}

// No string the program shows or writes names limoni or backdrop-shell,
// apart from the legacy variables checked above and the migration code that
// reads limoni's old config. Comments are not checked: the source is not
// what users see.
func TestNoLimoniStrings(t *testing.T) {
	bad := regexp.MustCompile(`(?i)limoni|backdrop-shell`)
	root := filepath.Join("..", "..")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if name == ".git" || name == ".superpowers" || name == "docs" || name == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		switch {
		case strings.HasSuffix(name, "_test.go"), strings.HasPrefix(name, "migrate"):
			return nil
		case strings.HasSuffix(name, ".go"):
			f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if err != nil {
				return err
			}
			ast.Inspect(f, func(n ast.Node) bool {
				if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
					if bad.MatchString(legacyEnv.ReplaceAllString(lit.Value, "")) {
						t.Errorf("%s: %s", path, lit.Value)
					}
				}
				return true
			})
		case strings.HasSuffix(name, ".sh"), strings.HasSuffix(name, ".ps1"):
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for i, line := range strings.Split(string(b), "\n") {
				if bad.MatchString(legacyEnv.ReplaceAllString(line, "")) {
					t.Errorf("%s:%d: %s", path, i+1, line)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

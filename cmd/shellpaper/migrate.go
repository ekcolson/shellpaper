package main

// Moving over from limoni's backdrop-shell, which shellpaper grew out of:
// its settings and scene programs are copied once, and its shell hooks are
// taken out so the two never both start.

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/ekcolson/shellpaper/internal/scenes"
)

const (
	limoniBlockStart = "# >>> limoni backdrop >>>"
	limoniBlockEnd   = "# <<< limoni backdrop <<<"
)

// migrateFromLimoni copies <cfgDir>/limoni/backdrop.conf and
// <cfgDir>/limoni/scenes into <cfgDir>/shellpaper, but only when there is no
// shellpaper directory yet, and says in one line what it copied.
func migrateFromLimoni(cfgDir string, stderr io.Writer) (bool, error) {
	dst := filepath.Join(cfgDir, "shellpaper")
	if _, err := os.Stat(dst); err == nil || !errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	src := filepath.Join(cfgDir, "limoni")
	conf := filepath.Join(src, "backdrop.conf")
	sceneDir := filepath.Join(src, "scenes")
	var copied []string
	if _, err := os.Stat(conf); err == nil {
		if err := copyFile(conf, filepath.Join(dst, "shellpaper.conf")); err != nil {
			return false, err
		}
		copied = append(copied, "settings")
	}
	if st, err := os.Stat(sceneDir); err == nil && st.IsDir() {
		if err := copyTree(sceneDir, filepath.Join(dst, "scenes")); err != nil {
			return false, err
		}
		copied = append(copied, "scene programs")
	}
	if len(copied) == 0 {
		return false, nil
	}
	fmt.Fprintf(stderr, "shellpaper: copied your %s from %s to %s\n", strings.Join(copied, " and "), tilde(src), tilde(dst))
	if err := fixRemovedScene(filepath.Join(dst, "shellpaper.conf"), stderr); err != nil {
		return true, err
	}
	return true, nil
}

// limoniOnlyScenes are limoni's own scenes, which shellpaper does not ship.
var limoniOnlyScenes = map[string]bool{"aurora": true, "city": true, "starfield": true, "synthwave": true}

// fixRemovedScene rewrites a copied settings file that names one of
// limoni's own scenes to the default scene, and says so once.
func fixRemovedScene(path string, stderr io.Writer) error {
	if _, err := os.Stat(path); err != nil {
		return nil
	}
	s, err := loadSettings(path)
	if err != nil || !limoniOnlyScenes[s.Scene] {
		return err
	}
	fmt.Fprintf(stderr, "shellpaper: the %s scene isn't part of shellpaper; switched to %s (change it with: shellpaper enable -scene NAME)\n", s.Scene, scenes.Default)
	s.Scene = scenes.Default
	return s.save(path)
}

func copyFile(src, dst string) error {
	st, err := os.Stat(src)
	if err != nil {
		return err
	}
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dst, b, st.Mode().Perm())
}

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		return copyFile(path, target)
	})
}

// loadSettingsChecked loads the settings and replaces a scene shellpaper does
// not know (one of limoni's, from a migrated file) with the default, with
// one note on stderr.
func loadSettingsChecked(path string, stderr io.Writer) (settings, error) {
	s, err := loadSettings(path)
	if s.Scene != "" && s.Scene != randomScene && scenes.New(s.Scene) == nil {
		if _, ok := localScenes()[s.Scene]; !ok {
			fmt.Fprintf(stderr, "shellpaper: there is no scene %q any more; showing %s instead (change it with: shellpaper enable -scene NAME)\n", s.Scene, scenes.Default)
			s.Scene = scenes.Default
		}
	}
	return s, err
}

// removeLimoniHooks takes limoni's hook out of the bash and zsh start-up
// files and the PowerShell profiles, backing each changed file up first as
// <file>.bak-shellpaper, and deletes limoni's fish hook.
func removeLimoniHooks(home, cfgDir string) error {
	zdot := os.Getenv("ZDOTDIR")
	if zdot == "" {
		zdot = home
	}
	files := []string{filepath.Join(home, ".bashrc"), filepath.Join(zdot, ".zshrc")}
	for _, h := range platformHooks() {
		files = append(files, h.file)
	}
	for _, f := range files {
		old, err := os.ReadFile(f)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		rest, found := removeMarked(string(old), limoniBlockStart, limoniBlockEnd)
		if !found {
			continue
		}
		if err := os.WriteFile(f+".bak-shellpaper", old, 0o600); err != nil {
			return err
		}
		if err := writeInPlace(f, rest); err != nil {
			return err
		}
		fmt.Printf("  removed old limoni hook  %s (backup: %s)\n", tilde(f), tilde(f+".bak-shellpaper"))
	}
	fish := filepath.Join(cfgDir, "fish", "conf.d", "limoni-backdrop.fish")
	if err := os.Remove(fish); err == nil {
		fmt.Printf("  removed old limoni hook  %s\n", tilde(fish))
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

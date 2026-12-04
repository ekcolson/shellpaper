package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestMigrateCopies(t *testing.T) {
	cfg := t.TempDir()
	conf := "scene = tomb\nopacity = 0.4\n"
	writeFile(t, filepath.Join(cfg, "limoni", "backdrop.conf"), conf)
	writeFile(t, filepath.Join(cfg, "limoni", "scenes", "glow.sh"), "#!/bin/sh\n")
	var out bytes.Buffer
	migrated, err := migrateFromLimoni(cfg, &out)
	if err != nil || !migrated {
		t.Fatalf("migrated=%v err=%v", migrated, err)
	}
	if got := readFile(t, filepath.Join(cfg, "shellpaper", "shellpaper.conf")); got != conf {
		t.Errorf("conf = %q", got)
	}
	if got := readFile(t, filepath.Join(cfg, "shellpaper", "scenes", "glow.sh")); got != "#!/bin/sh\n" {
		t.Errorf("scene = %q", got)
	}
	if n := strings.Count(strings.TrimRight(out.String(), "\n"), "\n"); n != 0 || out.Len() == 0 {
		t.Errorf("want exactly one line, got %q", out.String())
	}
}

// A limoni config naming one of limoni's own scenes is fixed once, when it
// is copied, so later starts say nothing.
func TestMigrateFixesRemovedScene(t *testing.T) {
	fakeHome(t)
	cfg := configDir()
	writeFile(t, filepath.Join(cfg, "limoni", "backdrop.conf"), "scene = aurora\nopacity = 0.3\n")
	var out bytes.Buffer
	if _, err := migrateFromLimoni(cfg, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "aurora") {
		t.Errorf("migration did not mention the removed scene: %q", out.String())
	}
	s, err := loadSettings(settingsPath())
	if err != nil || s.Scene != "forest" || s.Opacity != 0.3 {
		t.Fatalf("copied settings %+v, %v", s, err)
	}
	var later bytes.Buffer
	if _, err := loadSettingsChecked(settingsPath(), &later); err != nil || later.Len() != 0 {
		t.Fatalf("a later start still says %q", later.String())
	}
}

func TestMigrateNoOverwrite(t *testing.T) {
	cfg := t.TempDir()
	writeFile(t, filepath.Join(cfg, "limoni", "backdrop.conf"), "scene = tomb\n")
	if err := os.MkdirAll(filepath.Join(cfg, "shellpaper"), 0o755); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	migrated, err := migrateFromLimoni(cfg, &out)
	if err != nil || migrated || out.Len() != 0 {
		t.Fatalf("migrated=%v err=%v out=%q", migrated, err, out.String())
	}
	if _, err := os.Stat(filepath.Join(cfg, "shellpaper", "shellpaper.conf")); err == nil {
		t.Fatal("an existing shellpaper dir was written to")
	}
}

func TestMigrateNothingToDo(t *testing.T) {
	cfg := t.TempDir()
	var out bytes.Buffer
	migrated, err := migrateFromLimoni(cfg, &out)
	if err != nil || migrated || out.Len() != 0 {
		t.Fatalf("migrated=%v err=%v out=%q", migrated, err, out.String())
	}
	if _, err := os.Stat(filepath.Join(cfg, "shellpaper")); err == nil {
		t.Fatal("a shellpaper dir was created from nothing")
	}
}

// A migrated config may name one of limoni's scenes, which shellpaper does
// not have: it starts on the default and says so once.
func TestRemovedSceneFallsBack(t *testing.T) {
	fakeHome(t)
	writeFile(t, settingsPath(), "scene = aurora\nopacity = 0.3\n")
	var out bytes.Buffer
	s, err := loadSettingsChecked(settingsPath(), &out)
	if err != nil {
		t.Fatal(err)
	}
	if s.Scene != "forest" || s.Opacity != 0.3 {
		t.Fatalf("settings %+v", s)
	}
	if !strings.Contains(out.String(), "aurora") || strings.Count(out.String(), "\n") != 1 {
		t.Fatalf("note = %q", out.String())
	}
}

const limoniBlock = "# >>> limoni backdrop >>> added by \"backdrop-shell enable\"\nif true; then exec backdrop-shell; fi\n# <<< limoni backdrop <<<\n"

// An enable that fails (a typo'd flag, -h, a scene that doesn't exist) must
// leave the old hook in place: otherwise new terminals open with no scene.
func TestFailedEnableKeepsLimoniHook(t *testing.T) {
	home := fakeHome(t)
	bashrc := filepath.Join(home, ".bashrc")
	for _, args := range [][]string{{"-nosuchflag"}, {"-h"}, {"-scene", "aurora"}, {"-image", "/no/such.png"}, {"-shells", "nosuchshell"}} {
		writeFile(t, bashrc, limoniBlock)
		if len(args) < 2 || args[0] != "-shells" {
			args = append(args, "-shells", "bash")
		}
		_ = cmdEnable(args)
		if got := readFile(t, bashrc); got != limoniBlock {
			t.Errorf("enable %v changed .bashrc to %q", args, got)
		}
	}
}

func TestEnableRemovesLimoniHooks(t *testing.T) {
	home := fakeHome(t)
	cfg := configDir()
	user := "alias ll='ls -l'\nexport EDITOR=nano\n"
	bashrc := filepath.Join(home, ".bashrc")
	zshrc := filepath.Join(home, ".zshrc")
	fish := filepath.Join(cfg, "fish", "conf.d", "limoni-backdrop.fish")
	writeFile(t, bashrc, limoniBlock+user)
	writeFile(t, zshrc, limoniBlock+user)
	writeFile(t, fish, "if status is-interactive; exec backdrop-shell; end\n")

	if err := removeLimoniHooks(home, cfg); err != nil {
		t.Fatal(err)
	}
	for _, rc := range []string{bashrc, zshrc} {
		if got := readFile(t, rc); got != user {
			t.Errorf("%s = %q, want the user's lines only", rc, got)
		}
		if got := readFile(t, rc+".bak-shellpaper"); got != limoniBlock+user {
			t.Errorf("%s backup = %q", rc, got)
		}
	}
	if _, err := os.Stat(fish); err == nil {
		t.Error("limoni's fish hook is still there")
	}

	// enable itself runs it and then adds its own block.
	writeFile(t, bashrc, limoniBlock+user)
	if err := cmdEnable([]string{"-shells", "bash"}); err != nil {
		t.Fatal(err)
	}
	got := readFile(t, bashrc)
	if strings.Contains(got, "limoni backdrop") || !strings.Contains(got, blockStart) || !strings.HasSuffix(got, user) {
		t.Fatalf(".bashrc after enable = %q", got)
	}
}

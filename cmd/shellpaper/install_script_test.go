//go:build !windows

package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestVersionCommand(t *testing.T) {
	for _, a := range []string{"version", "-version", "--version"} {
		if handled, err := command([]string{a}); !handled || err != nil {
			t.Errorf("%s: handled=%v err=%v", a, handled, err)
		}
	}
}

// TestInstallScript builds a release with scripts/dist.sh, serves it as the
// releases site would, and runs scripts/install.sh against it in a fake home.
func TestInstallScript(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a release")
	}
	for _, tool := range []string{"sh", "curl", "tar", "go"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("no %s", tool)
		}
	}
	root, _ := filepath.Abs(filepath.Join("..", ".."))
	tmp := t.TempDir()
	dist := filepath.Join(tmp, "dist")
	build := exec.Command("sh", filepath.Join(root, "scripts", "dist.sh"), "0.0.0-test", dist)
	build.Env = append(os.Environ(), "SHELLPAPER_TARGETS="+runtime.GOOS+"/"+runtime.GOARCH)
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("dist.sh: %v\n%s", err, out)
	}

	serve := func(dir string) *httptest.Server {
		srv := httptest.NewServer(http.StripPrefix("/latest/download/", http.FileServer(http.Dir(dir))))
		t.Cleanup(srv.Close)
		return srv
	}

	install := func(base string, path string, args ...string) (home string, stderr string, err error) {
		home = filepath.Join(t.TempDir(), "home")
		os.MkdirAll(home, 0o755)
		cmd := exec.Command("sh", append([]string{filepath.Join(root, "scripts", "install.sh")}, args...)...)
		cmd.Env = []string{
			"HOME=" + home,
			"PATH=" + path,
			"SHELLPAPER_BASE_URL=" + base,
			"XDG_CONFIG_HOME=" + filepath.Join(home, ".config"),
			"XDG_RUNTIME_DIR=" + t.TempDir(),
		}
		var eb bytes.Buffer
		cmd.Stderr = &eb
		cmd.Stdout = &eb
		err = cmd.Run()
		return home, eb.String(), err
	}

	sysPath := os.Getenv("PATH")

	t.Run("installs", func(t *testing.T) {
		home, out, err := install(serve(dist).URL, sysPath, "-scene", "forest")
		if err != nil {
			t.Fatalf("install.sh: %v\n%s", err, out)
		}
		bin := filepath.Join(home, ".local", "bin", "shellpaper")
		// -version must not copy an old limoni config: it runs in a home
		// that has one, and must leave it alone.
		vhome := t.TempDir()
		writeFile(t, filepath.Join(vhome, ".config", "limoni", "backdrop.conf"), "scene = tomb\n")
		vcmd := exec.Command(bin, "-version")
		vcmd.Env = []string{"HOME=" + vhome, "PATH=" + sysPath, "XDG_CONFIG_HOME=" + filepath.Join(vhome, ".config"), "XDG_RUNTIME_DIR=" + t.TempDir()}
		v, err := vcmd.Output()
		if err != nil || strings.TrimSpace(string(v)) != "0.0.0-test" {
			t.Fatalf("%s -version = %q, %v", bin, v, err)
		}
		if _, err := os.Stat(filepath.Join(vhome, ".config", "shellpaper")); err == nil {
			t.Error("-version copied the limoni config")
		}
		rc, _ := os.ReadFile(filepath.Join(home, ".bashrc"))
		if !strings.Contains(string(rc), blockStart) {
			t.Errorf(".bashrc has no hook: %q\n%s", rc, out)
		}
		if !strings.Contains(out, "add") || !strings.Contains(out, ".local/bin") {
			t.Errorf("no PATH hint for a bin dir off PATH:\n%s", out)
		}
	})

	t.Run("bad checksum", func(t *testing.T) {
		bad := filepath.Join(tmp, "bad")
		os.MkdirAll(bad, 0o755)
		entries, _ := os.ReadDir(dist)
		for _, e := range entries {
			b, _ := os.ReadFile(filepath.Join(dist, e.Name()))
			os.WriteFile(filepath.Join(bad, e.Name()), b, 0o644)
		}
		sums, _ := os.ReadFile(filepath.Join(bad, "checksums.txt"))
		os.WriteFile(filepath.Join(bad, "checksums.txt"), bytes.ReplaceAll(sums, []byte("a"), []byte("b")), 0o644)
		home, out, err := install(serve(bad).URL, sysPath)
		if err == nil {
			t.Fatalf("a tampered checksum was accepted:\n%s", out)
		}
		if _, err := os.Stat(filepath.Join(home, ".local", "bin", "shellpaper")); err == nil {
			t.Fatal("a binary was installed despite the checksum")
		}
	})

	t.Run("unsupported arch", func(t *testing.T) {
		shim := t.TempDir()
		os.WriteFile(filepath.Join(shim, "uname"), []byte("#!/bin/sh\nif [ \"$1\" = -m ]; then echo sparc64; else exec /usr/bin/env -i PATH=/usr/bin:/bin uname \"$@\"; fi\n"), 0o755)
		home, out, err := install(serve(dist).URL, shim+":"+sysPath)
		if err == nil || !strings.Contains(out, "unsupported") {
			t.Fatalf("err=%v out=%s", err, out)
		}
		if _, err := os.Stat(filepath.Join(home, ".local", "bin", "shellpaper")); err == nil {
			t.Fatal("installed on an unsupported architecture")
		}
	})
}

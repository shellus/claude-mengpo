package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", d)
	for _, k := range providerKeys {
		t.Setenv(k, "")
	}
	for _, n := range []string{"cache/changelog.md", "cache/model-catalog/test.json", "cache/keep", "projects/work.jsonl", "settings.json", ".credentials.json"} {
		p := filepath.Join(d, n)
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return d
}

func TestPreviewAndSwitch(t *testing.T) {
	d := fixture(t)
	var calls []string
	auth := func(s string) error { calls = append(calls, s); return nil }
	invoke := func(s string) error { return run(strings.Fields(s), io.Discard, auth) }
	for _, s := range []string{"scan", "clean", "switch", "logout"} {
		if err := invoke(s); err != nil {
			t.Fatal(err)
		}
	}
	if len(calls) > 0 || invoke("verify") == nil || invoke("switch --force") == nil {
		t.Fatal("unsafe preview")
	}
	if err := invoke("switch --yes"); err != nil {
		t.Fatal(err)
	}
	if strings.Join(calls, ",") != "logout,login" {
		t.Fatal(calls)
	}
	for _, s := range []string{"verify", "clean --yes"} {
		if err := invoke(s); err != nil {
			t.Fatal(err)
		}
	}
	for _, n := range []string{"cache/keep", "projects/work.jsonl", "settings.json", ".credentials.json"} {
		b, err := os.ReadFile(filepath.Join(d, n))
		if err != nil || string(b) != "fixture" {
			t.Fatal(n)
		}
	}
}
func TestLogoutFailure(t *testing.T) {
	d := fixture(t)
	count := 0
	err := run([]string{"switch", "--yes"}, io.Discard, func(s string) error { count++; return errors.New("offline") })
	if err == nil || count != 1 {
		t.Fatal(err, count)
	}
	if _, err := os.Stat(filepath.Join(d, "cache/changelog.md")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ANTHROPIC_API_KEY", "fixture")
	if run([]string{"switch", "--yes"}, io.Discard, nil) == nil {
		t.Fatal("provider conflict")
	}
}
func TestLink(t *testing.T) {
	d := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", d)
	if err := os.Symlink(t.TempDir(), filepath.Join(d, "cache")); err != nil {
		t.Skip(err)
	}
	if run([]string{"clean", "--yes"}, io.Discard, nil) == nil {
		t.Fatal("link accepted")
	}
}
func TestEmpty(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	if err := run([]string{"clean", "--yes"}, io.Discard, nil); err != nil {
		t.Fatal(err)
	}
}

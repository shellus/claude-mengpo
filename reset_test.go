package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func put(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReset(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	d := filepath.Join(home, ".claude")
	const config = `{"knownAccounts":["secret"],"oauthAccount":{},"projects":{"p":9007199254740993},"mcpServers":{},"cachedFlags":true}`
	names := []string{".claude.json", ".claude.json.backup", ".claude/.claude.json", ".claude/backups/.claude.json.backup.123"}
	for _, n := range names {
		put(t, home, n, config)
	}
	put(t, d, ".credentials.json", `{"claudeAiOauth":{},"other":"keep"}`)
	for _, n := range []string{"projects/p.jsonl", "history.jsonl", "skills/tool", "settings.json", "backups/other"} {
		put(t, d, n, "keep")
	}
	for _, n := range []string{"cache/a", "debug/a", "telemetry/a", "daemon.log"} {
		put(t, d, n, "discard")
	}
	var out bytes.Buffer
	invoke := func(s string) error { return run(strings.Fields(s), &out, nil) }
	if invoke("reset") != nil || invoke("verify reset") == nil || strings.Contains(out.String(), "secret") {
		t.Fatal(out.String())
	}
	if err := invoke("reset --yes"); err != nil {
		t.Fatal(err)
	}
	for _, n := range names {
		b, e := os.ReadFile(filepath.Join(home, n))
		if e != nil || !bytes.Contains(b, []byte("9007199254740993")) || bytes.Contains(b, []byte("secret")) {
			t.Fatal(n)
		}
	}
	for _, n := range []string{"projects/p.jsonl", "history.jsonl", "skills/tool", "settings.json", "backups/other", ".credentials.json"} {
		b, e := os.ReadFile(filepath.Join(d, n))
		if e != nil || !bytes.Contains(b, []byte("keep")) {
			t.Fatal(n)
		}
	}
	if invoke("verify reset") != nil || invoke("reset --yes") != nil {
		t.Fatal(out.String())
	}
}
func TestAbortOnInvalidJSON(t *testing.T) {
	d := fixture(t)
	if run([]string{"reset", "--yes"}, io.Discard, nil) == nil {
		t.Fatal("invalid credentials accepted")
	}
	if _, err := os.Stat(filepath.Join(d, "cache", "keep")); err != nil {
		t.Fatal(err)
	}
}
func TestDesktop(t *testing.T) {
	d := t.TempDir()
	for _, key := range []string{"LOCALAPPDATA", "APPDATA", "ProgramData"} {
		t.Setenv(key, filepath.Join(d, key))
	}
	local := os.Getenv("LOCALAPPDATA")
	data := put(t, local, "Claude-Data/test", "data")
	cli := put(t, local, "claude-cli-nodejs/test", "keep")
	put(t, os.Getenv("ProgramData"), "Claude/Logs/cowork-service.log", "test")
	installed := true
	fail := true
	ps := func(script string) (string, error) {
		switch {
		case strings.Contains(script, "Remove-AppxPackage"):
			if fail {
				return "", errors.New("failed")
			}
			installed = false
		case strings.Contains(script, "Get-AppxPackage") && installed:
			return "installed", nil
		}
		return "", nil
	}
	scan := func(r *report) { windowsDesktop(r, true, ps) }
	if execute(io.Discard, false, false, scan) != nil || !installed {
		t.Fatal("preview")
	}
	if execute(io.Discard, true, false, scan) == nil {
		t.Fatal("expected uninstall failure")
	}
	if _, err := os.Stat(data); err != nil {
		t.Fatal(err)
	}
	fail = false
	if err := execute(io.Discard, true, false, scan); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(data); !os.IsNotExist(err) {
		t.Fatal("data remains")
	}
	if _, err := os.Stat(cli); err != nil {
		t.Fatal(err)
	}
}
func TestResetLink(t *testing.T) {
	d := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", d)
	put(t, d, ".claude.json", "{}")
	target := t.TempDir()
	file := put(t, target, "protected", "keep")
	if e := os.Symlink(target, filepath.Join(d, "cache")); e != nil {
		t.Skip(e)
	}
	if run([]string{"reset", "--yes"}, io.Discard, nil) == nil {
		t.Fatal("accepted link")
	}
	if _, e := os.Stat(file); e != nil {
		t.Fatal(e)
	}
}

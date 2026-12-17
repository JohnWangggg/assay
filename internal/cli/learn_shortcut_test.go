package cli

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestLearnShortcutReplayBytes(t *testing.T) {
	project := t.TempDir()
	data := []byte(almaInput(t, receiptFixture(), project))
	path := loopInput(t, "replaced after validation")
	g := learnGuideSession{out: io.Discard}
	o := observeOptions{source: "alma", episodes: true, project: project, thread: "private-X"}
	if !g.scanSource(path, o, data) || g.shortcut.Digest != methodHash(data) || g.observed.Alma == nil {
		t.Fatal("replay must consume the validated buffer without reopening the path")
	}
}

func TestLearnShortcutIsolation(t *testing.T) {
	home, project := t.TempDir(), t.TempDir()
	t.Setenv("ASSAY_HOME", home)
	path := loopInput(t, almaInput(t, receiptFixture(), project))
	runGuided(t, "h", "1", path, project, "private-X", "READ", "2", learnGuide, "l", "s", "alpha", "SAVE", "q")
	runGuided(t, "h", "1", path, project, "private-X", "READ", "l", "s", "beta", "SAVE", "q")
	out := runGuided(t, "h", "l", "1", "READ", "l", "2", "READ", "q")
	if strings.Count(out, "Guides 1") != 1 || !strings.Contains(out, "Selected thread only") {
		t.Fatal("switch reused the previous guide", out)
	}
	for _, entry := range [][]string{{"l", "1", ""}, {"l", ""}, {"1", path, project, "private-X", ""}, {"a", "2", "", "h"}, {"l", "f", "1", "SAVE"}} {
		lines := append([]string{"h", "l", "1", "READ"}, entry...)
		out := runGuided(t, append(lines, "e", "l", "s", "q")...)
		if !strings.Contains(out, "Guides 1") || !strings.Contains(out, "Choose a record") || !strings.Contains(out, "Read one Alma source first") {
			t.Errorf("retained materials after %v", entry)
		}
	}
}

func TestLearnShortcutAlmaConsent(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture")
	}
	home, bin, project := t.TempDir(), t.TempDir(), t.TempDir()
	t.Setenv("ASSAY_HOME", home)
	t.Setenv("PATH", bin)
	t.Setenv("PAGE", almaInput(t, receiptFixture(), project))
	calls := filepath.Join(bin, "calls")
	t.Setenv("CALLS", calls)
	if err := os.WriteFile(filepath.Join(bin, "alma"), []byte(`#!/bin/sh
printf x >> "$CALLS"
printf '%s' "$PAGE"
`), 0700); err != nil {
		t.Fatal(err)
	}
	guide := loopInput(t, string(readObservation(learnGuide, methodLimit)))
	out := runGuided(t, "h", "1", "@alma", project, "private-X", "READ", "2", guide, "l", "s", "alpha", "SAVE", "q")
	if !strings.Contains(out, "Shortcut saved") {
		t.Fatal(out)
	}
	for _, consent := range []string{"", "yes", "SAVE", "READ"} {
		out := runGuided(t, "h", "l", "1", consent, "q")
		if !strings.Contains(out, "Run local Alma") || strings.Contains(out, "Messages 2") != (consent == "READ") {
			t.Fatal(out)
		}
	}
	if err := os.WriteFile(guide, append(readObservation(guide, methodLimit), '\n'), 0600); err != nil {
		t.Fatal(err)
	}
	out = runGuided(t, "h", "d", "l", "1", "READ", "e", "q")
	if !strings.Contains(out, "changed") || !strings.Contains(out, "Choose a record") {
		t.Fatal(out)
	}
	if got, _ := os.ReadFile(calls); string(got) != "xx" {
		t.Fatal("unexpected Alma calls", string(got))
	}
}

func TestLearnShortcutStore(t *testing.T) {
	home := t.TempDir()
	s := learnShortcut{Name: "alpha", Source: "@alma", Project: t.TempDir(), Thread: "private-X"}
	items := []learnShortcut{s}
	if !writeShortcuts(home, "", items) {
		t.Fatal("initial save")
	}
	path := shortcutPath(home)
	info, err := os.Stat(path)
	if err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
		t.Fatal("permissions")
	}
	_, rev, ok := readShortcuts(home)
	if !ok || !writeShortcuts(home, rev, items) || writeShortcuts(home, rev, nil) {
		t.Fatal("revision check")
	}
	s.Workspace = t.TempDir()
	if s.valid() || validShortcuts(append(items, items...)) {
		t.Fatal("cross-scope or duplicate")
	}
	data := readObservation(path, shortcutLimit)
	for _, bad := range []string{strings.Replace(string(data), "private-X", "other", 1), strings.Repeat(" ", shortcutLimit+1), `{"Version":1,"Version":1}`} {
		if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if _, _, ok := readShortcuts(home); ok || writeShortcuts(home, "", items) {
			t.Fatal("unsafe config accepted")
		}
	}
	if runtime.GOOS == "windows" {
		return
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := readShortcuts(home); ok {
		t.Fatal("public config accepted")
	}
	if err := os.Chmod(path, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path, path+".orig"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(path+".orig", path); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := readShortcuts(home); ok || writeShortcuts(home, "", items) {
		t.Fatal("linked config accepted")
	}
}

func TestLearnShortcutRoundTrip(t *testing.T) {
	home := filepath.Join(t.TempDir(), "absent")
	t.Setenv("ASSAY_HOME", home)
	base := t.TempDir()
	path := loopInput(t, almaInput(t, receiptFixture(), filepath.Join(base, "repo")))
	save := func(name, consent string) string {
		return runGuided(t, "h", "1", path, base+" | repo", "private-X", "READ", "2", learnGuide, "l", "s", name, consent, "q")
	}
	save("alpha", "save")
	save("Alpha", "SAVE")
	runGuided(t, "h", "l", "", "q")
	if _, err := os.Stat(home); !os.IsNotExist(err) {
		t.Fatal("unconfirmed write")
	}
	if out := save("alpha", "SAVE"); !strings.Contains(out, "Shortcut saved") || !strings.Contains(out, "thread ID") {
		t.Fatal(out)
	}
	load := func(consent string) string { return runGuided(t, "h", "l", "1", consent, "q") }
	if out := load(""); strings.Contains(out, "Messages 2") || !strings.Contains(out, "Workspace") {
		t.Fatal(out)
	}
	if out := load("READ"); !strings.Contains(out, "Messages 2") || !strings.Contains(out, "Guides 1") {
		t.Fatal(out)
	}
	data, err := os.ReadFile(path)
	if err != nil || os.WriteFile(path, append(data, '\n'), 0600) != nil {
		t.Fatal("fixture")
	}
	if out := load("READ"); strings.Contains(out, "Messages 2") || !strings.Contains(out, "changed") {
		t.Fatal(out)
	}
	for _, consent := range []string{"", "SAVE"} {
		runGuided(t, "h", "l", "f", "1", consent, "q")
		if out := runGuided(t, "h", "l", "", "q"); strings.Contains(out, "alpha") != (consent == "") {
			t.Fatal(out)
		}
	}
}

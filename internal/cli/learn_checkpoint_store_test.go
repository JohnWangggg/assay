package cli

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/johnwangggg/assay/internal/paths"
)

func TestLearnCheckpointStoreRoundTrip(t *testing.T) {
	home, key := t.TempDir(), strings.Repeat("a", 64)
	if data, rev, ok := readCheckpoint(home, key); !ok || data != nil || rev != "" {
		t.Fatal("missing checkpoint should be readable and empty")
	}
	if entries, err := os.ReadDir(home); err != nil || len(entries) != 0 {
		t.Fatal("first read changed home", entries, err)
	}
	data := []byte(" \n{ \"z\": \"<>&\\u0041\", \"a\": 1e0 }\t")
	if writeCheckpoint(home, key, key, data) || !writeCheckpoint(home, key, "", data) {
		t.Fatal("creation must require an empty revision")
	}
	got, rev, ok := readCheckpoint(home, key)
	if !ok || !bytes.Equal(got, data) || !learnDigest.MatchString(rev) {
		t.Fatal("lost original bytes or revision")
	}
	path := filepath.Join(home, "state", "learn", key+".checkpoint.json")
	if info, err := os.Stat(path); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
		t.Fatal("expected private checkpoint", info, err)
	}
	if radar := readRadar(home, false); radar == nil || radar.Tracks != 0 || radar.Unavailable != 0 {
		t.Fatal("radar counted checkpoint", radar)
	}
	limit := []byte(`{"x":"` + strings.Repeat("a", (64<<10)-8) + `"}`)
	if writeCheckpoint(home, key, "", limit) || !writeCheckpoint(home, key, rev, limit) || writeCheckpoint(home, key, rev, data) {
		t.Fatal("expected exactly the current revision to update")
	}
	if got, next, ok := readCheckpoint(home, key); !ok || next == rev || !bytes.Equal(got, limit) {
		t.Fatal("64 KiB checkpoint lost after stale write")
	}
}

func TestLearnCheckpointStoreInvalid(t *testing.T) {
	home, key := t.TempDir(), strings.Repeat("b", 64)
	for _, bad := range []string{"", "../" + key, strings.ToUpper(key), key[:63]} {
		if _, _, ok := readCheckpoint(home, bad); ok || writeCheckpoint(home, bad, "", []byte(`{}`)) {
			t.Errorf("accepted key %q", bad)
		}
	}
	for _, bad := range []string{"", "null", "[]", "1", "{", "{}{}", "{}" + strings.Repeat(" ", (64<<10)-1)} {
		if writeCheckpoint(home, key, "", []byte(bad)) {
			t.Errorf("accepted invalid payload of length %d", len(bad))
		}
	}
	if entries, err := os.ReadDir(home); err != nil || len(entries) != 0 {
		t.Fatal("invalid input changed home", entries, err)
	}
}

func TestLearnCheckpointStoreCorrupt(t *testing.T) {
	home, key := t.TempDir(), strings.Repeat("c", 64)
	dir := filepath.Join(home, "state", "learn")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, key+".checkpoint.json")
	wrap := func(data string) string {
		return fmt.Sprintf(`{"version":1,"key":%q,"checksum":%q,"payload":%q}`, key, methodHash([]byte(data)), base64.StdEncoding.EncodeToString([]byte(data)))
	}
	valid := wrap("{}")
	if err := os.WriteFile(path, []byte(valid), 0600); err != nil {
		t.Fatal(err)
	}
	if got, _, ok := readCheckpoint(home, key); !ok || string(got) != "{}" {
		t.Fatal("invalid baseline fixture")
	}
	for name, raw := range map[string]string{
		"truncated":     valid[:len(valid)-1],
		"trailing":      valid + "{}",
		"version":       strings.Replace(valid, ":1", ":2", 1),
		"key":           strings.Replace(valid, key, strings.Repeat("d", 64), 1),
		"checksum":      strings.Replace(valid, "e30=", "eyB9", 1),
		"duplicate":     `{"version":1,` + valid[1:],
		"extra":         `{"x":1,` + valid[1:],
		"array":         wrap("[]"),
		"oversize":      wrap("{}" + strings.Repeat(" ", (64<<10)-1)),
		"oversize file": valid + strings.Repeat(" ", 128<<10),
	} {
		t.Run(name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
				t.Fatal(err)
			}
			if _, _, ok := readCheckpoint(home, key); ok || writeCheckpoint(home, key, "", []byte(`{}`)) {
				t.Fatal("accepted or replaced corrupt checkpoint")
			}
			if got, err := os.ReadFile(path); err != nil || string(got) != raw {
				t.Fatal("corrupt file changed", err)
			}
		})
	}
}

func TestLearnCheckpointStoreSymlink(t *testing.T) {
	key := strings.Repeat("e", 64)
	for _, part := range []string{"state", "state/learn", "state/learn/" + key + ".checkpoint.json"} {
		home, target := t.TempDir(), t.TempDir()
		link := filepath.Join(home, part)
		if err := os.MkdirAll(filepath.Dir(link), 0700); err != nil {
			t.Fatal(err)
		}
		if strings.HasSuffix(part, ".json") {
			if !writeCheckpoint(target, key, "", []byte(`{}`)) {
				t.Fatal("failed to seed symlink target")
			}
			target = filepath.Join(target, part)
		}
		if err := os.Symlink(target, link); err != nil {
			t.Skip(err)
		}
		if _, _, ok := readCheckpoint(home, key); ok || writeCheckpoint(home, key, "", []byte(`{}`)) {
			t.Fatalf("accepted symlink at %s", part)
		}
		if dest, err := os.Readlink(link); err != nil || dest != target {
			t.Fatal("replaced symlink", err)
		}
		if strings.HasSuffix(part, ".json") {
			continue
		}
		if entries, err := os.ReadDir(target); err != nil || len(entries) != 0 {
			t.Fatal("wrote through link", entries, err)
		}
	}
}

func TestLearnCheckpointStoreConcurrent(t *testing.T) {
	home, key := t.TempDir(), strings.Repeat("f", 64)
	lock, err := paths.Acquire(home, 0)
	if err != nil {
		t.Fatal(err)
	}
	if writeCheckpoint(home, key, "", []byte(`{}`)) {
		t.Fatal("ignored shared lock")
	}
	if err := lock.Release(); err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	results := make(chan string, 12)
	for i := range cap(results) {
		go func() {
			data := fmt.Sprintf(`{"writer":%d}`, i)
			<-start
			if !writeCheckpoint(home, key, "", []byte(data)) {
				data = ""
			}
			results <- data
		}()
	}
	close(start)
	var winners []string
	for range cap(results) {
		if data := <-results; data != "" {
			winners = append(winners, data)
		}
	}
	if got, _, ok := readCheckpoint(home, key); !ok || len(winners) != 1 || string(got) != winners[0] {
		t.Fatal("expected one durable winner", winners, string(got))
	}
}

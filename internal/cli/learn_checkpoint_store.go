package cli

import (
	"encoding/json/jsontext"
	strict "encoding/json/v2"
	"os"
	"path/filepath"

	"github.com/johnwangggg/assay/internal/paths"
)

const checkpointPayloadLimit = 64 << 10

// A byte slice uses base64 so even whitespace and escape spelling survive.
type checkpointEnvelope struct {
	Version  int    `json:"version"`
	Key      string `json:"key"`
	Checksum string `json:"checksum"`
	Payload  []byte `json:"payload"`
}

func checkpointPath(home, key string) string {
	return filepath.Join(home, "state", "learn", key+".checkpoint.json")
}

func validCheckpointPayload(data []byte) bool {
	v := jsontext.Value(data)
	return len(v) > 0 && len(v) <= checkpointPayloadLimit && v.Kind() == '{' && v.IsValid()
}

func readCheckpoint(home, key string) (data []byte, rev string, ok bool) {
	if !learnDigest.MatchString(key) || !learnStateSafe(home) {
		return nil, "", false
	}
	path := checkpointPath(home, key)
	if _, err := os.Lstat(path); err != nil {
		return nil, "", os.IsNotExist(err)
	}
	// Bound the encoded file separately from the decoded report.
	const fileLimit = (checkpointPayloadLimit+2)/3*4 + 1024
	var e checkpointEnvelope
	if strict.Unmarshal(readObservation(path, fileLimit), &e, strict.RejectUnknownMembers(true)) != nil ||
		e.Version != 1 || e.Key != key || !validCheckpointPayload(e.Payload) || e.Checksum != methodHash(e.Payload) {
		return nil, "", false
	}
	return e.Payload, e.Checksum, true
}

// Only a previously displayed, unchanged checkpoint may be reset.
func resetCheckpoint(home, key, expected string) bool {
	if !learnStateSafe(home) || !learnDigest.MatchString(key) || !learnDigest.MatchString(expected) {
		return false
	}
	lock, err := paths.Acquire(home, 0)
	if err != nil {
		return false
	}
	defer lock.Release()
	_, rev, ok := readCheckpoint(home, key)
	return ok && rev == expected && os.Remove(checkpointPath(home, key)) == nil
}

func writeCheckpoint(home, key, expected string, data []byte) bool {
	if !learnDigest.MatchString(key) || (expected != "" && !learnDigest.MatchString(expected)) ||
		!validCheckpointPayload(data) || !learnStateSafe(home) {
		return false
	}
	lock, err := paths.Acquire(home, 0)
	if err != nil {
		return false
	}
	defer lock.Release()
	if _, rev, ok := readCheckpoint(home, key); !ok || rev != expected {
		return false
	}
	raw, err := strict.Marshal(checkpointEnvelope{Version: 1, Key: key, Checksum: methodHash(data), Payload: data})
	return err == nil && paths.WriteSecretFile(checkpointPath(home, key), raw) == nil
}

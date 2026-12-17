package cli

import (
	"encoding/json"
	strict "encoding/json/v2"
	"os"
	"path/filepath"
	"slices"

	"github.com/johnwangggg/assay/internal/paths"
)

// Kept separate from the append-only decision history. The checkpoint is
// updated only on an explicit user action against the displayed journal head.
type radarMeta struct {
	ID      string        `json:"id"`
	Seen    string        `json:"seen,omitempty"`
	Book    *radarBook    `json:"bookmark,omitempty"`
	Summary *radarSummary `json:"summary,omitempty"`
	Review  string        `json:"review,omitempty"`
	Changed string        `json:"changed_source,omitempty"`
}

type radarBook struct {
	Version  string `json:"version"`
	Source   string `json:"source"`
	Revision string `json:"revision"`
	Line     int    `json:"line"`
	Profile  string `json:"profile,omitempty"`
	Evidence string `json:"evidence,omitempty"`
	Inputs   string `json:"inputs,omitempty"`
}

type radarSummary struct {
	Event    int    `json:"event"`
	Eligible int    `json:"eligible"`
	Matched  int    `json:"matched"`
	Unknown  int    `json:"unknown"`
	Behavior string `json:"behavior"`
	Benefit  string `json:"benefit"`
	Result   string `json:"next"`
}

func radarMetaPath(home, id string) string {
	return filepath.Join(home, "state", "learn", id+".radar.json")
}

func saveRadarMeta(home string, x radarItem, change func(*radarMeta)) bool {
	if !learnDigest.MatchString(x.id) || !learnStateSafe(home) {
		return false
	}
	lock, err := paths.Acquire(home, 0)
	if err != nil {
		return false
	}
	defer lock.Release()
	m := loadRadarMeta(home, x.id)
	if m == nil || learnHash(m) != x.meta {
		return false
	}
	j := loadLearnJournal(filepath.Join(home, "state", "learn", x.id+".json"), x.id)
	if j == nil || j.Head != x.head || len(j.Events) == 0 {
		return false
	}
	change(m)
	data, err := json.Marshal(m)
	return err == nil && m.valid() && len(data) <= 64<<10 && paths.WriteSecretFile(radarMetaPath(home, x.id), data) == nil
}

func loadRadarMeta(home, id string) *radarMeta {
	if !learnDigest.MatchString(id) || !learnStateSafe(home) {
		return nil
	}
	path := radarMetaPath(home, id)
	if _, err := os.Lstat(path); os.IsNotExist(err) {
		return &radarMeta{ID: id}
	}
	var m radarMeta
	if strict.Unmarshal(readObservation(path, 64<<10), &m, strict.RejectUnknownMembers(true)) != nil || m.ID != id || !m.valid() {
		return nil
	}
	return &m
}

func (m radarMeta) valid() bool {
	if m.Changed != "" && (m.Book == nil || !learnDigest.MatchString(m.Changed)) {
		return false
	}
	if m.Seen != "" && !learnDigest.MatchString(m.Seen) || m.Summary != nil && (!m.Summary.valid() || !learnDigest.MatchString(m.Review)) {
		return false
	}
	if b := m.Book; b != nil {
		if !learnDigest.MatchString(b.Version) || !methodRevision.MatchString(b.Revision) || !methodText(b.Revision, false) || b.Line < 1 || !filepath.IsAbs(b.Source) || !sourceID(b.Source) {
			return false
		}
		if b.Inputs != "" {
			return learnDigest.MatchString(b.Inputs) && b.Profile == "" && b.Evidence == ""
		}
		return filepath.IsAbs(b.Profile) && filepath.IsAbs(b.Evidence) && sourceID(b.Profile) && sourceID(b.Evidence)
	}
	return true
}

func (s radarSummary) valid() bool {
	return s.Event > 0 && s.Event <= 1024 && s.Eligible >= 0 && s.Eligible <= 1024 && s.Unknown >= 0 && s.Matched >= 0 && s.Matched <= s.Eligible && s.Unknown <= s.Eligible-s.Matched && slices.Contains([]string{"insufficient_evidence", "more_matches", "fewer_matches", "same_rate"}, s.Behavior) && slices.Contains([]string{"insufficient_evidence", "observed_threshold", "criteria_not_met"}, s.Benefit) && slices.Contains([]string{"observe_more", "review_counterexamples", "review_stopped", "human_decision"}, s.Result)
}

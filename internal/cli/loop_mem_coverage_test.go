package cli

import (
	"encoding/json"
	"fmt"
	"maps"
	"strings"
	"testing"
)

func TestLoopMemCoverage(t *testing.T) {
	missing := strings.Replace(memExport, `,"timestamp":"2026-01-02T00:00:00Z"`, "", 1)
	plain := strings.Replace(missing, "Fix the private parser bug", "continue", 1)
	plain = strings.Replace(plain, `,"timestamp":"2026-01-03T00:00:00Z"`, "", 1)
	for _, tc := range []struct {
		name, body                        string
		stamped, invalid, spaceOnly, none int
		duplicate                         bool
	}{
		{"missing", missing, 1, 0, 1, 0, false},
		{"duplicate", memExport, 2, 0, 0, 0, true},
		{"zero episodes", plain, 0, 0, 1, 1, false},
		{"invalid chronology", strings.Replace(memExport, "2026-01-03", "2026-01-01", 1), 0, 1, 1, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := []string{"--episodes", "--source", "mem", "--space", "private-space"}
			if tc.spaceOnly == 0 {
				args = append(args, "--project", "/demo")
			}
			args = append(args, loopInput(t, tc.body))
			if tc.duplicate {
				args = append(args, loopInput(t, tc.body))
			}
			out, code, _ := memCommand(t, "", append(args, "--json")...)
			var r struct {
				Coverage map[string]int `json:"mem_coverage"`
				Cases    []json.RawMessage
				Sessions int
			}
			want := map[string]int{"messages": 2, "timestamped_messages": tc.stamped, "invalid_time_sessions": tc.invalid, "space_only_sessions": tc.spaceOnly, "no_episode_sessions": tc.none}
			if code != 0 || json.Unmarshal([]byte(out), &r) != nil || r.Sessions != 1 || r.Cases == nil || len(r.Cases) != 1-tc.none || !maps.Equal(r.Coverage, want) {
				t.Error(code, out)
			}
			text, code, _ := memCommand(t, "", args...)
			line := fmt.Sprintf("mem_coverage messages 2 timestamped_messages %d invalid_time_sessions %d space_only_sessions %d no_episode_sessions %d\n", tc.stamped, tc.invalid, tc.spaceOnly, tc.none)
			if code != 0 || !strings.Contains(text, line) {
				t.Error(code, text)
			}
		})
	}
}

func TestLoopMemCoverageOmitted(t *testing.T) {
	project := t.TempDir()
	for _, args := range [][]string{
		{"--episodes", "--source", "claude-code", "--project", project, loopInput(t, observationForProject(t, observeDemo, project))},
		{"--source", "mem", "--space", "private-space", loopInput(t, memExport)},
	} {
		for _, jsonMode := range []bool{false, true} {
			if jsonMode {
				args = append(args, "--json")
			}
			out, _, err := run(t, append([]string{"loop", "observe"}, args...)...)
			if err != nil || !strings.Contains(out, "candidates") || strings.Contains(out, "mem_coverage") {
				t.Fatal(err, out)
			}
		}
	}
}

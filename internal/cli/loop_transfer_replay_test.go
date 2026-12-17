package cli

import (
	strict "encoding/json/v2"
	"sort"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTransferHoldoutLocal(t *testing.T) { runTransferLocal(t, transferHoldout) }
func TestTransferHoldoutDesign(t *testing.T) {
	if len(transferHoldout) != 24 {
		t.Fatal("expected 24")
	}
	seen := map[string]bool{}
	chinese := map[string]int{}
	long, short := 0, 0
	for i, c := range transferHoldout {
		if seen[c.id] || c.id == "" || c.task == "" || c.family != []string{"test", "verify"}[i/12] || c.stratum != []string{"ordinary", "exception", "transfer"}[(i%12)/4] {
			t.Fatal("invalid case", i)
		}
		seen[c.id] = true
		if strings.ContainsFunc(c.task, func(r rune) bool { return r >= 0x4e00 && r <= 0x9fff }) {
			chinese[c.family+c.stratum]++
		}
		smallest, largest := true, true
		for _, d := range c.choices[1:] {
			if utf8.RuneCountInString(d) > utf8.RuneCountInString(c.choices[0]) {
				largest = false
			}
			if utf8.RuneCountInString(d) < utf8.RuneCountInString(c.choices[0]) {
				smallest = false
			}
		}
		if largest {
			long++
		}
		if smallest {
			short++
		}
		for turn := 0; turn < 2; turn++ {
			q, key := transferQuestion(c, i, turn)
			if !strings.Contains(q, string(rune('A'+key))+". "+c.choices[0]) {
				t.Fatal("bad key")
			}
			for _, choice := range c.choices {
				if choice == "" || strings.Count(q, choice) != 1 {
					t.Fatal("invalid choice", i)
				}
			}
		}
	}
	t.Logf("longest=%d shortest=%d Chinese strata=%d", long, short, len(chinese))
	if len(chinese) != 6 || long > 9 || short > 9 {
		t.Fatal("unbalanced controls")
	}
}

// Pin both the historical measurements and the human-readable inputs. A new
// experiment needs its own snapshot, including when only a distractor changes.
func TestTransferSnapshot(t *testing.T) {
	for _, s := range []struct {
		file               string
		cases              []transferCase
		questions, records string
	}{
		{"results", transferCases, "ea7216b71ac087f57d53369941f990c6d0e4c2e10d6a43789034648ccb834eb2", "3301d17a39f756eecc876d98faf3ea0b40f80b514de3b5cca5219e014c3a4350"},
		{"holdout", transferHoldout, "fb5fe2679ff7b3dbc385ca4819af7176c70fc0390c6b111dbe5cedc6f669461e", "15f60fce340f2a116bbaf04f147f30d1a14c25d43eaa9e39dccc0c4968688e90"},
	} {
		fields := []string{transferInstruction}
		for _, c := range s.cases {
			src := transferSources[c.family]
			fields = append(fields, c.id, c.family, c.stratum, c.task)
			fields = append(fields, c.choices[:]...)
			fields = append(fields, src.folder, src.hash, src.rule, src.history)
		}
		if methodHash([]byte(strings.Join(fields, "\x00"))) != s.questions || methodHash(readObservation("../../docs/experiments/2026-12-16-transfer-"+s.file+".json", 128<<10)) != s.records {
			t.Fatal("historical transfer snapshot drift", s.file)
		}
	}
}

func TestTransferReplay(t *testing.T) {
	for _, set := range []struct {
		name  string
		cases []transferCase
	}{{"results", transferCases}, {"holdout", transferHoldout}} {
		data := readObservation("../../docs/experiments/2026-12-16-transfer-"+set.name+".json", 128<<10)
		var rows []transferRecord
		if strict.Unmarshal(data, &rows, strict.RejectUnknownMembers(true)) != nil || len(rows) != 240 {
			t.Fatal("missing or malformed record", set.name)
		}
		type pair [2]transferRecord
		by := map[string]map[string]pair{}
		for k, r := range rows {
			turn, n := k/120, k%120/5
			i := (n*7 + turn*13) % 24
			c := set.cases[i]
			_, key := transferQuestion(c, i, turn)
			if r.Case != c.id || r.Turn != turn+1 || r.Key != key || r.Arm != string(transferOrder(n + turn)[k%5]) || r.Choice < -1 || r.Choice > 3 || r.Input <= 0 || r.Input >= 16376 || r.Output < 1 || r.Output > 8 || r.Millis <= 0 {
				t.Fatalf("invalid row %d", k)
			}
			if by[r.Arm] == nil {
				by[r.Arm] = map[string]pair{}
			}
			p := by[r.Arm][r.Case]
			p[turn] = r
			by[r.Arm][r.Case] = p
		}
		correct := func(p pair) bool { return p[0].Choice == p[0].Key && p[1].Choice == p[1].Key }
		for _, arm := range []string{"A", "B", "C", "D", "E"} {
			both, raw, input, output, invalid, drift := 0, 0, 0, 0, 0, 0
			strata := map[string]int{}
			families := map[string]int{}
			var times []int64
			var gains, losses [2][]string
			for _, c := range set.cases {
				p := by[arm][c.id]
				win := correct(p)
				if win {
					both++
					strata[c.stratum]++
					families[c.family]++
				}
				for j, b := range []string{"A", "B"} {
					base := correct(by[b][c.id])
					if win && !base {
						gains[j] = append(gains[j], c.id)
					}
					if !win && base {
						losses[j] = append(losses[j], c.id)
					}
				}
				for j, x := range p {
					if x.Choice == x.Key {
						raw++
					}
					if x.Choice < 0 {
						invalid++
					}
					input += x.Input
					output += x.Output
					times = append(times, x.Millis)
					if arm == "D" {
						a := by["A"][c.id][j]
						if x.Input != a.Input {
							t.Fatal("A/D token mismatch")
						}
						if x.Choice != a.Choice {
							drift++
						}
					}
				}
			}
			sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
			t.Logf("%s %s both=%d raw=%d invalid=%d strata=%v family=%v input=%d output=%d median=%.1f p95=%d resetDiff=%d gains(A,B)=%v losses(A,B)=%v", set.name, arm, both, raw, invalid, strata, families, input, output, float64(times[23]+times[24])/2, times[45], drift, gains, losses)
		}
	}
}

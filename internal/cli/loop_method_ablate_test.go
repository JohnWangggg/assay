package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func ablationFixture() ablationCase {
	anchor := "Tests pass before you report completion."
	return ablationCase{ID: "hidden-id", Kind: "reference", Source: "## Build\n" + anchor + "\n## Notes\nException to Build: previews.", Anchor: anchor, Before: "check_passed", After: "completion", Scope: "any_task", QualifierLine: 4, Relation: "applies"}
}

func ablationJSON(rows ...ablationCase) []byte {
	data, _ := json.Marshal(map[string]any{"version": "v1", "cases": rows})
	return data
}

func TestAblateCompatibility(t *testing.T) {
	for _, name := range []string{"check", "holdout", "transfer", "ablation"} {
		rows, ok := readAblationSuite(filepath.Join("..", "..", "docs", "examples", "method-scope-"+name+".json"))
		if !ok {
			t.Fatalf("rejected %s", name)
		}
		labels := loadScopeSuite(t, name)
		var correct, unmapped int
		for i, c := range labels {
			r, units, id, q := scopeInputs(c)
			if !validNumberedInput(r, []byte(c.Source), id, units) || q == 0 {
				unmapped++
				continue
			}
			cs := []passageCandidate{{passageOrder: passageOrder{id, r.Scope, r.Before, r.After}}}
			g := buildScopeGraph(units, cs)
			if !reflect.DeepEqual(g, ablatedScopeGraph(units, cs, "")) {
				t.Fatalf("full graph drift at %d", i+1)
			}
			for _, edge := range g.Edges {
				if edge.UnitID == q && edge.Status == scopeTarget(c.Relation) {
					correct++
				}
			}
		}
		got := scoreAblations(rows)
		if got.Rows != len(labels) || got.FullCorrect != correct || got.Unmapped != unmapped {
			t.Fatalf("full counts drifted for %s", name)
		}
	}
}

func TestAblateAttribution(t *testing.T) {
	c := ablationFixture()
	a := c.Anchor
	var rows []ablationCase
	for i, tc := range []struct {
		kind, source, label string
		line                int
	}{
		{"reference", c.Source, "applies", 4},
		{"parent", "# Work\nOnly on Fridays.\n## Build\n" + a, "applies", 2},
		{"ambiguous", "# Work\n" + a + "\nOnly one of these steps.", "unknown", 3},
		{"child", "# Work\n" + a + "\n## Style\nOnly for previews.", "separate", 4},
		{"sibling", "# Work\n" + a + "\n# Notes\nOnly for previews.", "applies", 4},
		{"same", "# Work\n" + a + "\n> Only for drafts.", "unknown", 3},
		{"ambiguous", "# Work\n" + a + "\nOnly one of those tasks.", "separate", 3},
	} {
		row := c
		row.ID = string(rune('a' + i))
		row.Kind, row.Source, row.Relation, row.QualifierLine = tc.kind, tc.source, tc.label, tc.line
		rows = append(rows, row)
	}
	rows, ok := parseAblationSuite(ablationJSON(rows...))
	if !ok {
		t.Fatal("fixture refused")
	}
	out := scoreAblations(rows)
	if out.Rows != 7 || out.Unmapped != 1 || out.FullCorrect != 4 || len(out.Ablations) != 4 {
		t.Fatalf("unexpected totals %+v", out)
	}
	changes := map[string][]int{"reference": {1}, "inheritance": {2}, "ambiguity": {3, 7}, "isolation": {4, 5}}
	for j, arm := range out.Ablations {
		if !slices.Equal(arm.ChangedRows, changes[arm.Omit]) || arm.FullGains != 1 || arm.FullLosses != 0 && arm.Omit != "isolation" || arm.Omit == "isolation" && arm.FullLosses != 1 {
			t.Fatalf("attribution %+v", arm)
		}
		var n, missing, full, correct, gains, losses int
		for _, g := range out.Groups {
			a := g.Ablations[j]
			n += g.Rows
			missing += g.Unmapped
			full += g.FullCorrect
			correct += a.Correct
			gains += a.FullGains
			losses += a.FullLosses
			if g.FullCorrect-a.Correct != a.FullGains-a.FullLosses || a.Correct > g.Rows-g.Unmapped {
				t.Fatalf("group totals %+v", g)
			}
		}
		if n != out.Rows || missing != out.Unmapped || full != out.FullCorrect || correct != arm.Correct || gains != arm.FullGains || losses != arm.FullLosses {
			t.Fatal("groups do not sum to totals")
		}
	}
}

func TestAblateReject(t *testing.T) {
	c := ablationFixture()
	data := string(ablationJSON(c))
	dup := c
	dup.ID, dup.Relation = "other", "unknown"
	rows := make([]ablationCase, 129)
	for i := range rows {
		rows[i] = c
		rows[i].ID = "row-" + strconv.Itoa(i)
		rows[i].Source += "\n" + rows[i].ID
	}
	if _, ok := parseAblationSuite(ablationJSON(rows[:128]...)); !ok {
		t.Fatal("valid suite at row limit refused")
	}
	duplicateID := rows[0]
	duplicateID.ID = c.ID
	bad := []string{"", `{}`, data + `{}`, strings.Repeat(" ", ablationLimit) + data, string(ablationJSON(c, duplicateID)), string(ablationJSON(c, dup)), string(ablationJSON(rows...))}
	for _, pair := range [][2]string{
		{`"v1"`, `"v2"`}, {`"id":`, `"id":"shadow","id":`}, {`"id":`, `"extra":1,"id":`}, {c.ID, "bad id"}, {c.Kind, "other"}, {c.Scope, "other"}, {c.After, c.Before}, {c.Relation, "local"},
		{`:4`, `:2`}, {`:4`, `:0`}, {`:4`, `:5`}, {`:4`, `:4.0`}, {`previews.`, `previews.\nException to Build: previews.`}, {`## Build`, `disable-model-invocation: true`}, {c.Anchor, "prefix " + c.Anchor}, {`## Build`, c.Anchor}, {`Exception to Build: previews.`, ` `},
	} {
		bad = append(bad, strings.Replace(data, pair[0], pair[1], 1))
	}
	for i, input := range bad {
		if rows, ok := parseAblationSuite([]byte(input)); ok || rows != nil {
			t.Errorf("accepted invalid input %d", i)
		}
	}
}

func TestAblateCommand(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hidden-file")
	if err := os.WriteFile(path, ablationJSON(ablationFixture()), 0600); err != nil {
		t.Fatal(err)
	}
	for i, args := range [][]string{{path}, {}, {path, path}, {path + "-missing"}, {"--hidden-flag"}, {"-"}} {
		cmd := newMethodCmd()
		var buf bytes.Buffer
		cmd.SetOut(&buf)
		cmd.SetErr(&buf)
		cmd.SilenceUsage, cmd.SilenceErrors = true, true
		cmd.SetArgs(append([]string{"ablate"}, args...))
		err := cmd.Execute()
		if i == 0 {
			var got ablationReport
			if err != nil || json.Unmarshal(buf.Bytes(), &got) != nil || got.FullCorrect != 1 || got.Rows != 1 || strings.Contains(buf.String(), "hidden") || strings.Contains(buf.String(), "Build") {
				t.Fatal("invalid or unsafe success output")
			}
		} else if err == nil || strings.Contains(err.Error(), "hidden") || strings.TrimSpace(buf.String()) != `{"status":"invalid"}` {
			t.Errorf("unsafe failure %d", i)
		}
	}
}

func TestAblateFollow(t *testing.T) {
	c := ablationFixture()
	ctx := constrainedPassageContext(t.Context())
	first := criticResult{Status: "supported", Reason: "explicit_order", Joint: "uncertain", EvidenceLine: 2}
	for _, tail := range []string{"", "\n> Unless offline."} {
		c.Source += tail
		r, units, id, _ := c.inputs()
		src := []byte(c.Source)
		stub := &adaptiveStub{reply: `{"answer":"present","evidence_id":4}`}
		full := followAdaptive(scopedPassageContext(ctx), r, src, id, units, first, stub)
		for _, omit := range []string{"", "reference", "inheritance", "ambiguity", "isolation", "invalid"} {
			s := &adaptiveStub{reply: stub.reply}
			got := followWithAblation(ctx, r, src, id, units, first, s, omit)
			if got.First != first || s.calls > 1 {
				t.Fatal("first opinion or budget changed")
			}
			switch {
			case omit == "invalid":
				if got.Status != "invalid" || s.calls != 0 {
					t.Fatal("invalid omission accepted")
				}
			case tail != "":
				if got.Reason != "context_gap" || s.calls != 0 {
					t.Fatal("gap lost")
				}
			case omit == "reference":
				if s.calls != 0 || got.FocusID != 0 {
					t.Fatal("named reference still selected")
				}
			default:
				if got != full || s.calls != 1 || got.EvidenceID != 4 {
					t.Fatal("unexpected change to reference")
				}
			}
		}
	}
}

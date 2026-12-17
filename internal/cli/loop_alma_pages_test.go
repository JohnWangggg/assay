package cli

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAlmaDenseChain(t *testing.T) {
	for _, count := range []int{8192, 8193, 8199, 65536, 65537} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			pages := fictionalAlmaPages(t)
			rows := pages[0]["messages"].([]any)
			left := count
			for _, page := range pages {
				for _, row := range page["messages"].([]any) {
					left -= len(row.(map[string]any)["message"].(map[string]any)["parts"].([]any))
				}
			}
			for _, row := range rows[:99] {
				msg := row.(map[string]any)["message"].(map[string]any)
				parts := msg["parts"].([]any)
				for left > 0 && len(parts) < 1024 {
					parts = append(parts, map[string]any{"type": "step-start"})
					left--
				}
				msg["parts"] = parts
			}
			if left != 0 {
				t.Fatal("incomplete fixture")
			}
			raw, err := json.Marshal(pages)
			if err != nil {
				t.Fatal(err)
			}
			out, c, _ := almaCommand(t, string(raw), almaArgs()...)
			if count > 65536 {
				if c != 2 {
					t.Fatal("chain over hard limit accepted")
				}
				return
			}
			if c != 0 || !strings.Contains(out, fmt.Sprintf(`"parts":%d`, count)) || !strings.Contains(out, `"verified":1`) {
				t.Errorf("dense complete chain failed: parts=%d exit=%d", count, c)
			}
		})
	}
}

// The request is the final message on page one. Its check and claim are
// on page two. Only a validated contiguous chain may join those events.
func fictionalAlmaPages(t *testing.T) []map[string]any {
	t.Helper()
	var fixture map[string]any
	if err := json.Unmarshal([]byte(strings.Replace(almaPage, "TOOLS", almaCheck, 1)), &fixture); err != nil {
		t.Fatal(err)
	}
	rows := fixture["messages"].([]any)
	first := rows[0].(map[string]any)
	last := rows[1].(map[string]any)
	start := sourceTime(first["timestamp"].(string))
	var prev any
	var prefix []any
	for i := 0; i < 99; i++ {
		id := fmt.Sprintf("outer-%d", i)
		prefix = append(prefix, map[string]any{"id": id, "threadId": "private-X", "parentId": prev, "parentToolCallId": nil, "depth": i, "timestamp": start.Add(time.Duration(i-99) * time.Second), "message": map[string]any{"id": fmt.Sprintf("inner-%d", i), "role": "assistant", "parts": []any{map[string]any{"type": "text", "text": "Note."}}}})
		prev = id
	}
	first["depth"], first["parentId"], last["depth"] = 99, prev, 100
	fixture["total"], fixture["messages"], fixture["hasMore"], fixture["nextOffset"] = 101, append(prefix, first), true, 100
	tail := map[string]any{}
	for k, v := range fixture {
		tail[k] = v
	}
	tail["offset"], tail["messages"], tail["hasMore"], tail["nextOffset"] = 100, []any{last}, false, nil
	return []map[string]any{fixture, tail}
}

func TestAlmaPageChainRefuse(t *testing.T) {
	for _, kind := range []string{"empty", "missing", "reordered", "duplicate", "wrong-offset", "gap", "bad-next", "total-drift", "short", "extra", "bad-limit", "missing-id", "preview", "wrong-scope", "truncated", "terminal", "thread", "parent", "depth", "timestamp", "outer-id", "inner-id", "call-id", "hidden-call-id", "trailing"} {
		t.Run(kind, func(t *testing.T) {
			pages := fictionalAlmaPages(t)
			first, last := pages[0], pages[1]
			rows := first["messages"].([]any)
			tail := last["messages"].([]any)[0].(map[string]any)
			switch kind {
			case "empty":
				pages = pages[:0]
			case "missing":
				pages = pages[:1]
			case "reordered":
				pages[0], pages[1] = last, first
			case "duplicate":
				pages = append(pages, last)
			case "wrong-offset":
				last["offset"] = 99
			case "gap":
				last["offset"] = 101
			case "bad-next":
				first["nextOffset"] = 99
			case "total-drift":
				last["total"] = 102
			case "short":
				first["messages"] = rows[:99]
			case "extra":
				last["messages"] = append(last["messages"].([]any), tail)
			case "bad-limit":
				last["limit"] = 10
			case "missing-id":
				last["missingMessageIds"] = []string{"lost"}
			case "preview":
				last["contentMode"] = "preview"
			case "wrong-scope":
				last["scope"] = "all"
			case "truncated":
				last["sourceTextTruncated"] = true
			case "terminal":
				delete(last, "nextOffset")
			case "thread":
				tail["threadId"] = "other"
			case "parent":
				tail["parentId"] = "outer-98"
			case "depth":
				tail["depth"] = 99
			case "timestamp":
				tail["timestamp"] = rows[99].(map[string]any)["timestamp"]
			case "outer-id":
				tail["id"] = "outer-1"
			case "inner-id":
				tail["message"].(map[string]any)["id"] = "inner-1"
			case "call-id", "hidden-call-id":
				rows[98].(map[string]any)["message"].(map[string]any)["parts"] = []any{map[string]any{"type": "tool-Bash", "toolCallId": "private-check", "hidden": kind == "hidden-call-id"}}
			}
			data, _ := json.Marshal(pages)
			if kind == "trailing" {
				data = append(data, []byte(`{}`)...)
			}
			out, code, _ := almaCommand(t, string(data), almaArgs()...)
			if code != 2 || strings.TrimSpace(out) != `{"error":"invalid_input"}` {
				t.Fatal("invalid chain exposed a partial report")
			}
		})
	}
}

func TestAlmaPagedCompactions(t *testing.T) {
	pages := fictionalAlmaPages(t)
	rows := pages[0]["messages"].([]any)
	for i := 0; i < 70; i++ {
		rows[i].(map[string]any)["metadata"] = map[string]any{"isCompacted": true}
	}
	for _, seg := range [][3]int{{30, 0, 20}, {80, 20, 70}} {
		row := rows[seg[0]].(map[string]any)
		row["depth"], row["parentId"] = 0, nil
		var ids []string
		for _, m := range rows[seg[1]:seg[2]] {
			ids = append(ids, m.(map[string]any)["id"].(string))
		}
		row["metadata"] = map[string]any{"isCompacted": seg[0] < 70, "isCompactionIndicator": true, "compactedMessageCount": len(ids), "compactedMessageIds": ids}
	}
	body, _ := json.Marshal(pages)
	out, code, _ := almaCommand(t, string(body), almaArgs()...)
	if code != 0 || !strings.Contains(out, `"skipped_compacted_messages":70`) || !strings.Contains(out, `"compaction_boundaries":2`) || !strings.Contains(out, `"verified":1`) {
		t.Fatal("compacted prefix replay failed")
	}
	for _, bad := range []string{strings.Replace(string(body), `["outer-20"`, `["outer-19"`, 1), strings.Replace(string(body), `"compactedMessageCount":50`, `"compactedMessageCount":49`, 1), strings.Replace(string(body), `"isCompacted":true`, `"isCompacted":false`, 1)} {
		if _, code, _ := almaCommand(t, bad, almaArgs()...); code != 2 {
			t.Fatal("invalid compacted segment")
		}
	}
}

func TestAlmaArchivedSteering(t *testing.T) {
	pages := fictionalAlmaPages(t)
	rows := pages[0]["messages"].([]any)
	for i := 0; i < 5; i++ {
		rows[i].(map[string]any)["metadata"] = map[string]any{"isCompacted": true}
	}
	steer := rows[2].(map[string]any)
	steer["metadata"].(map[string]any)["steering"] = true
	steer["message"].(map[string]any)["role"] = "user"
	sibling := rows[3].(map[string]any)
	sibling["depth"], sibling["parentId"] = 2, "outer-1"
	sibling["message"].(map[string]any)["parts"] = []any{map[string]any{"type": "tool-Bash", "state": "output-error", "toolCallId": "lost", "executionStartedAt": 1796983197000}}
	marker := rows[6].(map[string]any)
	marker["depth"], marker["parentId"] = 0, nil
	marker["metadata"] = map[string]any{"isCompactionIndicator": true, "compactedMessageCount": 5, "compactedMessageIds": []string{"outer-0", "outer-1", "outer-2", "outer-3", "outer-4"}}
	data, _ := json.Marshal(pages)
	out, code, _ := almaCommand(t, string(data), almaArgs()...)
	if code != 0 || !strings.Contains(out, `"skipped_irregular_tools":1`) || !strings.Contains(out, `"skipped_steering":1`) || !strings.Contains(out, `"tools":1`) {
		t.Fatal("compacted calls must contribute no evidence")
	}
	for _, bad := range []string{strings.Replace(string(data), `"steering":true`, `"steering":false`, 1), strings.Replace(string(data), `"lost"`, `"private-check"`, 1)} {
		if _, code, _ := almaCommand(t, bad, almaArgs()...); code != 2 {
			t.Fatal("accepted invalid identity")
		}
	}
}

func TestAlmaCompactionAtPageJoin(t *testing.T) {
	pages := fictionalAlmaPages(t)
	rows := pages[0]["messages"].([]any)
	rows[0].(map[string]any)["metadata"] = map[string]bool{"isCompacted": true}
	marker := rows[99].(map[string]any)
	marker["depth"], marker["parentId"] = 0, nil
	marker["message"].(map[string]any)["role"] = "assistant"
	marker["metadata"] = map[string]any{"isCompactionIndicator": true, "compactedMessageCount": 1, "compactedMessageIds": []string{"outer-0"}}
	rows[98].(map[string]any)["message"].(map[string]any)["role"] = "user"
	data, _ := json.Marshal(pages)
	out, code, _ := almaCommand(t, string(data), almaArgs()...)
	if code != 0 || !strings.Contains(out, `"verified":0`) || !strings.Contains(out, `"unclaimed":1`) {
		t.Fatal("joined evidence across a compaction marker")
	}
}

func TestAlmaPageInputs(t *testing.T) {
	pages := fictionalAlmaPages(t)
	project := t.TempDir()
	var files []string
	for _, page := range pages {
		data, _ := json.Marshal(page)
		files = append(files, loopInput(t, almaInput(t, string(data), project)))
	}
	opts := observeOptions{episodes: true, source: "alma", thread: "private-X", project: project}
	r := observeFiles(files, opts, strings.NewReader(""))
	if r == nil || r.Alma == nil || r.Alma.Messages != 101 || r.Verification.Verified != 1 {
		t.Fatal("ordered page files refused")
	}
	for _, bad := range [][]string{{files[1], files[0]}, {files[0], files[0]}, {files[1]}, {files[0], "-"}} {
		if observeFiles(bad, opts, strings.NewReader("")) != nil {
			t.Fatal("invalid file list")
		}
	}
}

func TestAlmaDiscoveryStream(t *testing.T) {
	project := t.TempDir()
	pages := fictionalAlmaPages(t)
	data, _ := json.Marshal(pages)
	body := almaInput(t, string(data), project)
	cmd := NewRootCmd()
	var out strings.Builder
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetIn(strings.NewReader(body))
	cmd.SetArgs([]string{"learn", "--discover", learnGuide, "--source", "alma", "--thread", "private-X", "--project", project, "--log", "-", "--json"})
	if err := cmd.Execute(); err != nil || !strings.Contains(out.String(), `"sessions":1`) || !strings.Contains(out.String(), `"pages":2`) || !strings.Contains(out.String(), `"messages":101`) || strings.Contains(out.String(), "private-") {
		t.Fatal("discovery could not read complete pages privately")
	}
}

func TestAlmaDiscoveryWorkspace(t *testing.T) {
	workspace := t.TempDir()
	project := filepath.Join(workspace, "app")
	data, _ := json.Marshal(fictionalAlmaPages(t))
	raw := strings.ReplaceAll(string(data), "/demo", "app")
	raw = strings.Replace(raw, `"cwd":"app"`, `"cwd":`+jsonQuote(project), 1)
	raw = strings.Replace(raw, `"parts":[{"nested"`, `"parts":[`+strings.ReplaceAll(almaEdit, "/demo/", "app/")+`,{"nested"`, 1)
	path := loopInput(t, raw)
	args := []string{"learn", "--discover", learnGuide, "--source", "alma", "--project", project, "--thread", "private-X", "--log", path, "--json"}
	for _, tc := range []struct {
		dir  string
		want int
	}{{"", 1}, {workspace, 2}} {
		a := append([]string{}, args...)
		if tc.dir != "" {
			a = append(a, "--workspace", tc.dir)
		}
		out, _, err := runCLI(t, a...)
		var result discoveryReport
		if err != nil || json.Unmarshal([]byte(out), &result) != nil || result.Alma == nil || result.Alma.Matched != tc.want {
			t.Fatalf("expected %d project receipts", tc.want)
		}
	}
	trackingRefuse(t, append(args, "--workspace", t.TempDir())...)
}

func TestAlmaPageBoundaryGuards(t *testing.T) {
	pages := fictionalAlmaPages(t)
	rows := pages[0]["messages"].([]any)
	last := pages[1]["messages"].([]any)[0].(map[string]any)
	for _, n := range []int{200, 201} {
		var full []any
		for i := 0; i < n; i++ {
			var prev any
			if i > 0 {
				prev = fmt.Sprint("id", i-1)
			}
			full = append(full, map[string]any{"id": fmt.Sprint("id", i), "threadId": "private-X", "parentId": prev, "depth": i, "parentToolCallId": nil, "timestamp": sourceTime("2026-01-01T00:00:00Z").Add(time.Duration(i) * time.Second), "message": map[string]any{"role": "assistant", "id": fmt.Sprint("m", i), "parts": []any{map[string]any{"type": "text", "text": "Note."}}}})
		}
		var chain []map[string]any
		for i := 0; i < n; i += 100 {
			p := map[string]any{}
			for k, v := range pages[0] {
				p[k] = v
			}
			p["offset"], p["total"], p["messages"], p["hasMore"], p["nextOffset"] = i, n, full[i:min(n, i+100)], i+100 < n, nil
			if i+100 < n {
				p["nextOffset"] = i + 100
			}
			chain = append(chain, p)
		}
		raw, _ := json.Marshal(chain)
		if _, code, _ := almaCommand(t, string(raw), almaArgs()...); code != 0 {
			t.Fatal("exact or partial final page refused", n)
		}
	}
	rows[99].(map[string]any)["message"].(map[string]any)["parts"] = []any{map[string]any{"type": "text", "text": "Fix parser bug"}}
	last["message"].(map[string]any)["parts"] = []any{map[string]any{"type": "text", "text": "Done."}}
	body, _ := json.Marshal(pages)
	out, code, _ := almaCommand(t, string(body), almaArgs()...)
	if code != 0 || !strings.Contains(out, `"candidates":1`) || !strings.Contains(out, `"verified":0`) {
		t.Fatal("claim alone is not verification")
	}
}

func TestAlmaPagedPartBudget(t *testing.T) {
	pages := fictionalAlmaPages(t)
	rows := pages[0]["messages"].([]any)
	// Both historical densities fit the shared budget. With 64 full
	// messages, the remaining rows push the chain over 65,536 parts.
	check := func(want int) {
		t.Helper()
		raw, err := json.Marshal(pages)
		if err != nil {
			t.Fatal(err)
		}
		if _, code, _ := almaCommand(t, string(raw), almaArgs()...); code != want {
			t.Fatalf("part budget: exit %d, want %d", code, want)
		}
	}
	for i := 0; i < 64; i++ {
		parts := make([]any, 1024)
		for k := range parts {
			parts[k] = map[string]string{"type": "step-start"}
		}
		msg := rows[i].(map[string]any)["message"].(map[string]any)
		msg["parts"] = parts
		switch i {
		case 4, 8:
			check(0)
		case 9:
			msg["parts"] = append(parts, parts[0])
			check(2) // The per-message limit still applies independently.
			msg["parts"] = parts
		case 63:
			check(2)
		}
	}
}

func TestAlmaCompletePages(t *testing.T) {
	data, err := json.Marshal(fictionalAlmaPages(t))
	if err != nil {
		t.Fatal(err)
	}
	out, code, _ := almaCommand(t, string(data), almaArgs()...)
	if code != 0 {
		t.Fatalf("complete 100 + 1 original pages refused: exit %d, %s", code, out)
	}
	var r struct {
		Sessions     int                 `json:"sessions"`
		Alma         *almaCoverage       `json:"alma_coverage"`
		Verification *verificationReport `json:"verification"`
	}
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatal(err)
	}
	if r.Alma == nil || r.Alma.Messages != 101 || r.Sessions != 1 || r.Verification == nil || r.Verification.Verified != 1 || len(r.Verification.Items) != 1 || r.Verification.Items[0].Request.Message != 100 || r.Verification.Items[0].Check == nil || r.Verification.Items[0].Check.Message != 101 {
		t.Fatal("page boundary broke the task or its original ordinals", out)
	}
}

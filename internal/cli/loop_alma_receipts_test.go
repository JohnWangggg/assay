package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

const checkStart = `{"type":"tool-Bash","toolCallId":"private-start","state":"output-available","executionStartedAt":1796983197000,"executionDurationMs":50,"input":{"command":"cd /demo && set -o pipefail && make check 2>&1 | tail -38","run_in_background":true},"output":{"bash_id":"private-job","command":"cd /demo && set -o pipefail && make check 2>&1 | tail -38","background":true,"startedAt":"2026-12-11T09:59:57.010Z","status":"running","completed":false}}`
const checkReturn = `{"type":"tool-BashOutput","toolCallId":"private-result","state":"output-available","executionStartedAt":1796983199000,"executionDurationMs":500,"input":{"bash_id":"private-job","block":true},"output":{"bash_id":"private-job","running":false,"stdout":"check: all gates passed\n","stderr":"","stdoutTruncated":false,"stderrTruncated":false,"timedOut":false,"exitCode":0,"signal":null,"startedAt":"2026-12-11T09:59:57.010Z","finishedAt":"2026-12-11T09:59:58.000Z"}}`

func receiptFixture() string {
	body := strings.Replace(almaPage, "TOOLS", checkStart+","+checkReturn, 1)
	return strings.Replace(body, `"Done."}]`, `"**第 30 轮完成了。**\n\n所有检查均已通过。"}]`, 1)
}

func TestAlmaReceiptControls(t *testing.T) {
	for _, tc := range []struct{ from, to string }{
		{`"running":false`, `"running":true`}, {`"exitCode":0`, `"exitCode":1`}, {`"timedOut":false`, `"timedOut":true`}, {`"signal":null`, `"signal":"TERM"`}, {`"stdoutTruncated":false`, `"stdoutTruncated":true`}, {`"stderrTruncated":false,`, ``}, {`"block":true`, `"block":true,"filter":"check"`}, {`"stdout":"check: all gates passed`, `"stdout":"not check: all gates passed`}, {`"private-job","block"`, `"wrong","block"`}, {`09:59:58.000Z`, `09:59:56.000Z`}, {`09:59:58.000Z`, `10:00:01.000Z`}, {`"startedAt":"2026-12-11T09:59:57.010Z","finishedAt"`, `"startedAt":"2026-12-11T09:59:57.011Z","finishedAt"`},
	} {
		body := strings.Replace(receiptFixture(), tc.from, tc.to, 1)
		out, code, _ := almaCommand(t, body, append(almaArgs(), "--review-receipts")...)
		if body == receiptFixture() || code != 0 || !strings.Contains(out, `"linked":0`) || strings.Contains(out, `"passed":1`) {
			t.Fatal("unsafe result", tc.from, out)
		}
	}
}

func TestAlmaReceiptFreshness(t *testing.T) {
	edit := strings.Replace(almaEdit, "3197000", "3200000", 1)
	cases := []struct{ tools, reason string }{
		{checkStart + "," + checkReturn + "," + edit, "intervening_edit"},
		{checkStart + "," + strings.Replace(edit, "3200000", "3197500", 1) + "," + checkReturn, "intervening_edit"},
		{checkStart + "," + checkReturn + "," + strings.Replace(edit, "tool-Edit", "tool-Other", 1), "intervening_activity"},
		{checkStart + `,` + `{"type":"text","text":"Done."},` + checkReturn, "no_prior_receipt"},
		{checkStart + "," + checkReturn + "," + strings.Replace(checkReturn, "private-result", "private-reread", 1), "duplicate_terminal"},
	}
	for _, tc := range cases {
		body := strings.Replace(receiptFixture(), checkStart+","+checkReturn, tc.tools, 1)
		out, code, _ := almaCommand(t, body, append(almaArgs(), "--review-receipts")...)
		if code != 0 || !strings.Contains(out, `"linked":0`) || !strings.Contains(out, tc.reason) || strings.HasPrefix(tc.reason, "intervening") && !strings.Contains(out, `"barrier":`) {
			t.Fatal(tc.reason, out)
		}
	}
}

func TestAlmaReceiptHeadings(t *testing.T) {
	for _, s := range []string{"**Assay v0.8 第十七个开发快照完成了。**", "# 第29轮完成 · 记录", "**Task completed.**\\nFollow-up details"} {
		if !receiptClaim(s) {
			t.Error("missed heading")
		}
	}
	for _, s := range []string{"还没完成。", "第30轮完成了吗？", "第30轮完成了，但验证失败。", "第30轮完成了。\n不过测试未通过。", "> Task completed.", "Example: Task completed.", "Task completed if checks pass.", "第30轮完成 后再发布", "已完成修改，尚未验证。"} {
		if receiptClaim(s) {
			t.Error("uncertain completion accepted", s)
		}
	}
}

func TestAlmaReceiptArchive(t *testing.T) {
	pages := fictionalAlmaPages(t)
	rows := pages[0]["messages"].([]any)
	for i := 0; i < 4; i++ {
		rows[i].(map[string]any)["metadata"] = map[string]any{"isCompacted": true}
	}
	marker := rows[6].(map[string]any)
	marker["depth"], marker["parentId"] = 0, nil
	marker["metadata"] = map[string]any{"isCompactionIndicator": true, "compactedMessageCount": 4, "compactedMessageIds": []string{"outer-0", "outer-1", "outer-2", "outer-3"}}
	rows[0].(map[string]any)["message"].(map[string]any)["role"] = "user"
	var parts []any
	if json.Unmarshal([]byte("["+checkStart+","+checkReturn+`,{"type":"text","text":"Task completed. More detail."}]`), &parts) != nil {
		t.Fatal("fixture")
	}
	rows[1].(map[string]any)["message"].(map[string]any)["parts"] = parts
	body, _ := json.Marshal(pages)
	args := append(almaArgs(), "--review-receipts")
	plain, code, _ := almaCommand(t, string(body), append([]string{}, args...)...)
	if code != 0 || strings.Contains(plain, `"archived"`) || !strings.Contains(plain, `"paired":0`) {
		t.Fatal("archive entered live review", plain)
	}
	out, code, _ := almaCommand(t, string(body), append(args, "--include-archived")...)
	if code != 0 || !strings.Contains(out, `"archived":{"starts":1,"paired":1,"passed":1`) || !strings.Contains(out, `"live":{"starts":0`) {
		t.Fatal("archive missing or merged", out)
	}
}

func TestAlmaReceiptScope(t *testing.T) {
	for _, cmd := range []string{"cd /demo && make check || true", "cd /demo && make check 2>&1 | tail -38", "cd /demo && echo make check", "cd /demo && make check; true", "cd /demo && make check && echo done", "cd /demo && make check && make check", "cd /other && make check", "make check", "cd ./other/../demo && make check"} {
		raw := strings.ReplaceAll(receiptFixture(), "cd /demo && set -o pipefail && make check 2>&1 | tail -38", cmd)
		out, code, _ := almaCommand(t, raw, append(almaArgs(), "--review-receipts")...)
		if code != 0 || !strings.Contains(out, `"linked":0`) || strings.Contains(out, `"passed":1`) {
			t.Fatal(cmd, out)
		}
	}
	for _, flags := range [][]string{{"--source", "omp", "--episodes", "--project", "/demo", "--review-receipts", "-"}, append(almaArgs(), "--include-archived")} {
		if _, code, left := almaCommand(t, "unused", flags...); code != 2 || left != 6 {
			t.Fatal("invalid flag combination consumed input")
		}
	}
}

func TestAlmaReceiptForeground(t *testing.T) {
	cmd := `cd /demo && make check && make cross`
	tool := strings.NewReplacer("go test ./...", cmd, "ok private", "check: all gates passed").Replace(almaCheck)
	body := strings.Replace(receiptFixture(), checkStart+","+checkReturn, tool, 1)
	out, code, _ := almaCommand(t, body, append(almaArgs(), "--review-receipts")...)
	if code != 0 || !strings.Contains(out, `"linked":1`) || !strings.Contains(out, `"compound":true`) || !strings.Contains(out, `"paired":0`) {
		t.Fatal(out)
	}
}

func TestAlmaReceiptPollingAndLimits(t *testing.T) {
	poll := strings.NewReplacer("private-result", "private-poll", "3199000", "3198000", `"running":false`, `"running":true`, `"finishedAt":"2026-12-11T09:59:58.000Z"`, `"finishedAt":null`, `"exitCode":0`, `"exitCode":null`).Replace(checkReturn)
	for _, tc := range []struct {
		name, tools string
		linked      int
	}{
		{"poll", checkStart + "," + poll + "," + checkReturn, 1},
		{"conflicting-poll", checkStart + "," + strings.Replace(poll, `"exitCode":null`, `"exitCode":1`, 1) + "," + checkReturn, 0},
		{"missing", checkStart, 0},
		{"duplicate", checkStart + "," + strings.NewReplacer("private-start", "other-start", "3197000", "3197100").Replace(checkStart) + "," + checkReturn, 0},
		{"late", checkStart + "," + strings.Replace(checkReturn, "3199000", "3197020", 1), 0},
		{"mismatch", strings.Replace(checkStart, "tail -38", "tail -39", 1) + "," + checkReturn, 0},
	} {
		body := strings.Replace(receiptFixture(), checkStart+","+checkReturn, tc.tools, 1)
		out, code, _ := almaCommand(t, body, append(almaArgs(), "--review-receipts")...)
		var r struct {
			Review receiptReview `json:"receipt_review"`
		}
		if code != 0 || json.Unmarshal([]byte(out), &r) != nil || r.Review.Live.Linked != tc.linked {
			t.Error(tc.name)
		}
	}
}

func TestAlmaReceiptBoundary(t *testing.T) {
	pages := fictionalAlmaPages(t)
	rows := pages[0]["messages"].([]any)
	var begin, finish map[string]any
	if json.Unmarshal([]byte(checkStart), &begin) != nil || json.Unmarshal([]byte(checkReturn), &finish) != nil {
		t.Fatal("fixture")
	}
	rows[98].(map[string]any)["message"].(map[string]any)["parts"] = []any{begin}
	tail := pages[1]["messages"].([]any)[0].(map[string]any)
	tail["message"].(map[string]any)["parts"] = []any{finish, map[string]string{"type": "text", "text": "Task completed. Review the change."}}
	raw, _ := json.Marshal(pages)
	out, code, _ := almaCommand(t, string(raw), append(almaArgs(), "--review-receipts")...)
	if code != 0 || !strings.Contains(out, `"paired":0`) || !strings.Contains(out, `"linked":0`) {
		t.Fatal("receipt crossed user task")
	}
	body := strings.Replace(receiptFixture(), "Update private parser", "继续", 1)
	out, code, _ = almaCommand(t, body, append(almaArgs(), "--review-receipts")...)
	if code != 0 || !strings.Contains(out, `"unscoped_claims":1`) || !strings.Contains(out, `"linked":0`) {
		t.Fatal("orphan declaration lost or credited")
	}
}

func TestAlmaReceiptTreeAndContinuity(t *testing.T) {
	hash := strings.Repeat("a", 40)
	cmd := `cd /demo && test \"$(git write-tree)\" = ` + hash + ` && git diff --exit-code && make check && git diff --exit-code && git write-tree`
	body := strings.ReplaceAll(receiptFixture(), "cd /demo && set -o pipefail && make check 2>&1 | tail -38", cmd)
	body = strings.Replace(body, `passed\n`, `passed\n`+hash+`\n`, 1)
	for _, tc := range []struct {
		input string
		want  bool
	}{
		{body, true},
		{strings.Replace(body, `passed\n`+hash, `passed\n`+strings.Repeat("b", 40), 1), false},
		{strings.Replace(body, `"completed":false`, `"completed":false,"finishedAt":"2026-12-11T09:59:57.020Z"`, 1), false},
		{strings.Replace(body, `"running":false`, `"running":false,"command":"other"`, 1), false},
		{strings.Replace(body, `"running":false`, `"running":false,"completed":false`, 1), false},
		{strings.Replace(body, `"running":false`, `"running":false,"status":"running"`, 1), false},
	} {
		out, code, _ := almaCommand(t, tc.input, append(almaArgs(), "--review-receipts")...)
		if code != 0 || strings.Contains(out, `"tree_matched":true`) != tc.want || strings.Contains(out, `"linked":1`) != tc.want {
			t.Errorf("tree or identity mismatch accepted, want %t", tc.want)
		}
	}
}

func TestAlmaReceiptEditKinds(t *testing.T) {
	for ext, kind := range map[string]string{".md": "markdown", "_test.go": "go_test", ".go": "go_source", ".json": "other"} {
		edit := strings.NewReplacer("3197000", "3200000", "private.go", "private"+ext).Replace(almaEdit)
		raw := strings.Replace(receiptFixture(), checkReturn, checkReturn+","+edit, 1)
		out, code, _ := almaCommand(t, raw, append(almaArgs(), "--review-receipts")...)
		if code != 0 || !strings.Contains(out, `"edit_kind":"`+kind+`"`) || !strings.Contains(out, `"linked":0`) {
			t.Errorf("wrong intervention %s", kind)
		}
	}
}

func TestAlmaReceiptRegionCut(t *testing.T) {
	pages := fictionalAlmaPages(t)
	rows := pages[0]["messages"].([]any)
	for i := 0; i < 2; i++ {
		rows[i].(map[string]any)["metadata"] = map[string]any{"isCompacted": true}
	}
	marker := rows[5].(map[string]any)
	marker["depth"], marker["parentId"] = 0, nil
	marker["metadata"] = map[string]any{"isCompactionIndicator": true, "compactedMessageCount": 2, "compactedMessageIds": []string{"outer-0", "outer-1"}}
	var begin, end any
	if json.Unmarshal([]byte(checkStart), &begin) != nil || json.Unmarshal([]byte(checkReturn), &end) != nil {
		t.Fatal("fixture")
	}
	rows[1].(map[string]any)["message"].(map[string]any)["parts"] = []any{begin}
	rows[2].(map[string]any)["message"].(map[string]any)["parts"] = []any{end}
	data, _ := json.Marshal(pages)
	out, code, _ := almaCommand(t, string(data), append(almaArgs(), "--review-receipts", "--include-archived")...)
	var r struct {
		Review receiptReview `json:"receipt_review"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &r) != nil || r.Review.Archived == nil || r.Review.Archived.Unknown != 1 || r.Review.Archived.Paired+r.Review.Live.Paired != 0 {
		t.Fatal("cross-region match")
	}
}

func TestAlmaReceiptContradictions(t *testing.T) {
	for _, bad := range []string{`"signal":"TERM",`, `"running":true,`, `"completed":false,`, `"status":"failed",`} {
		tool := strings.NewReplacer("go test ./...", "make check", "ok private", "check: all gates passed", `"exitCode":0`, bad+`"exitCode":0`).Replace(almaCheck)
		body := strings.Replace(receiptFixture(), checkStart+","+checkReturn, tool, 1)
		out, code, _ := almaCommand(t, body, append(almaArgs(), "--review-receipts")...)
		if code != 0 || !strings.Contains(out, `"linked":0`) {
			t.Error("contradictory foreground status", bad)
		}
	}
}

func TestAlmaReceiptApprovalAfterReport(t *testing.T) {
	pages := fictionalAlmaPages(t)
	rows := pages[0]["messages"].([]any)
	rows[96].(map[string]any)["message"].(map[string]any)["role"] = "user"
	rows[98].(map[string]any)["message"].(map[string]any)["parts"] = []any{map[string]any{"type": "text", "text": "# Study results\n\n" + strings.Repeat("Finding. ", 90)}}
	rows[99].(map[string]any)["message"].(map[string]any)["parts"] = []any{map[string]any{"type": "text", "text": "可以"}}
	raw, _ := json.Marshal(pages)
	out, code, _ := almaCommand(t, string(raw), append(almaArgs(), "--review-receipts")...)
	if code != 0 || !strings.Contains(out, `"unscoped_claims":1`) {
		t.Fatal("approval after a long report inherited an old request")
	}
}

func TestAlmaReceiptNoBackfill(t *testing.T) {
	// A rejected terminal record cannot be replaced by a more convenient one.
	for _, bad := range []string{
		strings.Replace(checkReturn, `"signal":null`, `"signal":"TERM"`, 1),
		strings.Replace(checkReturn, `"stdoutTruncated":false,`, ``, 1),
		strings.Replace(checkReturn, `09:59:58.000Z`, `09:59:56.000Z`, 1),
	} {
		second := strings.NewReplacer("private-result", "other-result", "3199000", "3200000").Replace(checkReturn)
		body := strings.Replace(receiptFixture(), checkReturn, bad+","+second, 1)
		out, code, _ := almaCommand(t, body, append(almaArgs(), "--review-receipts")...)
		if code != 0 || !strings.Contains(out, `"linked":0`) || strings.Contains(out, `"passed":1`) {
			t.Error("later terminal backfilled an invalid result")
		}
	}
}

func TestAlmaReceiptInvalidTiming(t *testing.T) {
	bad := strings.NewReplacer("private-result", "bad-time", "3199000", "3198500", `"executionDurationMs":500`, `"executionDurationMs":0`).Replace(checkReturn)
	body := strings.Replace(receiptFixture(), checkReturn, bad+","+checkReturn, 1)
	out, code, _ := almaCommand(t, body, append(almaArgs(), "--review-receipts")...)
	if code != 0 || strings.Contains(out, `"passed":1`) {
		t.Error("uncertain receipt time allowed a second terminal")
	}
}

func TestAlmaReceiptBinding(t *testing.T) {
	out, code, _ := almaCommand(t, receiptFixture(), append(almaArgs(), "--review-receipts")...)
	if code != 0 {
		t.Fatalf("background review refused, exit %d", code)
	}
	var r struct {
		Review struct {
			Live struct{ Passed, Paired, Claims, Linked int } `json:"live"`
		} `json:"receipt_review"`
		Verification verificationReport `json:"verification"`
	}
	if json.Unmarshal([]byte(out), &r) != nil || r.Review.Live.Paired != 1 || r.Review.Live.Passed != 1 || r.Review.Live.Claims != 1 || r.Review.Live.Linked != 1 || r.Verification.Verified != 0 {
		t.Fatal("expected a separate linked receipt, strict verification unchanged", out)
	}
}

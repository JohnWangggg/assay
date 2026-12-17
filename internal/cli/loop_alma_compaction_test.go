package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

const compactSample = `{"scope":"active-path","total":8,"missingMessageIds":[],"offset":0,"limit":100,"hasMore":false,"nextOffset":null,"contentMode":"original","sourceTextTruncated":false,"messages":[
{"id":"a","threadId":"private-X","parentId":null,"depth":0,"parentToolCallId":null,"timestamp":"2026-12-11T09:59:50Z","metadata":{"isCompacted":true},"message":{"id":"ma","role":"user","parts":[{"type":"text","text":"Fix old bug"}]}},
{"id":"b","threadId":"private-X","parentId":"a","depth":1,"parentToolCallId":null,"timestamp":"2026-12-11T09:59:51Z","metadata":{"isCompacted":true},"message":{"id":"mb","role":"assistant","parts":[OLD,{"type":"text","text":"Done."}]}},
{"id":"c","threadId":"private-X","parentId":"b","depth":2,"parentToolCallId":null,"timestamp":"2026-12-11T09:59:54Z","message":{"id":"mc","role":"user","parts":[{"type":"text","text":"Fix parser bug"}]}},
{"id":"d","threadId":"private-X","parentId":"c","depth":3,"parentToolCallId":null,"timestamp":"2026-12-11T09:59:55Z","message":{"id":"md","role":"assistant","parts":[BEFORE]}},
{"id":"e","threadId":"private-X","parentId":null,"depth":0,"parentToolCallId":null,"timestamp":"2026-12-11T09:59:59Z","metadata":{"isCompactionIndicator":true,"compactedMessageCount":2,"compactedMessageIds":["a","b"]},"message":{"id":"me","role":"assistant","parts":[{"type":"text","text":"Done!"}]}},
{"id":"f","threadId":"private-X","parentId":"e","depth":5,"parentToolCallId":null,"timestamp":"2026-12-11T10:00:00Z","message":{"id":"mf","role":"assistant","parts":[{"type":"text","text":"Done."}]}},
{"id":"g","threadId":"private-X","parentId":"f","depth":6,"parentToolCallId":null,"timestamp":"2026-12-11T10:00:01Z","message":{"id":"mg","role":"user","parts":[{"type":"text","text":"Update parser"}]}},
{"id":"h","threadId":"private-X","parentId":"g","depth":7,"parentToolCallId":null,"timestamp":"2026-12-11T10:00:02Z","message":{"id":"mh","role":"assistant","parts":[AFTER,{"type":"text","text":"Done."}]}}]}`

func compactBody() string {
	old := strings.NewReplacer("private-check", "old", "3198000", "3192000").Replace(almaCheck)
	after := strings.NewReplacer("private-check", "after", "3198000", "3203000").Replace(almaCheck)
	return strings.NewReplacer("OLD", old, "BEFORE", almaCheck, "AFTER", after).Replace(compactSample)
}

func TestAlmaCompactionReplay(t *testing.T) {
	body := compactBody()
	if _, code, _ := almaCommand(t, body, almaArgs()...); code != 2 {
		t.Fatal("ordinary observation accepted a detached row")
	}
	args := append(almaArgs(), replayFiles(t, "any_task", "check_passed", "completion")...)
	out, code, _ := almaCommand(t, body, args...)
	var r struct {
		Method       *methodObservation  `json:"method_observation"`
		Verification *verificationReport `json:"verification"`
		Alma         *almaCoverage       `json:"alma_coverage"`
	}
	if err := json.Unmarshal([]byte(out), &r); err != nil || code != 0 || r.Method == nil || r.Verification == nil || r.Alma == nil {
		t.Fatal(err, out)
	}
	m, v, a := r.Method, r.Verification, r.Alma
	if m.Tasks != 2 || m.Observed != 1 || m.Unknown != 1 || len(m.Items) != 2 || m.Items[0].Reason != "missing_after" || m.Items[1].Request != 7 ||
		v.Tasks != 2 || v.Unclaimed != 1 || v.Verified != 1 || len(v.Items) != 2 || v.Items[0].Request.Message != 3 || v.Items[0].Claim != nil || v.Items[1].Check == nil || v.Items[1].Check.Message != 8 ||
		a.Messages != 8 || a.Parts != 10 || a.Tools != 2 || a.VisibleText != 4 || len(a.Events) != 4 || a.Events[0].Message != 3 || strings.Contains(out, "Done!") {
		t.Fatal(out)
	}
	for _, want := range []string{`"skipped_compacted_messages":2`, `"compaction_boundaries":1`, `"compacted_prefix_and_indicator_excluded"`, `"no_evidence_across_compaction"`} {
		if !strings.Contains(out, want) {
			t.Error(want, out)
		}
	}
}

func TestAlmaCompactionAdjacent(t *testing.T) {
	body := strings.NewReplacer(`"id":"c",`, `"id":"c","metadata":{"isCompacted":true},`, `"id":"d",`, `"id":"d","metadata":{"isCompacted":true},`,
		`Count":2`, `Count":4`, `["a","b"]`, `["a","b","c","d"]`).Replace(compactBody())
	rule := replayFiles(t, "any_task", "check_passed", "completion")
	out, code, _ := almaCommand(t, body, append(almaArgs(), rule...)...)
	if code != 0 || !strings.Contains(out, `"skipped_compacted_messages":4`) || !strings.Contains(out, `"observed":1`) || !strings.Contains(out, `"tools":1`) || strings.Contains(out, `"message":3`) {
		t.Fatal(out)
	}
	prefix, _, found := strings.Cut(body, ",\n"+`{"id":"f"`)
	last := strings.Replace(prefix, `"total":8`, `"total":5`, 1) + `]}`
	if !found || !json.Valid([]byte(last)) {
		t.Fatal("invalid fixture")
	}
	if _, code, _ := almaCommand(t, last, append(almaArgs(), rule...)...); code != 2 {
		t.Fatal("accepted terminal marker")
	}
}

func TestAlmaCompactionRefuse(t *testing.T) {
	rule := replayFiles(t, "any_task", "check_passed", "completion")
	for _, pair := range [][2]string{
		{`"ma",`, `"ma","metadata":{"isCompacted":false},`}, {`"me",`, `"me","metadata":{"isCompactionIndicator":true},`},
		{`"metadata":{"isCompacted":true},"message":{`, `"message":{"metadata":{"isCompacted":true},`},
		{`"text":"Done!"`, `"text":"Done!","visible":true`},
		{`"isCompactionIndicator":true`, `"isCompactionIndicator":false`}, {`"isCompacted":true`, `"isCompacted":false`},
		{`"id":"c",`, `"id":"c","metadata":{"isCompacted":true},`}, {`"id":"g",`, `"id":"g","metadata":{"isCompactionIndicator":true},`},
		{`Count":2`, `Count":0`}, {`Count":2`, `Count":2.5`}, {`Count":2`, `Count":1`},
		{`["a","b"]`, `["b","a"]`}, {`["a","b"]`, `["a","a"]`}, {`["a","b"]`, `["ma","mb"]`},
		{`"me","role":"assistant"`, `"me","role":"user"`}, {`"me"`, `"ma"`}, {`"id":"b"`, `"id":"a"`},
		{`"parentId":"e"`, `"parentId":"d"`}, {`"parentId":"a"`, `"parentId":null`}, {`"depth":5`, `"depth":1`},
		{`"text":"Done!"`, `"hidden":true,"text":"Done!"`}, {`"text":"Done!"`, `"text":"Done!","input":null`},
		{`"text":"Done!"`, `"text":"Done!","toolName":"Read"`}, {`"text":"Done!"`, `"text":"Done!"},{"type":"file"`},
		{`"text":"Done!"`, `"text":"Done!","truncated":true`}, {`"text":"Fix old bug"`, `"text":"x","truncated":true`},
		{`"id":"e","threadId":"private-X","parentId":null`, `"id":"e","threadId":"private-X","parentId":"d"`},
		{`"depth":0,"parentToolCallId":null,"timestamp":"2026-12-11T09:59:59Z"`, `"depth":4,"parentToolCallId":null,"timestamp":"2026-12-11T09:59:59Z"`},
		{`"compactedMessageCount":2,`, ""}, {`"compactedMessageIds":["a","b"]`, `"unrelated":[]`},
		{`"text":"Done!"`, `"text":"Done!","visible":false`}, {`"text":"Done!"`, `"text":" "`},
		{`"isCompacted":true`, `"isCompacted":"true"`}, {`"missingMessageIds":[]`, `"missingMessageIds":["z"]`},
		{`"executionDurationMs":500`, `"executionDurationMs":0`}, {`"stdoutComplete":true`, `"stdoutTruncated":true,"stdoutComplete":true`},
		{`"old"`, `"private-check"`}, {`"old"`, `""`}, {`09:59:51`, `09:59:50`}, {`"hasMore":false`, `"hasMore":true`},
	} {
		body := strings.Replace(compactBody(), pair[0], pair[1], 1)
		out, code, _ := almaCommand(t, body, append(almaArgs(), rule...)...)
		if code != 2 || strings.TrimSpace(out) != `{"error":"invalid_input"}` {
			t.Errorf("%v: %s", pair, out)
		}
	}
}

package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/johnwangggg/assay/internal/config"
)

func TestPassagesConstrained(t *testing.T) {
	home := setupHome(t)
	const doc = "# PrivateHeading\n\nNotes.\n\nFor a bug fix, tests must fail before editing project files."
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		var req struct {
			Messages []struct{ Content string }
			Format   json.RawMessage `json:"response_format"`
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil || len(req.Messages) != 2 {
			http.Error(w, "bad request", 400)
			return
		}
		var payload struct {
			IDs   []int `json:"requested_ids"`
			Units []numberedExcerpt
		}
		if err := json.Unmarshal([]byte(req.Messages[1].Content), &payload); err != nil {
			t.Error(err)
		}
		answer := `{"candidates":[` + passageItem + `]}`
		critic := n == 2 || n == 3
		wantPrompt := passagePrompt
		ids := payload.IDs
		if critic {
			wantPrompt = numberedCriticPrompt
			answer = `{"verdict":"supported","reason":"conditional","evidence_id":3}`
			for _, unit := range payload.Units {
				ids = append(ids, unit.ID)
			}
		}
		if req.Messages[0].Content != wantPrompt {
			t.Error("unexpected system prompt")
		}
		if n == 4 {
			if string(req.Format) != `{"type":"json_object"}` {
				t.Error("default format changed")
			}
		} else {
			checkPassageFormat(t, req.Format, ids, critic)
		}
		fmt.Fprintf(w, `{"choices":[{"message":{"content":%s}}]}`, jsonQuote(answer))
	}))
	defer server.Close()
	pointGateways(t, home, server.URL)
	cfg, err := config.Load(filepath.Join(home, "config.yaml"))
	if err != nil || len(cfg.Gateways) == 0 {
		t.Fatal("missing test gateway")
	}
	var gateway string
	for gateway = range cfg.Gateways {
		break
	}
	proposal := loopInput(t, string(passageInput(doc, passageItem)))
	args := []string{"loop", "method", "passages", loopInput(t, doc), "--revision", "demo"}
	for i, flags := range [][]string{
		{"--constrained"},
		{"--constrained", "--proposal", proposal},
		{"--constrained", "--local-model", gateway, "--critic-model", gateway},
		{"--constrained", "--proposal", proposal, "--critic-model", gateway},
		{"--local-model", gateway},
	} {
		out, _, err := runCLI(t, append(args, flags...)...)
		if i < 2 {
			if err == nil || strings.TrimSpace(out) != `{"status":"invalid"}` || calls.Load() != 0 {
				t.Fatalf("expected refusal, got %q %v", out, err)
			}
		} else if err != nil || calls.Load() != int32(i) || i < 4 && !strings.Contains(out, `"invalid_reply"`) {
			t.Fatalf("case %d: calls=%d err=%v out=%s", i, calls.Load(), err, out)
		}
	}
}

func checkPassageFormat(t *testing.T, raw json.RawMessage, ids []int, critic bool) {
	t.Helper()
	var f struct {
		Type string
		JSON struct {
			Name   string
			Strict bool
			Schema map[string]any
		} `json:"json_schema"`
	}
	if json.Unmarshal(raw, &f) != nil || f.Type != "json_schema" || !f.JSON.Strict || f.JSON.Name == "" || strings.Contains(string(raw), "PrivateHeading") {
		t.Errorf("unexpected format %s", raw)
		return
	}
	fields := func(s map[string]any, want string) map[string]any {
		p, _ := s["properties"].(map[string]any)
		if s["type"] != "object" || s["additionalProperties"] != false || fmt.Sprint(s["required"]) != want || len(p) != len(strings.Fields(want)) {
			t.Errorf("unexpected object %v", s)
		}
		return p
	}
	s := f.JSON.Schema
	var props map[string]any
	if critic {
		props = fields(s, "[verdict reason evidence_id]")
	} else {
		arr, _ := fields(s, "[candidates]")["candidates"].(map[string]any)
		if arr["type"] != "array" || arr["maxItems"] != float64(3) {
			t.Error(arr)
		}
		item, _ := arr["items"].(map[string]any)
		props = fields(item, "[evidence_id scope before after]")
	}
	id, _ := props["evidence_id"].(map[string]any)
	if id["type"] != "integer" || len(ids) == 0 || fmt.Sprint(id["enum"]) != fmt.Sprint(ids) {
		t.Errorf("evidence %v, visible %v", id, ids)
	}
}

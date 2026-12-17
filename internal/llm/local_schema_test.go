package llm

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/johnwangggg/assay/internal/config"
)

func TestSingleAttemptLocalReview(t *testing.T) {
	for _, response := range []string{"", `{"choices":[{"message":{"content":"bad"}}]}`, `{"choices":[{"message":{"content":"{}"},"finish_reason":"length"}]}`} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if response == "" {
				w.WriteHeader(503)
			} else {
				io.WriteString(w, response)
			}
		}))
		c := New("test", config.Gateway{IsLocal: true, Provider: "openai_compatible", BaseURL: srv.URL}, nil)
		c.SetLoopbackOnly()
		ctx := WithLocalSchema(WithSingleAttempt(t.Context()), "test", map[string]any{"type": "object"})
		_, err := c.Call(ctx, "question", "sample", "")
		srv.Close()
		if err == nil || c.Usage.Calls != 1 || c.Usage.Retries != 0 || c.Usage.Repairs != 0 {
			t.Fatal("unexpected retry or repair")
		}
	}
}

func TestLocalSchemaNoFallbackOrCarryover(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Format struct{ Type string } `json:"response_format"`
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil || req.Format.Type != "json_object" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		io.WriteString(w, `{"choices":[{"message":{"content":"{}"}}]}`)
	}))
	defer srv.Close()
	c := New("test", config.Gateway{IsLocal: true, Provider: "openai_compatible", BaseURL: srv.URL}, nil)
	c.SetLoopbackOnly()
	ctx := WithLocalSchema(t.Context(), "test", map[string]any{"type": "object"})
	if _, err := c.Call(ctx, "", "", ""); err == nil || c.Usage.Calls != 1 {
		t.Fatal("expected one rejected request without fallback")
	}
	if _, err := c.Call(t.Context(), "", "", ""); err != nil || c.Usage.Calls != 2 {
		t.Fatal("ordinary call inherited schema")
	}
}

func TestLocalSchemaRequiresLoopbackOpenAI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("unexpected request")
		w.WriteHeader(400)
	}))
	defer srv.Close()
	ctx := WithLocalSchema(t.Context(), "test", map[string]any{"type": "object"})
	for _, gw := range []config.Gateway{
		{Provider: "openai_compatible", BaseURL: srv.URL},
		{IsLocal: true, Provider: "anthropic_compatible", BaseURL: srv.URL},
		{IsLocal: true, Provider: "openai_compatible", BaseURL: "https://example.invalid"},
	} {
		c := New("test", gw, nil)
		c.SetLoopbackOnly()
		if _, err := c.Call(ctx, "", "", ""); err == nil || c.Usage.Calls != 0 {
			t.Fatal("schema call was not blocked")
		}
	}
	c := New("test", config.Gateway{IsLocal: true, Provider: "openai_compatible", BaseURL: srv.URL}, nil)
	if _, err := c.Call(ctx, "", "", ""); !errors.Is(err, ErrPrivacy) {
		t.Fatal("unhardened client accepted")
	}
	c.SetLoopbackOnly()
	c.SetBudget(Budget{MaxTokensPerRun: 1})
	if _, err := c.Call(ctx, "", "", ""); !errors.Is(err, ErrBudget) {
		t.Fatal(err)
	}
}

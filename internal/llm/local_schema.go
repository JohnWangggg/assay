package llm

import "context"

type localSchemaKey struct{}
type singleAttemptKey struct{}

// WithSingleAttempt disables application-level retries for one bounded review.
func WithSingleAttempt(ctx context.Context) context.Context {
	return context.WithValue(ctx, singleAttemptKey{}, true)
}

type localSchema struct {
	Name   string         `json:"name"`
	Strict bool           `json:"strict"`
	Schema map[string]any `json:"schema"`
}

// WithLocalSchema requires strict generation on a SetLoopbackOnly OpenAI-compatible client.
// The caller supplies a program-defined schema and must still validate the reply.
func WithLocalSchema(ctx context.Context, name string, schema map[string]any) context.Context {
	return context.WithValue(ctx, localSchemaKey{}, localSchema{Name: name, Strict: true, Schema: schema})
}

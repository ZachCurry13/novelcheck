package llm

import "context"

type schemaKey struct{}

// WithSchema asks for an answer in this JSON shape (Ollama and LM Studio hold the model to it). The model answers in the
// shape's order: a json.RawMessage keeps the order it is written in, a map is sent sorted by name.
func WithSchema(ctx context.Context, schema any) context.Context {
	return context.WithValue(ctx, schemaKey{}, schema)
}

func schemaFormat(ctx context.Context) map[string]any {
	s := ctx.Value(schemaKey{})
	if s == nil {
		return nil
	}
	return map[string]any{"type": "json_schema", "json_schema": map[string]any{"name": "answer", "schema": s}}
}

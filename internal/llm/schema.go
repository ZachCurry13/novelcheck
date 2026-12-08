package llm

import "context"

type schemaKey struct{}

// WithSchema asks for an answer in this JSON shape (Ollama and LM Studio hold the model to it).
func WithSchema(ctx context.Context, schema map[string]any) context.Context {
	return context.WithValue(ctx, schemaKey{}, schema)
}

func schemaFormat(ctx context.Context) map[string]any {
	s, ok := ctx.Value(schemaKey{}).(map[string]any)
	if !ok {
		return nil
	}
	return map[string]any{"type": "json_schema", "json_schema": map[string]any{"name": "answer", "schema": s}}
}

package output

import (
	"io"
	"testing"
	"time"

	clierrors "github.com/thedavidweng/qualtrics-cli/internal/errors"
)

func benchmarkEnvelope() *Envelope {
	items := make([]map[string]any, 32)
	for i := range items {
		items[i] = map[string]any{
			"id":       "SV_0123456789123",
			"name":     "Customer Feedback Survey",
			"owner":    "research-operations",
			"active":   true,
			"position": i,
		}
	}
	return NewEnvelope("surveys.list", "default", SchemaVersion, "req-bench", map[string]any{"items": items}, 1500*time.Millisecond)
}

func BenchmarkRenderSuccessCompact(b *testing.B) {
	r := NewRenderer(io.Discard, io.Discard, true, false)
	env := benchmarkEnvelope()
	b.ReportAllocs()
	for b.Loop() {
		r.RenderSuccess(env)
	}
}

func BenchmarkRenderSuccessPretty(b *testing.B) {
	r := NewRenderer(io.Discard, io.Discard, true, true)
	env := benchmarkEnvelope()
	b.ReportAllocs()
	for b.Loop() {
		r.RenderSuccess(env)
	}
}

func BenchmarkRenderError(b *testing.B) {
	r := NewRenderer(io.Discard, io.Discard, true, false)
	err := clierrors.New(clierrors.ValidationFailed, "bad input", clierrors.CatValidation, false, nil)
	env := NewErrorEnvelope("surveys.create", "default", SchemaVersion, "req-bench", err, 25*time.Millisecond)
	b.ReportAllocs()
	for b.Loop() {
		r.RenderError(env)
	}
}

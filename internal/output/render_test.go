package output

import (
	"bytes"
	"testing"
	"time"

	clierrors "github.com/thedavidweng/qualtrics-cli/internal/errors"
)

func TestRenderSuccessCompactJSON(t *testing.T) {
	var stdout, stderr bytes.Buffer
	r := NewRenderer(&stdout, &stderr, true, false)
	env := NewEnvelope("surveys.list", "default", SchemaVersion, "req-1", map[string]any{"count": 2}, 1500*time.Millisecond)

	r.RenderSuccess(env)

	want := `{"ok":true,"data":{"count":2},"meta":{"command":"surveys.list","profile":"default","duration_ms":1500,"schema_version":"2026-09-20","request_id":"req-1"}}` + "\n"
	if got := stdout.String(); got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestRenderSuccessPrettyJSON(t *testing.T) {
	var stdout, stderr bytes.Buffer
	r := NewRenderer(&stdout, &stderr, true, true)
	env := NewEnvelope("surveys.list", "default", SchemaVersion, "req-1", map[string]any{"count": 2}, 1500*time.Millisecond)

	r.RenderSuccess(env)

	want := `{
  "ok": true,
  "data": {
    "count": 2
  },
  "meta": {
    "command": "surveys.list",
    "profile": "default",
    "duration_ms": 1500,
    "schema_version": "2026-09-20",
    "request_id": "req-1"
  }
}` + "\n"
	if got := stdout.String(); got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}

func TestRenderErrorJSON(t *testing.T) {
	var stdout, stderr bytes.Buffer
	r := NewRenderer(&stdout, &stderr, true, false)
	err := clierrors.New(clierrors.ValidationFailed, "bad input", clierrors.CatValidation, false, nil)
	env := NewErrorEnvelope("surveys.create", "default", SchemaVersion, "req-2", err, 25*time.Millisecond)

	r.RenderError(env)

	want := `{"ok":false,"error":{"code":"VALIDATION_FAILED","message":"bad input","category":"validation","retryable":false},"meta":{"command":"surveys.create","profile":"default","duration_ms":25,"schema_version":"2026-09-20","request_id":"req-2"}}` + "\n"
	if got := stdout.String(); got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestRenderErrorText(t *testing.T) {
	var stdout, stderr bytes.Buffer
	r := NewRenderer(&stdout, &stderr, false, false)
	err := clierrors.New(clierrors.ValidationFailed, "bad input", clierrors.CatValidation, false, nil)
	env := NewErrorEnvelope("surveys.create", "default", SchemaVersion, "req-2", err, 0)

	r.RenderError(env)

	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	if got, want := stderr.String(), "Error: bad input\n"; got != want {
		t.Fatalf("stderr = %q, want %q", got, want)
	}
}

func TestRenderSuccessTextWritesNothing(t *testing.T) {
	var stdout, stderr bytes.Buffer
	r := NewRenderer(&stdout, &stderr, false, false)
	env := NewEnvelope("surveys.list", "default", SchemaVersion, "req-1", nil, 0)

	r.RenderSuccess(env)

	if stdout.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("output = stdout %q stderr %q, want both empty", stdout.String(), stderr.String())
	}
}

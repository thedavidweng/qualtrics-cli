package output

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
)

const SchemaVersion = "2026-09-20"

var writerPool = sync.Pool{
	New: func() any {
		return bufio.NewWriterSize(io.Discard, 32*1024)
	},
}

type Renderer struct {
	Stdout io.Writer
	Stderr io.Writer
	JSON   bool
	Pretty bool
}

func NewRenderer(stdout, stderr io.Writer, jsonMode, pretty bool) *Renderer {
	if stdout == nil {
		stdout = os.Stdout
	}
	if stderr == nil {
		stderr = os.Stderr
	}
	return &Renderer{
		Stdout: stdout,
		Stderr: stderr,
		JSON:   jsonMode,
		Pretty: pretty,
	}
}

func (r *Renderer) RenderSuccess(env *Envelope) {
	if r.JSON {
		r.encodeTo(r.Stdout, env)
	}
}

func (r *Renderer) RenderError(env *ErrorEnvelope) {
	if r.JSON {
		r.encodeTo(r.Stdout, env)
		return
	}
	fmt.Fprintf(r.Stderr, "Error: %s\n", env.Error.Message)
}

func (r *Renderer) encodeTo(w io.Writer, v any) {
	bw, ok := writerPool.Get().(*bufio.Writer)
	if !ok {
		bw = bufio.NewWriterSize(io.Discard, 32*1024)
	}
	bw.Reset(w)
	enc := json.NewEncoder(bw)
	if r.Pretty {
		enc.SetIndent("", "  ")
	}
	_ = enc.Encode(v)
	_ = bw.Flush()
	bw.Reset(io.Discard)
	writerPool.Put(bw)
}

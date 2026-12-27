package cli

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/thedavidweng/qualtrics-cli/internal/qualtrics"
)

const benchPayloadMiB = 100

func benchChunk() []byte { return bytes.Repeat([]byte("0123456789abcdef"), 4096) }

func benchDownloadServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Disposition", `attachment; filename="bench.zip"`)
		w.Header().Set("Content-Type", "application/zip")
		w.WriteHeader(http.StatusOK)
		chunk := benchChunk()
		for written := 0; written < benchPayloadMiB<<20; written += len(chunk) {
			_, _ = w.Write(chunk)
		}
	}))
}

func benchUploadServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"result":{},"meta":{"httpStatus":"200 - OK"}}`))
	}))
}

func benchZipArchive(b testing.TB, files, sizePerFile int) []byte {
	b.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	content := make([]byte, sizePerFile)
	for i := range content {
		content[i] = byte(i*37 + i/251)
	}
	for i := 0; i < files; i++ {
		f, err := w.Create(fmt.Sprintf("dir%d/file_%04d.csv", i%4, i))
		if err != nil {
			b.Fatal(err)
		}
		if _, err := f.Write(content); err != nil {
			b.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		b.Fatal(err)
	}
	return buf.Bytes()
}

func benchWritePayloadFile(b testing.TB) string {
	b.Helper()
	path := filepath.Join(b.TempDir(), "responses.csv")
	if err := os.WriteFile(path, bytes.Repeat([]byte("r"), benchPayloadMiB<<20), 0o600); err != nil {
		b.Fatal(err)
	}
	return path
}

func benchJobServer(completeAfter time.Duration) *httptest.Server {
	started := time.Now()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		status := "inProgress"
		pct := 10.0
		if time.Since(started) >= completeAfter {
			status = "complete"
			pct = 100
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"result":{"progressId":"ES_bench","status":%q,"percentComplete":%v},"meta":{"httpStatus":"200 - OK"}}`, status, pct)
	}))
}

func benchPollLatency(b *testing.B, detect func(context.Context, time.Duration, func(context.Context) (qualtrics.Job, error)) time.Duration) {
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		srv := benchJobServer(300 * time.Millisecond)
		client := qualtrics.NewClient(srv.URL, "tok", 30*time.Second)
		fetch := func(ctx context.Context) (qualtrics.Job, error) {
			return client.GetExport(ctx, "ES_bench")
		}
		b.StartTimer()
		latency := detect(context.Background(), 5*time.Second, fetch)
		b.StopTimer()
		srv.Close()
		if latency < 0 {
			b.Fatal("detection failed")
		}
		b.ReportMetric(float64(latency.Milliseconds()), "ms/detect")
	}
}

func BenchmarkDownloadExportPayload100MiB(b *testing.B) {
	srv := benchDownloadServer()
	defer srv.Close()
	client := qualtrics.NewClient(srv.URL, "tok", 5*time.Minute)
	ctx := context.Background()
	dir := b.TempDir()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		out := filepath.Join(dir, fmt.Sprintf("out%d.zip", i))
		n, err := downloadExportToFile(ctx, client, "ES_bench", out)
		if err != nil {
			b.Fatal(err)
		}
		if n < benchPayloadMiB<<20 {
			b.Fatalf("short download: %d", n)
		}
	}
}

func BenchmarkUploadImportPayload100MiB(b *testing.B) {
	srv := benchUploadServer()
	defer srv.Close()
	client := qualtrics.NewClient(srv.URL, "tok", 5*time.Minute)
	ctx := context.Background()
	path := benchWritePayloadFile(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := uploadImportFromFile(ctx, client, "ES_bench", path); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkExtractZipManyFiles(b *testing.B) {
	archive := benchZipArchive(b, 96, 256<<10)
	dir := b.TempDir()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		path := filepath.Join(dir, fmt.Sprintf("export%d.zip", i))
		if err := os.WriteFile(path, archive, 0o600); err != nil {
			b.Fatal(err)
		}
		if err := extractZip(path); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkPollJobDetectionLatency(b *testing.B) {
	benchPollLatency(b, func(ctx context.Context, interval time.Duration, fetch func(context.Context) (qualtrics.Job, error)) time.Duration {
		start := time.Now()
		v, err := pollAdaptive(ctx, interval, func(ctx context.Context) (qualtrics.Job, bool, error) {
			job, err := fetch(ctx)
			return job, job.Status == qualtrics.JobComplete, err
		})
		if err != nil || v.Status != qualtrics.JobComplete {
			return -1
		}
		return time.Since(start)
	})
}

func BenchmarkPrintJSON(b *testing.B) {
	items := make([]map[string]any, 200)
	for i := range items {
		items[i] = map[string]any{
			"id":       fmt.Sprintf("QID%04d", i),
			"question": "How satisfied are you with this benchmark payload?",
			"type":     "MC",
			"position": i,
			"enabled":  true,
		}
	}
	payload := map[string]any{
		"survey_id":   "SV_benchmark",
		"survey_name": "Benchmark payload",
		"items":       items,
		"meta":        map[string]any{"count": len(items), "schema": 1},
	}
	devNull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		b.Fatal(err)
	}
	oldStdout := os.Stdout
	os.Stdout = devNull
	defer func() {
		os.Stdout = oldStdout
		_ = devNull.Close()
	}()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		printJSON(payload)
	}
}

// serialExtractZip replicates the pre-refactor sequential extraction loop.
func serialExtractZip(path string) error {
	reader, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer func() { _ = reader.Close() }()
	dir := strings.TrimSuffix(path, ".zip") + "_extracted"
	for _, f := range reader.File {
		target := filepath.Join(dir, f.Name)
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o700); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.Create(target)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(out, rc)
		_ = out.Close()
		_ = rc.Close()
		if copyErr != nil {
			return copyErr
		}
	}
	return nil
}

func BenchmarkExtractZipSerialBaseline(b *testing.B) {
	archive := benchZipArchive(b, 96, 256<<10)
	dir := b.TempDir()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		path := filepath.Join(dir, "serial.zip")
		if err := os.WriteFile(path, archive, 0o600); err != nil {
			b.Fatal(err)
		}
		if err := serialExtractZip(path); err != nil {
			b.Fatal(err)
		}
		_ = os.RemoveAll(filepath.Join(dir, "serial_extracted"))
		_ = os.Remove(path)
	}
}

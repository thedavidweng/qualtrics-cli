package cli

import (
	"archive/zip"
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"

	"github.com/thedavidweng/qualtrics-cli/internal/errors"
	"github.com/thedavidweng/qualtrics-cli/internal/output"
	"github.com/thedavidweng/qualtrics-cli/internal/qualtrics"
	"github.com/thedavidweng/qualtrics-cli/internal/safety"
)

const ioBufferSize = 64 << 10

var (
	bufferedWriterPool = sync.Pool{New: func() any { return bufio.NewWriterSize(io.Discard, ioBufferSize) }}
	zipCopyBufferPool  = sync.Pool{New: func() any { return new([ioBufferSize]byte) }}
)

func acquireBufferedWriter(w io.Writer) *bufio.Writer {
	bw, ok := bufferedWriterPool.Get().(*bufio.Writer)
	if !ok {
		bw = bufio.NewWriterSize(io.Discard, ioBufferSize)
	}
	bw.Reset(w)
	return bw
}

func releaseBufferedWriter(bw *bufio.Writer) {
	bw.Reset(io.Discard)
	bufferedWriterPool.Put(bw)
}

// copyWriter hides *os.File ReadFrom so io.CopyBuffer uses the pooled buffer.
type copyWriter struct {
	w io.Writer
}

func (w copyWriter) Write(p []byte) (int, error) {
	return w.w.Write(p)
}

var responsesCmd = &cobra.Command{
	Use:   "responses",
	Short: "Export and import survey responses",
}

var responsesExportCmd = &cobra.Command{
	Use:   "export",
	Short: "Manage response export jobs",
}

var responsesExportStartCmd = (&commandSpec{
	Use: "start <surveyId>", Short: "Start a response export job", Args: exactArgs(1),
	Flags: []flagSpec{
		strFlag("format", "", "export format: csv, json, spss, tsv", "csv"),
		boolFlag("use-labels", "use choice text instead of coded values"),
		strFlag("timezone", "", "time zone for dates", ""),
		boolFlag("compress", "request compression"),
		strArrFlag("breakout-set", "breakout set ID (repeatable)"),
		strFlag("seen-unanswered-recode", "", "recoding value for seen but unanswered questions", ""),
		boolFlag("wait", "poll until complete, then download"),
		durFlag("interval", "poll interval for --wait", 5*time.Second),
		strFlag("output", "o", "output file for --wait", ""),
		boolFlag("extract", "unzip after download"),
	},
	Run: func(cmd *cobra.Command, args []string, fv *flagValues) {
		req := qualtrics.ExportRequest{
			SurveyID:             args[0],
			Format:               fv.Str("format"),
			TimeZone:             fv.Str("timezone"),
			BreakoutSets:         fv.StrArr("breakout-set"),
			SeenUnansweredRecode: fv.Str("seen-unanswered-recode"),
		}
		if cmd.Flags().Changed("use-labels") {
			v := fv.Bool("use-labels")
			req.UseLabels = &v
		}
		if cmd.Flags().Changed("compress") {
			v := fv.Bool("compress")
			req.Compress = &v
		}
		var started qualtrics.ExportStart
		runMutation(cmd, "responses.export.start", "failed to start export", safety.TierRemoteAction,
			func() (mutation, *errors.Error) {
				return mutation{
					resourceID: args[0],
					planAfter:  req,
					do: func(ctx context.Context, client *qualtrics.Client) (any, error) {
						st, err := client.StartExport(ctx, &req)
						if err != nil {
							return nil, err
						}
						started = st
						return st, nil
					},
					human: func(data any) {
						if fullOutput {
							printJSON(data)
							return
						}
						fmt.Printf("export started: %s\n", started.ProgressID)
					},
				}, nil
			})

		if !fv.Bool("wait") || dryRun || started.ProgressID == "" {
			return
		}
		waitExport(cmd, args[0], started.ProgressID, fv.Dur("interval"), fv.Str("output"), fv.Bool("extract"))
	},
}).build()

func pollJob(cmd *cobra.Command, command, kind, progressID string, interval time.Duration, fetch func(ctx context.Context, client *qualtrics.Client) (qualtrics.Job, error), onComplete func(ctx context.Context, renderer *output.Renderer, deps CommandDeps, start time.Time, status qualtrics.Job)) {
	start := time.Now()
	renderer := output.NewRenderer(nil, nil, jsonMode, pretty)
	deps, ok := newDeps(renderer, command, start)
	if !ok {
		return
	}

	ctx := cmd.Context()
	progress := func(status qualtrics.Job) {
		if !jsonMode {
			_, _ = fmt.Fprintf(os.Stderr, "\rprogress: %.0f%% (%s)   ", status.PercentComplete, status.Status)
		}
	}
	status, err := pollAdaptive(ctx, interval, func(ctx context.Context) (qualtrics.Job, bool, error) {
		st, ferr := fetch(ctx, deps.Client)
		if ferr != nil {
			return st, false, ferr
		}
		progress(st)
		return st, st.Status != qualtrics.JobInProgress, nil
	})
	if err != nil {
		if ctx.Err() != nil {
			handleError(renderer, command, errors.New(errors.NetworkTimeout, "canceled while waiting for "+kind, errors.CatNetwork, false, ctx.Err()), start)
			return
		}
		handleError(renderer, command, wrapError(err, kind+" failed"), start)
		return
	}
	switch status.Status {
	case qualtrics.JobComplete:
		if !jsonMode {
			fmt.Fprintln(os.Stderr)
		}
		onComplete(ctx, renderer, deps, start, status)
	case qualtrics.JobFailed:
		handleError(renderer, command, errors.New(errors.APIError, fmt.Sprintf("%s %s failed", kind, progressID), errors.CatAPI, false, nil), start)
	}
}

func waitExport(cmd *cobra.Command, surveyID, progressID string, interval time.Duration, outputPath string, extract bool) {
	pollJob(cmd, "responses.export.wait", "export", progressID, interval,
		func(ctx context.Context, client *qualtrics.Client) (qualtrics.Job, error) {
			return client.GetExport(ctx, progressID)
		},
		func(ctx context.Context, renderer *output.Renderer, deps CommandDeps, start time.Time, status qualtrics.Job) {
			payload, err := downloadExportPayload(ctx, deps.Client, progressID, surveyID, outputPath, extract)
			if err != nil {
				handleError(renderer, "responses.export.download", wrapError(err, "download failed"), start)
				return
			}
			if jsonMode {
				renderer.RenderSuccess(output.NewEnvelope("responses.export.download", profile, output.SchemaVersion, requestID, payload, time.Since(start)))
				return
			}
			if fullOutput {
				printJSON(payload)
				return
			}
			fmt.Printf("wrote %v bytes to %v\n", payload["bytes"], payload["path"])
		})
}

// downloadExportToFile streams an export payload into a temporary file in
// dir, fsyncs it, and returns the byte count, temp path, and the filename
// the server reported. The caller renames the temp file into place, so a
// failed download never leaves a partial file at the final path.
func downloadExportToTemp(ctx context.Context, client *qualtrics.Client, progressID, dir string) (n int64, tmpPath, filename string, err error) {
	tmp, err := os.CreateTemp(dir, ".export-*.tmp")
	if err != nil {
		return 0, "", "", err
	}
	tmpPath = tmp.Name()
	counter := &countingWriter{w: tmp}
	writer := acquireBufferedWriter(counter)
	filename, err = client.DownloadExportToWriter(ctx, progressID, writer)
	if err == nil {
		err = writer.Flush()
	}
	releaseBufferedWriter(writer)
	if err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(tmpPath)
		return 0, "", "", err
	}
	return counter.n, tmpPath, filename, nil
}

// downloadExportToFile streams an export payload to path via a temporary
// sibling file that is fsynced and renamed into place, so a failed download
// never leaves a partial file at path.
func downloadExportToFile(ctx context.Context, client *qualtrics.Client, progressID, path string) (int64, error) {
	n, tmpPath, _, err := downloadExportToTemp(ctx, client, progressID, filepath.Dir(path))
	if err != nil {
		return 0, err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return 0, err
	}
	return n, nil
}

type countingWriter struct {
	w io.Writer
	n int64
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}

func downloadExportPayload(ctx context.Context, client *qualtrics.Client, progressID, surveyID, outputPath string, extract bool) (map[string]any, error) {
	if outputPath == "-" {
		if jsonMode {
			return nil, errors.New(errors.InvalidArguments, "cannot stream file bytes to stdout in --json mode; use -o <file>", errors.CatValidation, false, nil)
		}
		if extract {
			return nil, errors.New(errors.InvalidArguments, "cannot use --extract when streaming to stdout; use -o <file>", errors.CatValidation, false, nil)
		}
		counter := &countingWriter{w: os.Stdout}
		if _, err := client.DownloadExportToWriter(ctx, progressID, counter); err != nil {
			return nil, err
		}
		return map[string]any{
			"progress_id": progressID,
			"bytes":       counter.n,
			"path":        "-",
			"extracted":   false,
		}, nil
	}
	dir := "."
	if outputPath != "" {
		dir = filepath.Dir(outputPath)
	}
	n, tmpPath, filename, err := downloadExportToTemp(ctx, client, progressID, dir)
	if err != nil {
		return nil, err
	}
	outPath := outputPath
	if outPath == "" {
		base := strings.TrimSuffix(filename, ".zip")
		if base == "" {
			base = progressID
			if surveyID != "" && surveyID != progressID {
				base = surveyID + "_" + progressID
			}
		}
		outPath = base + ".zip"
	}
	if err := os.Rename(tmpPath, outPath); err != nil {
		_ = os.Remove(tmpPath)
		return nil, err
	}
	if extract {
		if err := extractZip(outPath); err != nil {
			return nil, err
		}
	}
	return map[string]any{
		"progress_id": progressID,
		"bytes":       n,
		"path":        outPath,
		"extracted":   extract,
	}, nil
}

func pollImport(cmd *cobra.Command, progressID string, interval time.Duration) {
	pollJob(cmd, "responses.import.wait", "import", progressID, interval,
		func(ctx context.Context, client *qualtrics.Client) (qualtrics.Job, error) {
			return client.GetImport(ctx, progressID)
		},
		func(ctx context.Context, renderer *output.Renderer, deps CommandDeps, start time.Time, status qualtrics.Job) {
			payload := map[string]any{
				"progress_id":      progressID,
				"status":           string(status.Status),
				"percent_complete": status.PercentComplete,
			}
			if jsonMode {
				renderer.RenderSuccess(output.NewEnvelope("responses.import.wait", profile, output.SchemaVersion, requestID, payload, time.Since(start)))
				return
			}
			fmt.Printf("import %s complete\n", progressID)
		})
}

var responsesExportStatusCmd = readSpec("status <progressId>", "Check an export job", 1, "responses.export.status", "failed to get export status",
	func(ctx context.Context, client *qualtrics.Client, args []string) (any, error) {
		return client.GetExport(ctx, args[0])
	}, jobStatusHuman).build()

var responsesExportDownloadCmd = (&commandSpec{
	Use: "download <progressId> -o <file.zip>", Short: "Download a completed export", Args: exactArgs(1),
	Flags: []flagSpec{
		strFlag("output", "o", "output file", ""),
		boolFlag("extract", "unzip after download"),
	},
	Run: func(cmd *cobra.Command, args []string, fv *flagValues) {
		run(cmd.Context(), "responses.export.download", "failed to download export",
			func(ctx context.Context, client *qualtrics.Client) (any, error) {
				return downloadExportPayload(ctx, client, args[0], args[0], fv.Str("output"), fv.Bool("extract"))
			},
			func(data any) {
				if fullOutput {
					printJSON(data)
					return
				}
				m, _ := data.(map[string]any)
				fmt.Printf("wrote %v bytes to %v\n", m["bytes"], m["path"])
			})
	},
}).build()

var responsesImportCmd = &cobra.Command{
	Use:   "import",
	Short: "Manage response import jobs",
}

var responsesImportStartCmd = (&commandSpec{
	Use: "start <surveyId>", Short: "Start a response import job", Args: exactArgs(1),
	Flags: []flagSpec{
		boolFlag("wait", "poll until complete"),
		durFlag("interval", "poll interval for --wait", 5*time.Second),
	},
	Run: func(cmd *cobra.Command, args []string, fv *flagValues) {
		var started qualtrics.ImportStart
		runMutation(cmd, "responses.import.start", "failed to start import", safety.TierRemoteAction,
			func() (mutation, *errors.Error) {
				return mutation{
					resourceID: args[0],
					do: func(ctx context.Context, client *qualtrics.Client) (any, error) {
						st, err := client.StartImport(ctx, args[0])
						if err != nil {
							return nil, err
						}
						started = st
						return st, nil
					},
					human: func(data any) {
						if fullOutput {
							printJSON(data)
							return
						}
						fmt.Println("import started")
					},
				}, nil
			})

		if !fv.Bool("wait") || dryRun || started.ProgressID == "" {
			return
		}
		pollImport(cmd, started.ProgressID, fv.Dur("interval"))
	},
}).build()

var responsesImportStatusCmd = readSpec("status <progressId>", "Check an import job", 1, "responses.import.status", "failed to get import status",
	func(ctx context.Context, client *qualtrics.Client, args []string) (any, error) {
		return client.GetImport(ctx, args[0])
	}, jobStatusHuman).build()

func jobStatusHuman(data any) {
	if fullOutput {
		printJSON(data)
		return
	}
	s, _ := data.(qualtrics.Job)
	fmt.Printf("status: %s (%.0f%% complete)\n", s.Status, s.PercentComplete)
}

// uploadImportFromFile streams the payload file into the import job without
// buffering it in memory.
func uploadImportFromFile(ctx context.Context, client *qualtrics.Client, progressID, path string) error {
	if path == "-" {
		return client.UploadImportFromReader(ctx, progressID, os.Stdin, "stdin.csv")
	}
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("read payload %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()
	return client.UploadImportFromReader(ctx, progressID, f, filepath.Base(path))
}

var responsesImportUploadCmd = (&commandSpec{
	Use: "upload <progressId> -f <responses.csv>", Short: "Upload a response file for an import job", Args: exactArgs(1),
	Flags: []flagSpec{strFlag("file", "f", "response file to upload", "")},
	Run: func(cmd *cobra.Command, args []string, fv *flagValues) {
		runMutation(cmd, "responses.import.upload", "failed to upload responses", safety.TierRemoteAction,
			func() (mutation, *errors.Error) {
				if fv.Str("file") == "" {
					return mutation{}, errors.New(errors.InvalidArguments, "-f <file> is required", errors.CatValidation, false, nil)
				}
				file := fv.Str("file")
				return mutation{
					resourceID: args[0],
					do: func(ctx context.Context, client *qualtrics.Client) (any, error) {
						return nil, uploadImportFromFile(ctx, client, args[0], file)
					},
					human: func(data any) { fmt.Println("uploaded") },
				}, nil
			})
	},
}).build()

func extractZip(path string) error {
	reader, err := zip.OpenReader(path)
	if err != nil {
		return fmt.Errorf("open zip: %w", err)
	}
	defer func() { _ = reader.Close() }()
	dir := strings.TrimSuffix(path, ".zip") + "_extracted"

	type fileEntry struct {
		f      *zip.File
		target string
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	seenDirs := map[string]struct{}{dir: {}}
	rememberDir := func(path string) {
		for path != dir {
			if _, ok := seenDirs[path]; ok {
				return
			}
			seenDirs[path] = struct{}{}
			parent := filepath.Dir(path)
			if parent == path {
				return
			}
			path = parent
		}
	}
	mkdir := func(path string) error {
		if _, ok := seenDirs[path]; ok {
			return nil
		}
		if err := os.MkdirAll(path, 0o700); err != nil {
			return err
		}
		rememberDir(path)
		return nil
	}

	files := make([]fileEntry, 0, len(reader.File))
	for _, f := range reader.File {
		target := filepath.Join(dir, f.Name)
		if !strings.HasPrefix(target, filepath.Clean(dir)+string(filepath.Separator)) {
			return fmt.Errorf("zip entry escapes output dir: %s", f.Name)
		}
		if f.FileInfo().IsDir() {
			if err := mkdir(target); err != nil {
				return err
			}
			continue
		}
		if err := mkdir(filepath.Dir(target)); err != nil {
			return err
		}
		files = append(files, fileEntry{f, target})
	}

	if len(files) <= 1 {
		for _, fe := range files {
			if err := extractZipEntry(fe.f, fe.target); err != nil {
				return err
			}
		}
		return nil
	}
	workers := min(max(runtime.GOMAXPROCS(0), 1), len(files), 8)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var firstErr error
	jobs := make(chan fileEntry)
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				if err := extractZipEntry(job.f, job.target); err != nil {
					mu.Lock()
					if firstErr == nil {
						firstErr = err
					}
					mu.Unlock()
				}
			}
		}()
	}
	for _, fe := range files {
		jobs <- fe
	}
	close(jobs)
	wg.Wait()
	return firstErr
}

// extractZipEntry streams one entry into a temporary file next to target and
// renames it into place only after the copy (and the zip CRC check at EOF)
// succeeds, so a corrupt entry never truncates an earlier extraction.
func extractZipEntry(f *zip.File, target string) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer func() { _ = rc.Close() }()
	tmp, err := os.CreateTemp(filepath.Dir(target), "."+filepath.Base(target)+".*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	buf, ok := zipCopyBufferPool.Get().(*[ioBufferSize]byte)
	if !ok {
		buf = new([ioBufferSize]byte)
	}
	_, copyErr := io.CopyBuffer(copyWriter{tmp}, rc, buf[:])
	zipCopyBufferPool.Put(buf)
	closeErr := tmp.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(tmpPath)
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	}
	if err := os.Rename(tmpPath, target); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

func init() {
	responsesCmd.AddCommand(responsesExportCmd)
	responsesCmd.AddCommand(responsesImportCmd)

	responsesExportCmd.AddCommand(responsesExportStartCmd)
	responsesExportCmd.AddCommand(responsesExportStatusCmd)
	responsesExportCmd.AddCommand(responsesExportDownloadCmd)

	responsesImportCmd.AddCommand(responsesImportStartCmd)
	responsesImportCmd.AddCommand(responsesImportStatusCmd)
	responsesImportCmd.AddCommand(responsesImportUploadCmd)
}

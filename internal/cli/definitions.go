package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/thedavidweng/qualtrics-cli/internal/errors"
	"github.com/thedavidweng/qualtrics-cli/internal/qualtrics"
)

var definitionsCmd = &cobra.Command{
	Use:   "definitions",
	Short: "Read and edit survey definitions",
}

func encodeJSON(w io.Writer, v any) (int64, error) {
	counter := &countingWriter{w: w}
	bw := acquireBufferedWriter(counter)
	enc := json.NewEncoder(bw)
	enc.SetIndent("", "  ")
	err := enc.Encode(v)
	if err == nil {
		err = bw.Flush()
	}
	releaseBufferedWriter(bw)
	return counter.n, err
}

// prepareTargetOverwrite keeps atomic rename close to direct-write behavior.
func prepareTargetOverwrite(tmpPath, path string) error {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return nil
	}
	file, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Chmod(tmpPath, info.Mode().Perm())
}

func writeJSONAtomic(path string, v any) (int64, error) {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return 0, err
	}
	tmpPath := tmp.Name()
	n, writeErr := encodeJSON(tmp, v)
	closeErr := tmp.Close()
	if writeErr != nil || closeErr != nil {
		_ = os.Remove(tmpPath)
		if writeErr != nil {
			return 0, writeErr
		}
		return 0, closeErr
	}
	if err := prepareTargetOverwrite(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return 0, err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return 0, err
	}
	return n, nil
}

func writeJSON(path string, v any) (int64, error) {
	if path == "" || path == "-" {
		if jsonMode {
			return 0, errors.New(errors.InvalidArguments, "cannot stream file bytes to stdout in --json mode; use -o <file>", errors.CatValidation, false, nil)
		}
		return encodeJSON(os.Stdout, v)
	}
	return writeJSONAtomic(path, v)
}

func printJSON(v any) {
	if _, err := encodeJSON(os.Stdout, v); err != nil {
		fmt.Println(v)
	}
}

func init() {
	mountSpecs(definitionsCmd,
		readSpec("show <surveyId>", "Show a survey definition summary", 1, "definitions.show", "failed to get definition",
			func(ctx context.Context, c *qualtrics.Client, args []string) (any, error) {
				def, err := c.GetDefinition(ctx, args[0])
				if err != nil {
					return nil, err
				}
				if fullOutput {
					return def, nil
				}
				return def.Summary(), nil
			},
			func(data any) {
				if def, ok := data.(qualtrics.Definition); ok {
					printJSON(def)
					return
				}
				m, _ := data.(map[string]any)
				fmt.Printf("survey: %v (%v)\n", m["survey_name"], m["survey_id"])
				fmt.Printf("blocks: %v  questions: %v\n\n", m["blocks"], m["questions"])
				blocks, _ := m["per_block"].([]map[string]any)
				fmt.Printf("%-20s %-30s %s\n", "BLOCK", "DESCRIPTION", "QUESTIONS")
				for _, b := range blocks {
					fmt.Printf("%-20v %-30v %v\n", b["id"], b["description"], b["questions"])
				}
			}),
		&commandSpec{
			Use: "export <surveyId> -o <file>", Short: "Write the full survey definition JSON to a file", Args: exactArgs(1),
			Flags: []flagSpec{strFlag("output", "o", "output file", "")},
			Run: func(cmd *cobra.Command, args []string, fv *flagValues) {
				outPath := fv.Str("output")
				run(cmd.Context(), "definitions.export", "failed to export definition",
					func(ctx context.Context, client *qualtrics.Client) (any, error) {
						def, err := client.GetDefinition(ctx, args[0])
						if err != nil {
							return nil, err
						}
						n, err := writeJSON(outPath, def)
						if err != nil {
							return nil, err
						}
						return map[string]any{
							"survey_id": args[0],
							"bytes":     n,
							"path":      outPath,
						}, nil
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
		},
		payloadMutationSpec("import -f <file>", "Create a new survey from a definition JSON file", "definition", 0, "definitions.import", "failed to import definition",
			nil,
			func(ctx context.Context, c *qualtrics.Client, args []string, payload []byte) (any, error) {
				return c.CreateFromDefinition(ctx, payload)
			},
			func(args []string) string { return "survey imported" }),
		qsfGroupSpec(),
		questionsSpecs(),
		blocksSpecs(),
		groupSpec("flow", "Show or replace the survey flow",
			jsonReadSpec("show <surveyId>", "Show the survey flow", 1, "definitions.flow.show", "failed to get flow",
				func(ctx context.Context, c *qualtrics.Client, args []string) (any, error) {
					return c.GetFlow(ctx, args[0])
				}),
			payloadMutationSpec("update <surveyId> -f <flow.json>", "Replace the survey flow", "flow", 1, "definitions.flow.update", "failed to update flow",
				func(args []string) string { return args[0] },
				func(ctx context.Context, c *qualtrics.Client, args []string, payload []byte) (any, error) {
					return nil, c.UpdateFlow(ctx, args[0], payload)
				},
				func(args []string) string { return "flow updated" }),
		),
		groupSpec("options", "Show or replace survey options",
			jsonReadSpec("show <surveyId>", "Show survey options", 1, "definitions.options.show", "failed to get options",
				func(ctx context.Context, c *qualtrics.Client, args []string) (any, error) {
					return c.GetOptions(ctx, args[0])
				}),
			payloadMutationSpec("update <surveyId> -f <options.json>", "Replace survey options", "options", 1, "definitions.options.update", "failed to update options",
				func(args []string) string { return args[0] },
				func(ctx context.Context, c *qualtrics.Client, args []string, payload []byte) (any, error) {
					return nil, c.UpdateOptions(ctx, args[0], payload)
				},
				func(args []string) string { return "options updated" }),
		),
	)
}

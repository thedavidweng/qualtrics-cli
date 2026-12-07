package cli

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/thedavidweng/qualtrics-cli/internal/errors"
	"github.com/thedavidweng/qualtrics-cli/internal/qualtrics"
	"github.com/thedavidweng/qualtrics-cli/internal/safety"
)

var (
	defPayloadFile string
	defBlockID     string
	defDescription string
	defExportPath  string
)

var definitionsCmd = &cobra.Command{
	Use:   "definitions",
	Short: "Read and edit survey definitions",
}

var definitionsShowCmd = &cobra.Command{
	Use:   "show <surveyId>",
	Short: "Show a survey definition summary",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		run(cmd.Context(), "definitions.show", "failed to get definition",
			func(ctx context.Context, client *qualtrics.Client) (any, error) {
				def, err := client.GetDefinition(ctx, args[0])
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
			})
	},
}

var definitionsExportCmd = &cobra.Command{
	Use:   "export <surveyId> -o <file>",
	Short: "Write the full survey definition JSON to a file",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		run(cmd.Context(), "definitions.export", "failed to export definition",
			func(ctx context.Context, client *qualtrics.Client) (any, error) {
				def, err := client.GetDefinition(ctx, args[0])
				if err != nil {
					return nil, err
				}
				data, err := json.MarshalIndent(def, "", "  ")
				if err != nil {
					return nil, err
				}
				return map[string]any{
					"survey_id": args[0],
					"bytes":     len(data),
					"path":      defExportPath,
				}, writeFile(defExportPath, data)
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
}

var definitionsImportCmd = &cobra.Command{
	Use:   "import -f <file>",
	Short: "Create a new survey from a definition JSON file",
	Run: func(cmd *cobra.Command, args []string) {
		runMutation(cmd, "definitions.import", "failed to import definition", safety.TierMutation,
			func() (mutation, *errors.Error) {
				payload, verr := requireJSONPayload(defPayloadFile)
				if verr != nil {
					return mutation{}, verr
				}
				return mutation{
					resourceID: "",
					planAfter:  json.RawMessage(payload),
					do: func(ctx context.Context, client *qualtrics.Client) (any, error) {
						return client.CreateFromDefinition(ctx, payload)
					},
					human: func(data any) {
						if fullOutput {
							printJSON(data)
							return
						}
						fmt.Println("survey imported")
					},
				}, nil
			})
	},
}

var flowCmd = &cobra.Command{
	Use:   "flow",
	Short: "Show or replace the survey flow",
}

var flowShowCmd = &cobra.Command{
	Use:   "show <surveyId>",
	Short: "Show the survey flow",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		run(cmd.Context(), "definitions.flow.show", "failed to get flow",
			func(ctx context.Context, client *qualtrics.Client) (any, error) {
				return client.GetFlow(ctx, args[0])
			},
			func(data any) { printJSON(data) })
	},
}

var flowUpdateCmd = &cobra.Command{
	Use:   "update <surveyId> -f <flow.json>",
	Short: "Replace the survey flow",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		runMutation(cmd, "definitions.flow.update", "failed to update flow", safety.TierMutation,
			func() (mutation, *errors.Error) {
				payload, verr := requireJSONPayload(defPayloadFile)
				if verr != nil {
					return mutation{}, verr
				}
				return mutation{
					resourceID: args[0],
					planAfter:  json.RawMessage(payload),
					do: func(ctx context.Context, client *qualtrics.Client) (any, error) {
						return nil, client.UpdateFlow(ctx, args[0], payload)
					},
					human: func(data any) { fmt.Println("flow updated") },
				}, nil
			})
	},
}

var optionsCmd = &cobra.Command{
	Use:   "options",
	Short: "Show or replace survey options",
}

var optionsShowCmd = &cobra.Command{
	Use:   "show <surveyId>",
	Short: "Show survey options",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		run(cmd.Context(), "definitions.options.show", "failed to get options",
			func(ctx context.Context, client *qualtrics.Client) (any, error) {
				return client.GetOptions(ctx, args[0])
			},
			func(data any) { printJSON(data) })
	},
}

var optionsUpdateCmd = &cobra.Command{
	Use:   "update <surveyId> -f <options.json>",
	Short: "Replace survey options",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		runMutation(cmd, "definitions.options.update", "failed to update options", safety.TierMutation,
			func() (mutation, *errors.Error) {
				payload, verr := requireJSONPayload(defPayloadFile)
				if verr != nil {
					return mutation{}, verr
				}
				return mutation{
					resourceID: args[0],
					planAfter:  json.RawMessage(payload),
					do: func(ctx context.Context, client *qualtrics.Client) (any, error) {
						return nil, client.UpdateOptions(ctx, args[0], payload)
					},
					human: func(data any) { fmt.Println("options updated") },
				}, nil
			})
	},
}

func printJSON(v any) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fmt.Println(v)
		return
	}
	fmt.Println(string(data))
}

func init() {
	definitionsCmd.AddCommand(definitionsShowCmd)
	definitionsCmd.AddCommand(definitionsExportCmd)
	definitionsCmd.AddCommand(definitionsImportCmd)
	definitionsCmd.AddCommand(definitionsBuildCmd)
	definitionsCmd.AddCommand(qsfCmd)
	definitionsCmd.AddCommand(questionsCmd)
	definitionsCmd.AddCommand(blocksCmd)
	definitionsCmd.AddCommand(flowCmd)
	definitionsCmd.AddCommand(optionsCmd)

	qsfCmd.AddCommand(qsfSummaryCmd)
	qsfCmd.AddCommand(qsfConvertCmd)

	definitionsBuildCmd.Flags().StringVarP(&qsfOutputPath, "output", "o", "", "output .qsf file")
	qsfConvertCmd.Flags().StringVarP(&qsfOutputPath, "output", "o", "", "output definition .json file")

	questionsCmd.AddCommand(questionsListCmd)
	questionsCmd.AddCommand(questionsShowCmd)
	questionsCmd.AddCommand(questionsCreateCmd)
	questionsCmd.AddCommand(questionsUpdateCmd)
	questionsCmd.AddCommand(questionsDeleteCmd)

	blocksCmd.AddCommand(blocksListCmd)
	blocksCmd.AddCommand(blocksShowCmd)
	blocksCmd.AddCommand(blocksCreateCmd)
	blocksCmd.AddCommand(blocksUpdateCmd)
	blocksCmd.AddCommand(blocksDeleteCmd)

	flowCmd.AddCommand(flowShowCmd)
	flowCmd.AddCommand(flowUpdateCmd)

	optionsCmd.AddCommand(optionsShowCmd)
	optionsCmd.AddCommand(optionsUpdateCmd)

	definitionsExportCmd.Flags().StringVarP(&defExportPath, "output", "o", "", "output file")
	definitionsImportCmd.Flags().StringVarP(&defPayloadFile, "file", "f", "", "definition JSON file (- for stdin)")
	questionsCreateCmd.Flags().StringVarP(&defPayloadFile, "file", "f", "", "question JSON file (- for stdin)")
	questionsCreateCmd.Flags().StringVar(&defBlockID, "block-id", "", "target block ID")
	questionsUpdateCmd.Flags().StringVarP(&defPayloadFile, "file", "f", "", "question JSON file (- for stdin)")
	blocksCreateCmd.Flags().StringVar(&defDescription, "description", "", "block description")
	blocksUpdateCmd.Flags().StringVarP(&defPayloadFile, "file", "f", "", "block JSON file (- for stdin)")
	flowUpdateCmd.Flags().StringVarP(&defPayloadFile, "file", "f", "", "flow JSON file (- for stdin)")
	optionsUpdateCmd.Flags().StringVarP(&defPayloadFile, "file", "f", "", "options JSON file (- for stdin)")
}

package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/thedavidweng/qualtrics-cli/internal/errors"
	"github.com/thedavidweng/qualtrics-cli/internal/qsf"
)

var qsfOutputPath string

var definitionsBuildCmd = &cobra.Command{
	Use:   "build <spec.md> [-o output.qsf]",
	Short: "Compile a Markdown survey spec to Qualtrics Survey Format (QSF)",
	Long: `Compile a plain-text markdown survey specification into a .qsf file
ready to import into Qualtrics via Create Project → Import a QSF File.
No API access required.`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		runLocal("definitions.build", func() (any, *errors.Error) {
			content, err := os.ReadFile(args[0])
			if err != nil {
				return nil, errors.New(errors.InvalidArguments, err.Error(), errors.CatValidation, false, err)
			}
			spec, err := qsf.ParseSurvey(string(content))
			if err != nil {
				return nil, errors.New(errors.InvalidArguments, err.Error(), errors.CatValidation, false, err)
			}
			data, err := qsf.BuildQSF(spec)
			if err != nil {
				return nil, errors.New(errors.InvalidArguments, err.Error(), errors.CatValidation, false, err)
			}
			for _, w := range spec.Warnings {
				_, _ = fmt.Fprintln(os.Stderr, "Warning:", w)
			}
			outPath := qsfOutputPath
			if outPath == "" {
				base := strings.TrimSuffix(args[0], ".md")
				outPath = base + ".qsf"
			}
			jsonBytes, err := json.MarshalIndent(data, "", "  ")
			if err != nil {
				return nil, errors.New(errors.InternalError, err.Error(), errors.CatInternal, false, err)
			}
			if err := os.WriteFile(outPath, jsonBytes, 0o600); err != nil {
				return nil, errors.New(errors.InternalError, err.Error(), errors.CatInternal, false, err)
			}
			totalQ := 0
			for _, b := range spec.Blocks {
				for _, q := range b.Questions {
					if !q.IsPageBreak {
						totalQ++
					}
				}
			}
			return map[string]any{
				"output":    outPath,
				"title":     spec.Title,
				"language":  spec.Language,
				"blocks":    len(spec.Blocks),
				"questions": totalQ,
			}, nil
		}, func(data any) {
			if fullOutput {
				printJSON(data)
				return
			}
			m, _ := data.(map[string]any)
			fmt.Printf("Compiled %s\n", m["output"])
			fmt.Printf("  Title:     %s\n", m["title"])
			fmt.Printf("  Language:  %s\n", m["language"])
			fmt.Printf("  Blocks:    %v\n", m["blocks"])
			fmt.Printf("  Questions: %v\n", m["questions"])
			fmt.Println("\nImport into Qualtrics: Create Project → Import a QSF File")
		})
	},
}

var qsfCmd = &cobra.Command{
	Use:   "qsf",
	Short: "Work with Qualtrics Survey Format (QSF) files offline",
}

var qsfSummaryCmd = &cobra.Command{
	Use:   "summary <file.qsf>",
	Short: "Display structural summary of a QSF file",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		runLocal("definitions.qsf.summary", func() (any, *errors.Error) {
			data, err := os.ReadFile(args[0])
			if err != nil {
				return nil, errors.New(errors.InvalidArguments, err.Error(), errors.CatValidation, false, err)
			}
			summary, err := qsf.SummarizeQSF(data)
			if err != nil {
				return nil, errors.New(errors.InvalidArguments, err.Error(), errors.CatValidation, false, err)
			}
			return summary, nil
		}, func(data any) {
			if fullOutput {
				printJSON(data)
				return
			}
			s, _ := data.(*qsf.SummaryInfo)
			fmt.Printf("survey:    %s (%s)\n", s.SurveyName, s.SurveyID)
			fmt.Printf("language:  %s\n", s.Language)
			fmt.Printf("blocks:    %d\n", s.BlockCount)
			fmt.Printf("questions: %d\n\n", s.TotalQCount)
			fmt.Printf("%-20s %-12s %-10s %s\n", "BLOCK_ID", "TYPE", "QUESTIONS", "DESCRIPTION")
			for _, b := range s.Blocks {
				fmt.Printf("%-20s %-12s %-10d %s\n", b.ID, b.Type, b.Questions, b.Description)
			}
		})
	},
}

var qsfConvertCmd = &cobra.Command{
	Use:   "convert <file.qsf> [-o output.json]",
	Short: "Convert a QSF file into a survey definition JSON",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		runLocal("definitions.qsf.convert", func() (any, *errors.Error) {
			data, err := os.ReadFile(args[0])
			if err != nil {
				return nil, errors.New(errors.InvalidArguments, err.Error(), errors.CatValidation, false, err)
			}
			defBytes, err := qsf.ConvertQSFToDefinition(data)
			if err != nil {
				return nil, errors.New(errors.InvalidArguments, err.Error(), errors.CatValidation, false, err)
			}
			outPath := qsfOutputPath
			if outPath == "" {
				base := strings.TrimSuffix(args[0], ".qsf")
				outPath = base + "_def.json"
			}
			if err := os.WriteFile(outPath, defBytes, 0o600); err != nil {
				return nil, errors.New(errors.InternalError, err.Error(), errors.CatInternal, false, err)
			}
			return map[string]any{
				"output": outPath,
				"bytes":  len(defBytes),
			}, nil
		}, func(data any) {
			if fullOutput {
				printJSON(data)
				return
			}
			m, _ := data.(map[string]any)
			fmt.Printf("Converted %s (%v bytes)\n", m["output"], m["bytes"])
		})
	},
}

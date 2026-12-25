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

func questionsSpecs() *commandSpec {
	return groupSpec("questions", "Manage questions in a survey definition",
		readSpec("list <surveyId>", "List questions", 1, "definitions.questions.list", "failed to list questions",
			func(ctx context.Context, c *qualtrics.Client, args []string) (any, error) {
				return c.ListQuestions(ctx, args[0])
			},
			func(data any) {
				if fullOutput {
					printJSON(data)
					return
				}
				questions, _ := data.([]qualtrics.Question)
				fmt.Printf("%-12s %-14s %-18s %s\n", "QID", "TYPE", "SELECTOR", "TEXT")
				for i := range questions {
					fmt.Printf("%-12s %-14s %-18s %s\n", questions[i].QuestionID, questions[i].QuestionType, questions[i].Selector, truncate(questions[i].QuestionText, 50))
				}
				fmt.Printf("\n%d questions\n", len(questions))
			}),
		jsonReadSpec("show <surveyId> <questionId>", "Show one question", 2, "definitions.questions.show", "failed to get question",
			func(ctx context.Context, c *qualtrics.Client, args []string) (any, error) {
				return c.GetQuestion(ctx, args[0], args[1])
			}),
		&commandSpec{
			Use: "create <surveyId> -f <question.json>", Short: "Create a question from a Qualtrics question JSON payload", Args: exactArgs(1),
			Flags: []flagSpec{payloadFileFlag("question"), strFlag("block-id", "", "target block ID", "")},
			Run: func(cmd *cobra.Command, args []string, fv *flagValues) {
				runMutation(cmd, "definitions.questions.create", "failed to create question", safety.TierMutation,
					func() (mutation, *errors.Error) {
						payload, verr := requireJSONPayload(fv.Str("file"))
						if verr != nil {
							return mutation{}, verr
						}
						blockID := fv.Str("block-id")
						return mutation{
							resourceID: args[0],
							planAfter:  json.RawMessage(payload),
							do: func(ctx context.Context, client *qualtrics.Client) (any, error) {
								return client.CreateQuestion(ctx, args[0], blockID, payload)
							},
							human: mutationHuman(func(args []string) string { return "question created" }, args),
						}, nil
					})
			},
		},
		payloadMutationSpec("update <surveyId> <questionId> -f <question.json>", "Replace a question", "question", 2, "definitions.questions.update", "failed to update question",
			func(args []string) string { return args[1] },
			func(ctx context.Context, c *qualtrics.Client, args []string, payload []byte) (any, error) {
				return nil, c.UpdateQuestion(ctx, args[0], args[1], payload)
			},
			func(args []string) string { return fmt.Sprintf("updated %s", args[1]) }),
		deleteSpec("delete <surveyId> <questionId>", "Delete a question", 2, "definitions.questions.delete", "failed to delete question", 1,
			func(ctx context.Context, c *qualtrics.Client, args []string) error {
				return c.DeleteQuestion(ctx, args[0], args[1])
			}, "deleted"),
	)
}

func blocksSpecs() *commandSpec {
	return groupSpec("blocks", "Manage blocks in a survey definition",
		readSpec("list <surveyId>", "List blocks (extracted from the definition)", 1, "definitions.blocks.list", "failed to list blocks",
			func(ctx context.Context, c *qualtrics.Client, args []string) (any, error) {
				def, err := c.GetDefinition(ctx, args[0])
				if err != nil {
					return nil, err
				}
				return def.BlockList(), nil
			},
			func(data any) {
				if fullOutput {
					printJSON(data)
					return
				}
				blocks, _ := data.([]qualtrics.Block)
				fmt.Printf("%-20s %-12s %-10s %s\n", "BLOCK", "TYPE", "QUESTIONS", "DESCRIPTION")
				for _, b := range blocks {
					n := 0
					for _, el := range b.BlockElements {
						if el.Type == "Question" {
							n++
						}
					}
					fmt.Printf("%-20s %-12s %-10d %s\n", b.ID, b.Type, n, b.Description)
				}
				fmt.Printf("\n%d blocks\n", len(blocks))
			}),
		jsonReadSpec("show <surveyId> <blockId>", "Show one block", 2, "definitions.blocks.show", "failed to get block",
			func(ctx context.Context, c *qualtrics.Client, args []string) (any, error) {
				return c.GetBlock(ctx, args[0], args[1])
			}),
		&commandSpec{
			Use: "create <surveyId>", Short: "Create a standard block", Args: exactArgs(1),
			Flags: []flagSpec{strFlag("description", "", "block description", "")},
			Run: func(cmd *cobra.Command, args []string, fv *flagValues) {
				runMutation(cmd, "definitions.blocks.create", "failed to create block", safety.TierMutation,
					func() (mutation, *errors.Error) {
						desc := fv.Str("description")
						return mutation{
							resourceID: args[0],
							planAfter:  qualtrics.CreateBlockRequest{Description: desc, Type: "Standard"},
							do: func(ctx context.Context, client *qualtrics.Client) (any, error) {
								return client.CreateBlock(ctx, args[0], desc)
							},
							human: mutationHuman(func(args []string) string { return "block created" }, args),
						}, nil
					})
			},
		},
		payloadMutationSpec("update <surveyId> <blockId> -f <block.json>", "Replace a block", "block", 2, "definitions.blocks.update", "failed to update block",
			func(args []string) string { return args[1] },
			func(ctx context.Context, c *qualtrics.Client, args []string, payload []byte) (any, error) {
				return nil, c.UpdateBlock(ctx, args[0], args[1], payload)
			},
			func(args []string) string { return fmt.Sprintf("updated %s", args[1]) }),
		deleteSpec("delete <surveyId> <blockId>", "Delete a block", 2, "definitions.blocks.delete", "failed to delete block", 1,
			func(ctx context.Context, c *qualtrics.Client, args []string) error {
				return c.DeleteBlock(ctx, args[0], args[1])
			}, "deleted"),
	)
}

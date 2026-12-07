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

var questionsCmd = &cobra.Command{
	Use:   "questions",
	Short: "Manage questions in a survey definition",
}

var questionsListCmd = &cobra.Command{
	Use:   "list <surveyId>",
	Short: "List questions",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		run(cmd.Context(), "definitions.questions.list", "failed to list questions",
			func(ctx context.Context, client *qualtrics.Client) (any, error) {
				return client.ListQuestions(ctx, args[0])
			},
			func(data any) {
				if fullOutput {
					printJSON(data)
					return
				}
				questions, _ := data.([]qualtrics.Question)
				fmt.Printf("%-12s %-14s %-18s %s\n", "QID", "TYPE", "SELECTOR", "TEXT")
				for _, q := range questions {
					fmt.Printf("%-12s %-14s %-18s %s\n", q.QuestionID, q.QuestionType, q.Selector, truncate(q.QuestionText, 50))
				}
				fmt.Printf("\n%d questions\n", len(questions))
			})
	},
}

var questionsShowCmd = &cobra.Command{
	Use:   "show <surveyId> <questionId>",
	Short: "Show one question",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		run(cmd.Context(), "definitions.questions.show", "failed to get question",
			func(ctx context.Context, client *qualtrics.Client) (any, error) {
				return client.GetQuestion(ctx, args[0], args[1])
			},
			func(data any) {
				q, _ := data.(qualtrics.Question)
				printJSON(q)
			})
	},
}

var questionsCreateCmd = &cobra.Command{
	Use:   "create <surveyId> -f <question.json>",
	Short: "Create a question from a Qualtrics question JSON payload",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		runMutation(cmd, "definitions.questions.create", "failed to create question", safety.TierMutation,
			func() (mutation, *errors.Error) {
				payload, verr := requireJSONPayload(defPayloadFile)
				if verr != nil {
					return mutation{}, verr
				}
				return mutation{
					resourceID: args[0],
					planAfter:  json.RawMessage(payload),
					do: func(ctx context.Context, client *qualtrics.Client) (any, error) {
						return client.CreateQuestion(ctx, args[0], defBlockID, payload)
					},
					human: func(data any) {
						if fullOutput {
							printJSON(data)
							return
						}
						fmt.Println("question created")
					},
				}, nil
			})
	},
}

var questionsUpdateCmd = &cobra.Command{
	Use:   "update <surveyId> <questionId> -f <question.json>",
	Short: "Replace a question",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		runMutation(cmd, "definitions.questions.update", "failed to update question", safety.TierMutation,
			func() (mutation, *errors.Error) {
				payload, verr := requireJSONPayload(defPayloadFile)
				if verr != nil {
					return mutation{}, verr
				}
				return mutation{
					resourceID: args[1],
					planAfter:  json.RawMessage(payload),
					do: func(ctx context.Context, client *qualtrics.Client) (any, error) {
						return nil, client.UpdateQuestion(ctx, args[0], args[1], payload)
					},
					human: func(data any) { fmt.Printf("updated %s\n", args[1]) },
				}, nil
			})
	},
}

var questionsDeleteCmd = &cobra.Command{
	Use:   "delete <surveyId> <questionId>",
	Short: "Delete a question",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		runMutation(cmd, "definitions.questions.delete", "failed to delete question", safety.TierDestructive,
			func() (mutation, *errors.Error) {
				return mutation{
					resourceID: args[1],
					do: func(ctx context.Context, client *qualtrics.Client) (any, error) {
						return nil, client.DeleteQuestion(ctx, args[0], args[1])
					},
					human: func(data any) { fmt.Printf("deleted %s\n", args[1]) },
				}, nil
			})
	},
}

var blocksCmd = &cobra.Command{
	Use:   "blocks",
	Short: "Manage blocks in a survey definition",
}

var blocksListCmd = &cobra.Command{
	Use:   "list <surveyId>",
	Short: "List blocks (extracted from the definition)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		run(cmd.Context(), "definitions.blocks.list", "failed to list blocks",
			func(ctx context.Context, client *qualtrics.Client) (any, error) {
				def, err := client.GetDefinition(ctx, args[0])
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
			})
	},
}

var blocksShowCmd = &cobra.Command{
	Use:   "show <surveyId> <blockId>",
	Short: "Show one block",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		run(cmd.Context(), "definitions.blocks.show", "failed to get block",
			func(ctx context.Context, client *qualtrics.Client) (any, error) {
				return client.GetBlock(ctx, args[0], args[1])
			},
			func(data any) {
				b, _ := data.(qualtrics.Block)
				printJSON(b)
			})
	},
}

var blocksCreateCmd = &cobra.Command{
	Use:   "create <surveyId>",
	Short: "Create a standard block",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		runMutation(cmd, "definitions.blocks.create", "failed to create block", safety.TierMutation,
			func() (mutation, *errors.Error) {
				return mutation{
					resourceID: args[0],
					planAfter:  qualtrics.CreateBlockRequest{Description: defDescription, Type: "Standard"},
					do: func(ctx context.Context, client *qualtrics.Client) (any, error) {
						return client.CreateBlock(ctx, args[0], defDescription)
					},
					human: func(data any) {
						if fullOutput {
							printJSON(data)
							return
						}
						fmt.Println("block created")
					},
				}, nil
			})
	},
}

var blocksUpdateCmd = &cobra.Command{
	Use:   "update <surveyId> <blockId> -f <block.json>",
	Short: "Replace a block",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		runMutation(cmd, "definitions.blocks.update", "failed to update block", safety.TierMutation,
			func() (mutation, *errors.Error) {
				payload, verr := requireJSONPayload(defPayloadFile)
				if verr != nil {
					return mutation{}, verr
				}
				return mutation{
					resourceID: args[1],
					planAfter:  json.RawMessage(payload),
					do: func(ctx context.Context, client *qualtrics.Client) (any, error) {
						return nil, client.UpdateBlock(ctx, args[0], args[1], payload)
					},
					human: func(data any) { fmt.Printf("updated %s\n", args[1]) },
				}, nil
			})
	},
}

var blocksDeleteCmd = &cobra.Command{
	Use:   "delete <surveyId> <blockId>",
	Short: "Delete a block",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		runMutation(cmd, "definitions.blocks.delete", "failed to delete block", safety.TierDestructive,
			func() (mutation, *errors.Error) {
				return mutation{
					resourceID: args[1],
					do: func(ctx context.Context, client *qualtrics.Client) (any, error) {
						return nil, client.DeleteBlock(ctx, args[0], args[1])
					},
					human: func(data any) { fmt.Printf("deleted %s\n", args[1]) },
				}, nil
			})
	},
}

package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/thedavidweng/qualtrics-cli/internal/errors"
	"github.com/thedavidweng/qualtrics-cli/internal/qualtrics"
	"github.com/thedavidweng/qualtrics-cli/internal/safety"
)

var surveysCmd = &cobra.Command{
	Use:   "surveys",
	Short: "List, inspect, create, and delete surveys",
}

func init() {
	mountSpecs(surveysCmd,
		listSpec("list", "List surveys", 0, "surveys.list", "failed to list surveys",
			func(ctx context.Context, c *qualtrics.Client, args []string, opts qualtrics.ListOptions) (qualtrics.Page[qualtrics.Survey], error) {
				return c.ListSurveys(ctx, opts)
			},
			fmt.Sprintf("%-20s %-40s %s", "ID", "NAME", "CREATED"),
			func(s qualtrics.Survey) string {
				return fmt.Sprintf("%-20s %-40s %s", s.SurveyID, truncate(s.SurveyName, 40), s.CreationDate)
			},
			"surveys"),
		readSpec("show <surveyId>", "Show one survey", 1, "surveys.show", "failed to get survey",
			func(ctx context.Context, c *qualtrics.Client, args []string) (any, error) {
				return c.GetSurvey(ctx, args[0])
			},
			func(data any) {
				if fullOutput {
					printJSON(data)
					return
				}
				s, _ := data.(qualtrics.Survey)
				fmt.Printf("id:       %s\n", s.SurveyID)
				fmt.Printf("name:     %s\n", s.SurveyName)
				fmt.Printf("status:   %s\n", s.SurveyStatus)
				fmt.Printf("owner:    %s\n", s.OwnerID)
				fmt.Printf("created:  %s\n", s.CreationDate)
				fmt.Printf("modified: %s\n", s.LastModified)
				fmt.Printf("edit:     https://%s.qualtrics.com/survey-builder/%s/edit\n", currentDatacenter(), s.SurveyID)
				fmt.Printf("preview:  https://%s.qualtrics.com/jfe/preview/%s\n", currentDatacenter(), s.SurveyID)
			}),
		&commandSpec{
			Use: "create", Short: "Create a new survey",
			Flags: []flagSpec{
				strFlag("name", "", "survey name", ""),
				strFlag("language", "", "survey language", "EN"),
				strFlag("project-category", "", "project category", "CORE"),
			},
			Run: func(cmd *cobra.Command, args []string, fv *flagValues) {
				runMutation(cmd, "surveys.create", "failed to create survey", safety.TierMutation,
					func() (mutation, *errors.Error) {
						if fv.Str("name") == "" {
							return mutation{}, errors.New(errors.InvalidArguments, "--name is required", errors.CatValidation, false, nil)
						}
						req := qualtrics.CreateSurveyRequest{
							SurveyName:      fv.Str("name"),
							Language:        fv.Str("language"),
							ProjectCategory: fv.Str("project-category"),
						}
						return mutation{
							planAfter: req,
							do: func(ctx context.Context, client *qualtrics.Client) (any, error) {
								return client.CreateSurvey(ctx, req)
							},
							human: func(data any) {
								if fullOutput {
									printJSON(data)
									return
								}
								fmt.Println("survey created")
							},
						}, nil
					})
			},
		},
		&commandSpec{
			Use: "delete <surveyId>", Short: "Delete a survey and all of its responses", Args: exactArgs(1),
			Run: func(cmd *cobra.Command, args []string, fv *flagValues) {
				runMutation(cmd, "surveys.delete", "failed to delete survey", safety.TierDestructive,
					func() (mutation, *errors.Error) {
						return mutation{
							resourceID:   args[0],
							typedConfirm: true,
							do: func(ctx context.Context, client *qualtrics.Client) (any, error) {
								return nil, client.DeleteSurvey(ctx, args[0])
							},
							human: func(data any) { fmt.Printf("deleted %s\n", args[0]) },
						}, nil
					})
			},
		},
	)
}

func currentDatacenter() string {
	cfg, err := loadConfig()
	if err != nil || cfg.Active == nil || cfg.Active.Datacenter == "" {
		return "<datacenter>"
	}
	return cfg.Active.Datacenter
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n-1]) + "…"
}

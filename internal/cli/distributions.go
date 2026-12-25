package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/thedavidweng/qualtrics-cli/internal/qualtrics"
)

var distributionsCmd = &cobra.Command{
	Use:   "distributions",
	Short: "Manage survey distributions and links",
}

func surveyIDFlag(usage string) flagSpec { return strFlag("survey-id", "", usage, "") }

func init() {
	mountSpecs(distributionsCmd,
		&commandSpec{
			Use: "list", Short: "List distributions for a survey", ListFlags: true,
			Flags: []flagSpec{surveyIDFlag("survey ID filter")},
			Run: func(cmd *cobra.Command, args []string, fv *flagValues) {
				runList(cmd.Context(), "distributions.list", "failed to list distributions",
					paginatedList(cmd, func(ctx context.Context, c *qualtrics.Client, opts qualtrics.ListOptions) (qualtrics.Page[qualtrics.Distribution], error) {
						return c.ListDistributions(ctx, fv.Str("survey-id"), opts)
					}),
					func(items []qualtrics.Distribution) {
						if fullOutput {
							printJSON(items)
							return
						}
						fmt.Printf("%-20s %-15s %-12s %-20s %s\n", "ID", "SURVEY", "TYPE", "STATUS", "SEND_DATE")
						for i := range items {
							fmt.Printf("%-20s %-15s %-12s %-20s %s\n", items[i].ID, items[i].SurveyID, items[i].Type, items[i].RequestStatus, items[i].SendDate)
						}
						fmt.Printf("\n%d distributions\n", len(items))
					})
			},
		},
		&commandSpec{
			Use: "show <distributionId>", Short: "Show a distribution", Args: exactArgs(1),
			Flags: []flagSpec{surveyIDFlag("survey ID")},
			Run: func(cmd *cobra.Command, args []string, fv *flagValues) {
				run(cmd.Context(), "distributions.show", "failed to get distribution",
					func(ctx context.Context, c *qualtrics.Client) (any, error) {
						return c.GetDistribution(ctx, args[0], fv.Str("survey-id"))
					},
					func(data any) { printJSON(data) })
			},
		},
		payloadMutationSpec("create -f <file>", "Create a distribution", "distribution", 0, "distributions.create", "failed to create distribution",
			nil,
			func(ctx context.Context, c *qualtrics.Client, args []string, payload []byte) (any, error) {
				return c.CreateDistribution(ctx, payload)
			},
			func(args []string) string { return "distribution created" }),
		deleteSpec("delete <distributionId>", "Delete a distribution", 1, "distributions.delete", "failed to delete distribution", 0,
			func(ctx context.Context, c *qualtrics.Client, args []string) error {
				return c.DeleteDistribution(ctx, args[0])
			}, "deleted"),
		groupSpec("links", "Manage distribution links",
			&commandSpec{
				Use: "list <distributionId>", Short: "List links for a distribution", Args: exactArgs(1), ListFlags: true,
				Flags: []flagSpec{surveyIDFlag("survey ID")},
				Run: func(cmd *cobra.Command, args []string, fv *flagValues) {
					runList(cmd.Context(), "distributions.links.list", "failed to list distribution links",
						paginatedList(cmd, func(ctx context.Context, c *qualtrics.Client, opts qualtrics.ListOptions) (qualtrics.Page[qualtrics.DistributionLink], error) {
							return c.ListDistributionLinks(ctx, args[0], fv.Str("survey-id"), opts)
						}),
						func(items []qualtrics.DistributionLink) {
							if fullOutput {
								printJSON(items)
								return
							}
							fmt.Printf("%-20s %-25s %-12s %s\n", "LINK_ID", "EMAIL", "STATUS", "LINK")
							for i := range items {
								fmt.Printf("%-20s %-25s %-12s %s\n", items[i].LinkID, items[i].Email, items[i].Status, items[i].Link)
							}
							fmt.Printf("\n%d links\n", len(items))
						})
				},
			},
			jsonReadSpec("show <distributionId> <linkId>", "Show a distribution link", 2, "distributions.links.show", "failed to get distribution link",
				func(ctx context.Context, c *qualtrics.Client, args []string) (any, error) {
					return c.GetDistributionLink(ctx, args[0], args[1])
				}),
			payloadMutationSpec("create <distributionId> -f <file>", "Create links for a distribution", "link", 1, "distributions.links.create", "failed to create distribution links",
				func(args []string) string { return args[0] },
				func(ctx context.Context, c *qualtrics.Client, args []string, payload []byte) (any, error) {
					return c.CreateDistributionLinks(ctx, args[0], payload)
				},
				func(args []string) string { return "links created" }),
			payloadMutationSpec("update <distributionId> <linkId> -f <file>", "Update a distribution link", "link", 2, "distributions.links.update", "failed to update distribution link",
				func(args []string) string { return args[1] },
				func(ctx context.Context, c *qualtrics.Client, args []string, payload []byte) (any, error) {
					return nil, c.UpdateDistributionLink(ctx, args[0], args[1], payload)
				},
				func(args []string) string { return fmt.Sprintf("updated link %s", args[1]) }),
			deleteSpec("delete <distributionId> <linkId>", "Delete a distribution link", 2, "distributions.links.delete", "failed to delete distribution link", 1,
				func(ctx context.Context, c *qualtrics.Client, args []string) error {
					return c.DeleteDistributionLink(ctx, args[0], args[1])
				}, "deleted link"),
		),
	)
}

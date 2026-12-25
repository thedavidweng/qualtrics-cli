package cli

import (
	"github.com/spf13/cobra"

	"github.com/thedavidweng/qualtrics-cli/internal/qualtrics"
)

var eventsCmd = &cobra.Command{
	Use:   "events",
	Short: "Manage event subscriptions (webhooks)",
}

func init() {
	mountSpecs(eventsCmd,
		groupSpec("subscriptions", "Manage webhook subscriptions",
			jsonReadSpec("get <subscriptionId>", "Get an event subscription", 1, "events.subscriptions.get", "failed to get subscription", read1((*qualtrics.Client).GetEventSubscription)),
			payloadMutationSpec("create -f <file>", "Create an event subscription", "subscription", 0, "events.subscriptions.create", "failed to create subscription", nil, mutCreate((*qualtrics.Client).CreateEventSubscription), msg("event subscription created")),
			deleteSpec("delete <subscriptionId>", "Delete an event subscription", 1, "events.subscriptions.delete", "failed to delete subscription", 0, del1((*qualtrics.Client).DeleteEventSubscription), "deleted subscription"),
		),
	)
}

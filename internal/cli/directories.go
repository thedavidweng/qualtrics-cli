package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/thedavidweng/qualtrics-cli/internal/qualtrics"
)

var directoriesCmd = &cobra.Command{
	Use:   "directories",
	Short: "Manage XM directories, mailing lists, and contacts",
}

func init() {
	mountSpecs(directoriesCmd,
		listSpec("list", "List directories", 0, "directories.list", "failed to list directories",
			func(ctx context.Context, c *qualtrics.Client, args []string, opts qualtrics.ListOptions) (qualtrics.Page[qualtrics.Directory], error) {
				return c.ListDirectories(ctx, opts)
			},
			fmt.Sprintf("%-25s %s", "DIRECTORY_ID", "NAME"),
			func(d qualtrics.Directory) string { return fmt.Sprintf("%-25s %s", d.DirectoryID, d.Name) },
			"directories"),
		jsonReadSpec("show <directoryId>", "Show a directory", 1, "directories.show", "failed to get directory", read1((*qualtrics.Client).GetDirectory)),
		payloadMutationSpec("create -f <file>", "Create a directory", "directory", 0, "directories.create", "failed to create directory", nil, mutCreate((*qualtrics.Client).CreateDirectory), msg("directory created")),
		payloadMutationSpec("update <directoryId> -f <file>", "Update a directory", "directory", 1, "directories.update", "failed to update directory", arg(0), mutUpdate1((*qualtrics.Client).UpdateDirectory), updatedAt(0)),
		deleteSpec("delete <directoryId>", "Delete a directory", 1, "directories.delete", "failed to delete directory", 0, del1((*qualtrics.Client).DeleteDirectory), "deleted"),
		groupSpec("mailinglists", "Manage mailing lists in a directory",
			listSpec("list <directoryId>", "List mailing lists", 1, "directories.mailinglists.list", "failed to list mailing lists",
				func(ctx context.Context, c *qualtrics.Client, args []string, opts qualtrics.ListOptions) (qualtrics.Page[qualtrics.MailingList], error) {
					return c.ListMailingLists(ctx, args[0], opts)
				},
				fmt.Sprintf("%-20s %s", "MAILING_LIST_ID", "NAME"),
				func(ml qualtrics.MailingList) string { return fmt.Sprintf("%-20s %s", ml.ID, ml.Name) },
				"mailing lists"),
			jsonReadSpec("show <directoryId> <mailingListId>", "Show a mailing list", 2, "directories.mailinglists.show", "failed to get mailing list", read2((*qualtrics.Client).GetMailingList)),
			payloadMutationSpec("create <directoryId> -f <file>", "Create a mailing list", "mailing list", 1, "directories.mailinglists.create", "failed to create mailing list", arg(0), mutCreate1((*qualtrics.Client).CreateMailingList), msg("mailing list created")),
			payloadMutationSpec("update <directoryId> <mailingListId> -f <file>", "Update a mailing list", "mailing list", 2, "directories.mailinglists.update", "failed to update mailing list", arg(1), mutUpdate2((*qualtrics.Client).UpdateMailingList), updatedAt(1)),
			deleteSpec("delete <directoryId> <mailingListId>", "Delete a mailing list", 2, "directories.mailinglists.delete", "failed to delete mailing list", 1, del2((*qualtrics.Client).DeleteMailingList), "deleted"),
			groupSpec("contacts", "Manage contacts in a mailing list",
				listSpec("list <directoryId> <mailingListId>", "List contacts", 2, "directories.mailinglists.contacts.list", "failed to list contacts",
					func(ctx context.Context, c *qualtrics.Client, args []string, opts qualtrics.ListOptions) (qualtrics.Page[qualtrics.Contact], error) {
						return c.ListContacts(ctx, args[0], args[1], opts)
					},
					fmt.Sprintf("%-20s %-15s %-15s %-30s %s", "CONTACT_ID", "FIRST", "LAST", "EMAIL", "UNSUB"),
					func(ct qualtrics.Contact) string {
						return fmt.Sprintf("%-20s %-15s %-15s %-30s %v", ct.ContactID, ct.FirstName, ct.LastName, ct.Email, ct.Unsubscribed)
					},
					"contacts"),
				jsonReadSpec("show <directoryId> <mailingListId> <contactId>", "Show a contact", 3, "directories.mailinglists.contacts.show", "failed to get contact", read3((*qualtrics.Client).GetContact)),
				payloadMutationSpec("create <directoryId> <mailingListId> -f <file>", "Create a contact", "contact", 2, "directories.mailinglists.contacts.create", "failed to create contact", arg(1), mutCreate2((*qualtrics.Client).CreateContact), msg("contact created")),
				payloadMutationSpec("update <directoryId> <mailingListId> <contactId> -f <file>", "Update a contact", "contact", 3, "directories.mailinglists.contacts.update", "failed to update contact", arg(2), mutUpdate3((*qualtrics.Client).UpdateContact), updatedAt(2)),
				deleteSpec("delete <directoryId> <mailingListId> <contactId>", "Delete a contact", 3, "directories.mailinglists.contacts.delete", "failed to delete contact", 2, del3((*qualtrics.Client).DeleteContact), "deleted"),
			),
		),
	)
}

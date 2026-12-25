package cli

import (
	"testing"
	"time"

	"github.com/spf13/cobra"
)

func TestCommandSpecBuildRegistersFlags(t *testing.T) {
	spec := &commandSpec{
		Use:   "example",
		Short: "example command",
		Flags: []flagSpec{
			strFlag("name", "n", "a name", "def"),
			boolFlag("verbose", "be loud"),
			durFlag("interval", "wait time", 2*time.Second),
			strArrFlag("tag", "repeatable"),
		},
		Run: func(cmd *cobra.Command, args []string, fv *flagValues) {},
	}
	cmd := spec.build()
	for _, name := range []string{"name", "verbose", "interval", "tag"} {
		if cmd.Flags().Lookup(name) == nil {
			t.Fatalf("%s flag not registered", name)
		}
	}
	if got := cmd.Flags().Lookup("name").DefValue; got != "def" {
		t.Fatalf("name default = %q", got)
	}
	if got := cmd.Flags().Lookup("interval").DefValue; got != "2s" {
		t.Fatalf("interval default = %q", got)
	}
	if got := cmd.Flags().Lookup("name").Shorthand; got != "n" {
		t.Fatalf("name shorthand = %q", got)
	}
}

func TestCommandSpecBuildsSubcommands(t *testing.T) {
	spec := &commandSpec{
		Use:   "parent",
		Short: "parent command",
		Subs: []*commandSpec{
			{Use: "child", Short: "child command", Run: func(cmd *cobra.Command, args []string, fv *flagValues) {}},
		},
	}
	cmd := spec.build()
	found := false
	for _, sub := range cmd.Commands() {
		if sub.Name() == "child" {
			found = true
		}
	}
	if !found {
		t.Fatal("child command not attached")
	}
}

func TestFlagCellsAreInstanceOwned(t *testing.T) {
	makeSpec := func(captured **flagValues) *commandSpec {
		return &commandSpec{
			Use:   "example",
			Flags: []flagSpec{strFlag("file", "f", "payload file", "")},
			Run: func(cmd *cobra.Command, args []string, fv *flagValues) {
				*captured = fv
			},
		}
	}
	var fvA, fvB *flagValues
	cmdA := makeSpec(&fvA).build()
	cmdB := makeSpec(&fvB).build()
	cmdA.Run(cmdA, nil)
	cmdB.Run(cmdB, nil)
	if fvA == fvB {
		t.Fatal("two built commands share the same flag state")
	}
	if err := cmdA.Flags().Set("file", "a.json"); err != nil {
		t.Fatal(err)
	}
	if fvA.Str("file") != "a.json" {
		t.Fatalf("instance A file = %q", fvA.Str("file"))
	}
	if fvB.Str("file") != "" {
		t.Fatalf("instance B file leaked: %q", fvB.Str("file"))
	}
}

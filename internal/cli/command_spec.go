package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/thedavidweng/qualtrics-cli/internal/errors"
	"github.com/thedavidweng/qualtrics-cli/internal/qualtrics"
	"github.com/thedavidweng/qualtrics-cli/internal/safety"
)

// commandSpec declaratively describes one command: identity, arguments,
// flags, and the operation to run. Flag values live in instance-owned cells
// created when the spec is built, never in package-level variables shared
// between commands.
type commandSpec struct {
	Use       string
	Short     string
	Long      string
	Args      cobra.PositionalArgs
	Flags     []flagSpec
	ListFlags bool
	Run       func(cmd *cobra.Command, args []string, fv *flagValues)
	Subs      []*commandSpec
}

type flagKind int

const (
	flagStr flagKind = iota
	flagBool
	flagDur
	flagStrArr
	flagInt
)

type flagSpec struct {
	Name      string
	Shorthand string
	Usage     string
	Kind      flagKind
	DefStr    string
	DefBool   bool
	DefDur    time.Duration
	DefInt    int
}

func strFlag(name, shorthand, usage, def string) flagSpec {
	return flagSpec{Name: name, Shorthand: shorthand, Usage: usage, Kind: flagStr, DefStr: def}
}

func boolFlag(name, usage string) flagSpec {
	return flagSpec{Name: name, Usage: usage, Kind: flagBool}
}

func durFlag(name, usage string, def time.Duration) flagSpec {
	return flagSpec{Name: name, Usage: usage, Kind: flagDur, DefDur: def}
}

func strArrFlag(name, usage string) flagSpec {
	return flagSpec{Name: name, Usage: usage, Kind: flagStrArr}
}

func payloadFileFlag(what string) flagSpec {
	return strFlag("file", "f", what+" JSON file (- for stdin)", "")
}

// flagValues holds one command instance's bound flag cells.
type flagValues struct {
	strs  map[string]*string
	bools map[string]*bool
	durs  map[string]*time.Duration
	arrs  map[string]*[]string
	ints  map[string]*int
}

func (fv *flagValues) Str(name string) string        { return *fv.strs[name] }
func (fv *flagValues) Bool(name string) bool         { return *fv.bools[name] }
func (fv *flagValues) Dur(name string) time.Duration { return *fv.durs[name] }
func (fv *flagValues) StrArr(name string) []string   { return *fv.arrs[name] }
func (fv *flagValues) Int(name string) int           { return *fv.ints[name] }

func exactArgs(n int) cobra.PositionalArgs { return cobra.ExactArgs(n) }

// build materializes a spec into a cobra command, allocating fresh flag
// cells for this instance and recursively attaching subcommands.
func (s *commandSpec) build() *cobra.Command {
	fv := &flagValues{
		strs:  map[string]*string{},
		bools: map[string]*bool{},
		durs:  map[string]*time.Duration{},
		arrs:  map[string]*[]string{},
		ints:  map[string]*int{},
	}
	cmd := &cobra.Command{
		Use:   s.Use,
		Short: s.Short,
		Long:  s.Long,
		Args:  s.Args,
	}
	for _, f := range s.Flags {
		switch f.Kind {
		case flagStr:
			v := new(string)
			*v = f.DefStr
			fv.strs[f.Name] = v
			if f.Shorthand != "" {
				cmd.Flags().StringVarP(v, f.Name, f.Shorthand, f.DefStr, f.Usage)
			} else {
				cmd.Flags().StringVar(v, f.Name, f.DefStr, f.Usage)
			}
		case flagBool:
			v := new(bool)
			fv.bools[f.Name] = v
			cmd.Flags().BoolVar(v, f.Name, f.DefBool, f.Usage)
		case flagDur:
			v := new(time.Duration)
			fv.durs[f.Name] = v
			cmd.Flags().DurationVar(v, f.Name, f.DefDur, f.Usage)
		case flagStrArr:
			v := new([]string)
			fv.arrs[f.Name] = v
			cmd.Flags().StringArrayVar(v, f.Name, nil, f.Usage)
		case flagInt:
			v := new(int)
			fv.ints[f.Name] = v
			cmd.Flags().IntVar(v, f.Name, f.DefInt, f.Usage)
		}
	}
	if s.ListFlags {
		registerListFlags(cmd)
	}
	if s.Run != nil {
		run := s.Run
		cmd.Run = func(c *cobra.Command, args []string) { run(c, args, fv) }
	}
	for _, sub := range s.Subs {
		cmd.AddCommand(sub.build())
	}
	return cmd
}

func mountSpecs(parent *cobra.Command, specs ...*commandSpec) {
	for _, s := range specs {
		parent.AddCommand(s.build())
	}
}

// Method-expression adapters turn *qualtrics.Client CRUD methods into the
// closure shapes the spec helpers consume, so a mechanical command is a
// single declarative line.
type (
	fetchFn func(ctx context.Context, client *qualtrics.Client, args []string) (any, error)
	doFn    func(ctx context.Context, client *qualtrics.Client, args []string) error
	mutFn   func(ctx context.Context, client *qualtrics.Client, args []string, payload []byte) (any, error)
)

func read1[R any](me func(*qualtrics.Client, context.Context, string) (R, error)) fetchFn {
	return func(ctx context.Context, c *qualtrics.Client, args []string) (any, error) { return me(c, ctx, args[0]) }
}

func read2[R any](me func(*qualtrics.Client, context.Context, string, string) (R, error)) fetchFn {
	return func(ctx context.Context, c *qualtrics.Client, args []string) (any, error) {
		return me(c, ctx, args[0], args[1])
	}
}

func read3[R any](me func(*qualtrics.Client, context.Context, string, string, string) (R, error)) fetchFn {
	return func(ctx context.Context, c *qualtrics.Client, args []string) (any, error) {
		return me(c, ctx, args[0], args[1], args[2])
	}
}

func del1(me func(*qualtrics.Client, context.Context, string) error) doFn {
	return func(ctx context.Context, c *qualtrics.Client, args []string) error { return me(c, ctx, args[0]) }
}

func del2(me func(*qualtrics.Client, context.Context, string, string) error) doFn {
	return func(ctx context.Context, c *qualtrics.Client, args []string) error {
		return me(c, ctx, args[0], args[1])
	}
}

func del3(me func(*qualtrics.Client, context.Context, string, string, string) error) doFn {
	return func(ctx context.Context, c *qualtrics.Client, args []string) error {
		return me(c, ctx, args[0], args[1], args[2])
	}
}

func mutCreate[R any](me func(*qualtrics.Client, context.Context, json.RawMessage) (R, error)) mutFn {
	return func(ctx context.Context, c *qualtrics.Client, args []string, payload []byte) (any, error) {
		return me(c, ctx, payload)
	}
}

func mutCreate1[R any](me func(*qualtrics.Client, context.Context, string, json.RawMessage) (R, error)) mutFn {
	return func(ctx context.Context, c *qualtrics.Client, args []string, payload []byte) (any, error) {
		return me(c, ctx, args[0], payload)
	}
}

func mutCreate2[R any](me func(*qualtrics.Client, context.Context, string, string, json.RawMessage) (R, error)) mutFn {
	return func(ctx context.Context, c *qualtrics.Client, args []string, payload []byte) (any, error) {
		return me(c, ctx, args[0], args[1], payload)
	}
}

func mutUpdate1(me func(*qualtrics.Client, context.Context, string, json.RawMessage) error) mutFn {
	return func(ctx context.Context, c *qualtrics.Client, args []string, payload []byte) (any, error) {
		return nil, me(c, ctx, args[0], payload)
	}
}

func mutUpdate2(me func(*qualtrics.Client, context.Context, string, string, json.RawMessage) error) mutFn {
	return func(ctx context.Context, c *qualtrics.Client, args []string, payload []byte) (any, error) {
		return nil, me(c, ctx, args[0], args[1], payload)
	}
}

func mutUpdate3(me func(*qualtrics.Client, context.Context, string, string, string, json.RawMessage) error) mutFn {
	return func(ctx context.Context, c *qualtrics.Client, args []string, payload []byte) (any, error) {
		return nil, me(c, ctx, args[0], args[1], args[2], payload)
	}
}

func msg(s string) func(args []string) string { return func(args []string) string { return s } }

func updatedAt(i int) func(args []string) string {
	return func(args []string) string { return fmt.Sprintf("updated %s", args[i]) }
}

func arg(i int) func(args []string) string { return func(args []string) string { return args[i] } }

// groupSpec is a command that only groups subcommands.
func groupSpec(use, short string, subs ...*commandSpec) *commandSpec {
	return &commandSpec{Use: use, Short: short, Subs: subs}
}

// readSpec declares a read-only API command whose result is printed by human.
func readSpec(use, short string, nargs int, command, fail string, fetch func(ctx context.Context, client *qualtrics.Client, args []string) (any, error), human func(data any)) *commandSpec {
	return &commandSpec{
		Use: use, Short: short, Args: exactArgs(nargs),
		Run: func(cmd *cobra.Command, args []string, fv *flagValues) {
			run(cmd.Context(), command, fail,
				func(ctx context.Context, client *qualtrics.Client) (any, error) {
					return fetch(ctx, client, args)
				}, human)
		},
	}
}

// jsonReadSpec declares a read-only command that prints full JSON.
func jsonReadSpec(use, short string, nargs int, command, fail string, fetch func(ctx context.Context, client *qualtrics.Client, args []string) (any, error)) *commandSpec {
	return readSpec(use, short, nargs, command, fail, fetch, func(data any) { printJSON(data) })
}

// payloadMutationSpec declares a mutation that reads a JSON payload from the
// instance-owned -f/--file flag.
func payloadMutationSpec(use, short, fileWhat string, nargs int, command, fail string, resourceID func(args []string) string, do func(ctx context.Context, client *qualtrics.Client, args []string, payload []byte) (any, error), humanOK func(args []string) string) *commandSpec {
	return &commandSpec{
		Use: use, Short: short, Args: exactArgs(nargs),
		Flags: []flagSpec{payloadFileFlag(fileWhat)},
		Run: func(cmd *cobra.Command, args []string, fv *flagValues) {
			runMutation(cmd, command, fail, safety.TierMutation, func() (mutation, *errors.Error) {
				payload, verr := requireJSONPayload(fv.Str("file"))
				if verr != nil {
					return mutation{}, verr
				}
				rid := ""
				if resourceID != nil {
					rid = resourceID(args)
				}
				return mutation{
					resourceID: rid,
					planAfter:  json.RawMessage(payload),
					do: func(ctx context.Context, client *qualtrics.Client) (any, error) {
						return do(ctx, client, args, payload)
					},
					human: mutationHuman(humanOK, args),
				}, nil
			})
		},
	}
}

func mutationHuman(humanOK func(args []string) string, args []string) func(any) {
	return func(data any) {
		if fullOutput {
			printJSON(data)
			return
		}
		if humanOK != nil {
			fmt.Println(humanOK(args))
		}
	}
}

// deleteSpec declares a destructive delete command.
func deleteSpec(use, short string, nargs int, command, fail string, idArg int, do func(ctx context.Context, client *qualtrics.Client, args []string) error, verb string) *commandSpec {
	return &commandSpec{
		Use: use, Short: short, Args: exactArgs(nargs),
		Run: func(cmd *cobra.Command, args []string, fv *flagValues) {
			runMutation(cmd, command, fail, safety.TierDestructive, func() (mutation, *errors.Error) {
				return mutation{
					resourceID: args[idArg],
					do: func(ctx context.Context, client *qualtrics.Client) (any, error) {
						return nil, do(ctx, client, args)
					},
					human: func(data any) { fmt.Printf("%s %s\n", verb, args[idArg]) },
				}, nil
			})
		},
	}
}

// listSpec declares a paginated list command rendering rows through printRow.
func listSpec[T any](use, short string, nargs int, command, fail string, fetch func(ctx context.Context, client *qualtrics.Client, args []string, opts qualtrics.ListOptions) (qualtrics.Page[T], error), header string, row func(item T) string, noun string) *commandSpec {
	return &commandSpec{
		Use: use, Short: short, Args: exactArgs(nargs), ListFlags: true,
		Run: func(cmd *cobra.Command, args []string, fv *flagValues) {
			runList(cmd.Context(), command, fail,
				paginatedList(cmd, func(ctx context.Context, client *qualtrics.Client, opts qualtrics.ListOptions) (qualtrics.Page[T], error) {
					return fetch(ctx, client, args, opts)
				}),
				func(items []T) {
					if fullOutput {
						printJSON(items)
						return
					}
					fmt.Println(header)
					for _, item := range items {
						fmt.Println(row(item))
					}
					fmt.Printf("\n%d %s\n", len(items), noun)
				})
		},
	}
}

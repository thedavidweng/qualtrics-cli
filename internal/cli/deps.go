package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/thedavidweng/qualtrics-cli/internal/config"
	"github.com/thedavidweng/qualtrics-cli/internal/errors"
	"github.com/thedavidweng/qualtrics-cli/internal/output"
	"github.com/thedavidweng/qualtrics-cli/internal/qualtrics"
	"github.com/thedavidweng/qualtrics-cli/internal/safety"
)

var (
	listOffset int
	listLimit  int
	listAll    bool

	cachedCfg    *config.Config
	cachedCfgErr error
	cfgLoaded    bool
)

func loadConfig() (*config.Config, error) {
	if !cfgLoaded {
		cachedCfg, cachedCfgErr = config.Load(cfgFile)
		cfgLoaded = true
	}
	return cachedCfg, cachedCfgErr
}

func registerListFlags(cmd *cobra.Command) {
	cmd.Flags().IntVar(&listOffset, "offset", 0, "result offset")
	cmd.Flags().IntVar(&listLimit, "limit", 100, "page size")
	cmd.Flags().BoolVar(&listAll, "all", false, "walk every page")
}

func paginatedList[T any](cmd *cobra.Command, fetch func(ctx context.Context, client *qualtrics.Client, opts qualtrics.ListOptions) (qualtrics.Page[T], error)) func(context.Context, *qualtrics.Client) ([]T, *output.PaginationMeta, error) {
	return func(ctx context.Context, client *qualtrics.Client) ([]T, *output.PaginationMeta, error) {
		if listAll {
			if cmd.Flags().Changed("offset") {
				return nil, nil, errors.New(errors.InvalidArguments, "--all cannot be combined with --offset", errors.CatValidation, false, nil)
			}
			items, err := qualtrics.Paginate(ctx, func(ctx context.Context, opts qualtrics.ListOptions) (qualtrics.Page[T], error) {
				return fetch(ctx, client, opts)
			}, listLimit)
			return items, &output.PaginationMeta{Limit: len(items), Total: len(items)}, err
		}
		page, err := fetch(ctx, client, qualtrics.ListOptions{Offset: listOffset, Limit: listLimit})
		if err != nil {
			return nil, nil, err
		}
		return page.Items, &output.PaginationMeta{
			Limit:   listLimit,
			Offset:  listOffset,
			Total:   page.Total,
			HasMore: page.HasMore,
		}, nil
	}
}

func requireJSONPayload(path string) ([]byte, *errors.Error) {
	if path == "" {
		return nil, errors.New(errors.InvalidArguments, "-f <file> is required (use - for stdin)", errors.CatValidation, false, nil)
	}
	payload, err := readPayload(path)
	if err != nil {
		return nil, errors.New(errors.InvalidArguments, err.Error(), errors.CatValidation, false, err)
	}
	if !json.Valid(payload) {
		return nil, errors.New(errors.InvalidArguments, "payload is not valid JSON", errors.CatValidation, false, nil)
	}
	return payload, nil
}

type CommandDeps struct {
	Start    time.Time
	Renderer *output.Renderer
	Client   *qualtrics.Client
}

func newDeps(renderer *output.Renderer, command string, start time.Time) (CommandDeps, bool) {
	cfg, err := loadConfig()
	if err != nil {
		handleError(renderer, command, errors.New(errors.InternalError, "failed to load config", errors.CatInternal, false, err), start)
		return CommandDeps{}, false
	}

	baseURL, err := cfg.BaseURL()
	if err != nil {
		handleError(renderer, command, errors.New(errors.AuthRequired, err.Error(), errors.CatAuth, false, nil), start)
		return CommandDeps{}, false
	}

	token := cfg.Token()
	if token == "" {
		handleError(renderer, command, errors.New(errors.AuthRequired, "no API token configured; run `qualtrics auth set-token`", errors.CatAuth, false, nil), start)
		return CommandDeps{}, false
	}

	return CommandDeps{
		Start:    start,
		Renderer: renderer,
		Client:   qualtrics.NewClient(baseURL, token, timeout),
	}, true
}

func runList[T any](ctx context.Context, command, failMsg string, fn func(context.Context, *qualtrics.Client) ([]T, *output.PaginationMeta, error), human func([]T)) {
	start := time.Now()
	renderer := output.NewRenderer(nil, nil, jsonMode, pretty)

	deps, ok := newDeps(renderer, command, start)
	if !ok {
		return
	}

	items, page, err := fn(ctx, deps.Client)
	if err != nil {
		handleError(renderer, command, wrapError(err, failMsg), start)
		return
	}

	if jsonMode {
		env := output.NewEnvelope(command, profile, output.SchemaVersion, requestID, items, time.Since(start))
		env.Meta.Pagination = page
		renderer.RenderSuccess(env)
		return
	}
	human(items)
}

func runLocal(command string, fn func() (any, *errors.Error), human func(any)) {
	start := time.Now()
	renderer := output.NewRenderer(nil, nil, jsonMode, pretty)

	data, verr := fn()
	if verr != nil {
		handleError(renderer, command, verr, start)
		return
	}
	if jsonMode {
		env := output.NewEnvelope(command, profile, output.SchemaVersion, requestID, data, time.Since(start))
		renderer.RenderSuccess(env)
		return
	}
	human(data)
}

func run[T any](ctx context.Context, command, failMsg string, fn func(context.Context, *qualtrics.Client) (T, error), human func(T)) {
	start := time.Now()
	renderer := output.NewRenderer(nil, nil, jsonMode, pretty)

	deps, ok := newDeps(renderer, command, start)
	if !ok {
		return
	}

	data, err := fn(ctx, deps.Client)
	if err != nil {
		handleError(renderer, command, wrapError(err, failMsg), start)
		return
	}

	if jsonMode {
		env := output.NewEnvelope(command, profile, output.SchemaVersion, requestID, data, time.Since(start))
		renderer.RenderSuccess(env)
		return
	}
	human(data)
}

type mutation struct {
	resourceID   string
	typedConfirm bool
	planAfter    any
	do           func(context.Context, *qualtrics.Client) (any, error)
	human        func(any)
}

func runMutation(cmd *cobra.Command, command, failMsg string, tier safety.OperationTier, prepare func() (mutation, *errors.Error)) {
	start := time.Now()
	renderer := output.NewRenderer(nil, nil, jsonMode, pretty)

	if err := safety.Check(tier, readOnly, dryRun, confirm); err != nil {
		handleError(renderer, command, err, start)
		return
	}

	m, verr := prepare()
	if verr != nil {
		handleError(renderer, command, verr, start)
		return
	}

	if dryRun {
		plan := map[string]any{
			"command":     command,
			"resource_id": m.resourceID,
			"after":       m.planAfter,
		}
		if jsonMode {
			renderer.RenderSuccess(output.NewEnvelope(command, profile, output.SchemaVersion, requestID, plan, time.Since(start)))
			return
		}
		printJSON(plan)
		return
	}

	if tier == safety.TierDestructive {
		if err := confirmDestructive(m.resourceID, m.typedConfirm); err != nil {
			handleError(renderer, command, err, start)
			return
		}
	}

	deps, ok := newDeps(renderer, command, start)
	if !ok {
		return
	}

	data, err := m.do(cmd.Context(), deps.Client)
	if err != nil {
		handleError(renderer, command, wrapError(err, failMsg), start)
		return
	}

	if jsonMode {
		renderer.RenderSuccess(output.NewEnvelope(command, profile, output.SchemaVersion, requestID, data, time.Since(start)))
		return
	}
	m.human(data)
}

func confirmDestructive(resourceID string, typedOnly bool) *errors.Error {
	if jsonMode {
		if confirm {
			return nil
		}
		return errors.New(errors.ConfirmationRequired, "destructive operation requires --confirm", errors.CatSafety, false, nil)
	}
	if confirm && !typedOnly {
		return nil
	}
	if resourceID == "" {
		return errors.New(errors.ConfirmationRequired, "destructive operation requires --confirm", errors.CatSafety, false, nil)
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		if confirm {
			return nil
		}
		return errors.New(errors.ConfirmationRequired, fmt.Sprintf("destructive operation on %s requires --confirm when stdin is not interactive", resourceID), errors.CatSafety, false, nil)
	}
	_, _ = fmt.Fprintf(os.Stderr, "This deletes %s and cannot be undone. Type %s to confirm: ", resourceID, resourceID)
	reader := bufio.NewReader(os.Stdin)
	line, _ := reader.ReadString('\n')
	if strings.TrimSpace(line) != resourceID {
		return errors.New(errors.ConfirmationRequired, "confirmation did not match; aborted", errors.CatSafety, false, nil)
	}
	return nil
}

func readPayload(path string) ([]byte, error) {
	if path == "" || path == "-" {
		return io.ReadAll(os.Stdin)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read payload %s: %w", path, err)
	}
	return data, nil
}

func writeFile(path string, data []byte) error {
	if path == "" || path == "-" {
		if jsonMode {
			return errors.New(errors.InvalidArguments, "cannot stream file bytes to stdout in --json mode; use -o <file>", errors.CatValidation, false, nil)
		}
		_, err := os.Stdout.Write(data)
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func wrapError(err error, message string) *errors.Error {
	if e, ok := err.(*errors.Error); ok {
		return e
	}
	return errors.New(errors.APIError, message, errors.CatAPI, false, err)
}

func handleError(renderer *output.Renderer, command string, err error, start time.Time) {
	e, ok := err.(*errors.Error)
	if !ok {
		e = errors.New(errors.InternalError, err.Error(), errors.CatInternal, false, err)
	}
	env := output.NewErrorEnvelope(command, profile, output.SchemaVersion, requestID, e, time.Since(start))
	renderer.RenderError(env)
	os.Exit(e.ExitCode())
}

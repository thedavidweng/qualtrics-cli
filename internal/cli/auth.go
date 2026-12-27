package cli

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/thedavidweng/qualtrics-cli/internal/config"
	"github.com/thedavidweng/qualtrics-cli/internal/errors"
	"github.com/thedavidweng/qualtrics-cli/internal/qualtrics"
)

func authSpec() *commandSpec {
	return groupSpec("auth", "Manage API credentials",
		&commandSpec{
			Use:   "status",
			Short: "Show credential status and probe the API",
			Run: func(cmd *cobra.Command, args []string, fv *flagValues) {
				run(cmd.Context(), "auth.status", "failed to check credentials",
					func(ctx context.Context, client *qualtrics.Client) (any, error) {
						cfg, err := loadConfig()
						if err != nil {
							return nil, err
						}
						status := map[string]any{
							"profile":   cfg.ProfileName,
							"token_set": cfg.Token() != "",
							"state":     "unknown",
						}
						if cfg.Active != nil {
							status["datacenter"] = cfg.Active.Datacenter
						}
						if u, uerr := cfg.BaseURL(); uerr == nil {
							status["base_url"] = u
						}

						var result any
						err = client.Do(ctx, "GET", "/surveys", nil, &result)
						if err != nil {
							if e, ok := err.(*errors.Error); ok {
								switch e.Code {
								case errors.AuthTokenInvalid:
									status["state"] = "invalid_token"
									status["detail"] = e.Message
									return status, nil
								case errors.APIAccessForbidden:
									status["state"] = "no_api_access"
									status["detail"] = e.Message
									return status, nil
								}
							}
							return nil, err
						}
						status["state"] = "ok"
						status["detail"] = "token accepted by Qualtrics"
						return status, nil
					},
					func(data any) {
						if fullOutput {
							printJSON(data)
							return
						}
						m, _ := data.(map[string]any)
						fmt.Printf("profile:    %v\n", m["profile"])
						fmt.Printf("datacenter: %v\n", m["datacenter"])
						fmt.Printf("base url:   %v\n", m["base_url"])
						fmt.Printf("state:      %v\n", m["state"])
						if d, ok := m["detail"].(string); ok && d != "" {
							fmt.Printf("detail:     %s\n", d)
						}
					})
			},
		},
		&commandSpec{
			Use:   "set-token",
			Short: "Store an API token in the config file",
			Flags: []flagSpec{strFlag("token", "", "API token (or QUALTRICS_TOKEN env)", "")},
			Run: func(cmd *cobra.Command, args []string, fv *flagValues) {
				token := fv.Str("token")
				if token == "" {
					token = os.Getenv("QUALTRICS_TOKEN")
				}
				if token == "" {
					fmt.Print("API token: ")
					reader := bufio.NewReader(os.Stdin)
					line, _ := reader.ReadString('\n')
					token = strings.TrimSpace(line)
				}
				if token == "" {
					fmt.Fprintln(cmd.ErrOrStderr(), "no token provided")
					os.Exit(2)
				}

				writeProfileField(cmd, func(store *config.Store, p string) error {
					if err := store.SetProfileField(p, "token", token); err != nil {
						return err
					}
					return store.SetProfileField(p, "auth_method", "token")
				}, "token stored for profile %q")
			},
		},
		&commandSpec{
			Use:   "set-datacenter <id>",
			Short: "Store the Qualtrics datacenter ID (e.g. pdx1, iad1, fra1)",
			Args:  exactArgs(1),
			Run: func(cmd *cobra.Command, args []string, fv *flagValues) {
				writeProfileField(cmd, func(store *config.Store, p string) error {
					return store.SetProfileField(p, "datacenter", args[0])
				}, fmt.Sprintf("datacenter %q stored for profile %%q", args[0]))
			},
		},
		&commandSpec{
			Use:   "logout",
			Short: "Remove the stored API token",
			Run: func(cmd *cobra.Command, args []string, fv *flagValues) {
				writeProfileField(cmd, func(store *config.Store, p string) error {
					return store.UnsetProfileField(p, "token")
				}, "token removed from profile %q")
			},
		},
	)
}

var authCmd = authSpec().build()

func writeProfileField(cmd *cobra.Command, write func(store *config.Store, profile string) error, done string) {
	profileName := resolveProfileName()
	if err := write(config.NewStore(cfgFile), profileName); err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "failed to write config: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf(done+"\n", profileName)
}

func resolveProfileName() string {
	if profile != "" && profile != "default" {
		return profile
	}
	cfg, err := loadConfig()
	if err == nil && cfg.ProfileName != "" {
		return cfg.ProfileName
	}
	return "default"
}

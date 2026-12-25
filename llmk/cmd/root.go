// Package cmd wires up the llmk command tree.
//
// Commands are built with constructor functions (NewRootCmd and friends) so
// that no init() functions are required anywhere in the program.
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/exadrift/llmk/internal/config"
	"github.com/exadrift/llmk/internal/llm"
)

// rootDeps holds the shared state available to every command.
type rootDeps struct {
	cfg    *config.Config
	client *llm.Client
}

// Execute runs the llmk CLI and returns any error encountered.
func Execute() error {
	deps := &rootDeps{}
	root := NewRootCmd(deps)
	return root.Execute()
}

// NewRootCmd constructs the root "llmk" command.
func NewRootCmd(deps *rootDeps) *cobra.Command {
	root := &cobra.Command{
		Use:           "llmk",
		Short:         "llmk (llm knife) is a CLI for making LLM calls",
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			// The config command must be able to run even when the config
			// file is missing or corrupt, so skip loading it there.
			if cmd.Name() == "config" {
				return nil
			}
			return initDeps(cmd, deps)
		},
	}
	root.AddCommand(NewConfigCmd())
	root.AddCommand(NewTranslateCmd(deps))
	return root
}

// initDeps loads the configuration and prepares the LLM client. It runs for
// every command invocation; missing config is created automatically.
func initDeps(cmd *cobra.Command, deps *rootDeps) error {
	cfg, err := config.LoadOrCreate()
	if err != nil {
		return fmt.Errorf("loading configuration: %w", err)
	}
	deps.cfg = cfg

	// The LLM client is optional for now since the config starts empty;
	// commands that need it will call newClient explicitly.
	return nil
}

// newClient returns an LLM client for commands that need to make calls, or
// an explanatory error if the configuration is not yet populated.
func (d *rootDeps) newClient() (*llm.Client, error) {
	if d.client != nil {
		return d.client, nil
	}
	client, err := llm.New(d.cfg)
	if err != nil {
		return nil, fmt.Errorf("%w (edit the config created by llmk to fill these in)", err)
	}
	d.client = client
	return d.client, nil
}

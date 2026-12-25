package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// NewTranslateCmd constructs the "llmk translate" command, which translates
// a phrase using the configured conversational model and prints the result
// to stdout. The target language comes from the --language flag, falling
// back to default_language from the configuration.
func NewTranslateCmd(deps *rootDeps) *cobra.Command {
	var language string

	cmd := &cobra.Command{
		Use:   "translate <phrase>",
		Short: "Translate a phrase using the configured conversational model",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			lang := language
			if lang == "" {
				lang = deps.cfg.DefaultLanguage
			}
			if lang == "" {
				return fmt.Errorf("no target language: pass --language or set default_language in the llmk config")
			}

			client, err := deps.newClient()
			if err != nil {
				return err
			}
			translated, err := client.Translate(cmd.Context(), args[0], lang)
			if err != nil {
				return err
			}
			if _, err := fmt.Fprintln(cmd.OutOrStdout(), translated); err != nil {
				return err
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&language, "language", "", "target language for the translation (defaults to default_language from the config)")
	return cmd
}

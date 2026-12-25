package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"

	"github.com/exadrift/llmk/internal/config"
)

// NewConfigCmd constructs the "llmk config" command, which makes sure the
// configuration file exists and opens it in the user's text editor.
func NewConfigCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Initialize the configuration file (if needed) and edit it",
		RunE: func(cmd *cobra.Command, args []string) error {
			// Ensure the config file (and its directory) exist before the
			// editor is launched, so the editor opens a real file. Ensure
			// (rather than LoadOrCreate) is used deliberately: a corrupt
			// config file must still be openable for repair.
			path, err := config.Path()
			if err != nil {
				return err
			}
			if err := config.Ensure(); err != nil {
				return err
			}

			editor := editorCommand()
			fields := strings.Fields(editor)
			editorCmd := exec.Command(fields[0], append(fields[1:], path)...)
			editorCmd.Stdin = cmd.InOrStdin()
			editorCmd.Stdout = cmd.OutOrStdout()
			editorCmd.Stderr = cmd.ErrOrStderr()
			if err := editorCmd.Run(); err != nil {
				return fmt.Errorf("running editor %q: %w", editor, err)
			}

			warnIfInvalidJSON(cmd, path)
			return nil
		},
	}
	cmd.AddCommand(NewConfigShowCmd())
	return cmd
}

// editorCommand resolves the editor to use, honoring $VISUAL and $EDITOR in
// the conventional order and falling back to vi.
func editorCommand() string {
	for _, env := range []string{"VISUAL", "EDITOR"} {
		if e := os.Getenv(env); e != "" {
			return e
		}
	}
	return "vi"
}

// warnIfInvalidJSON reports (without failing) if the config file does not
// currently parse, so the user knows to fix it before the next command.
func warnIfInvalidJSON(cmd *cobra.Command, path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		// The warning is best-effort; a failed stderr write is not worth
		// failing the command over.
		_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "llmk: warning: could not read %s: %v\n", path, err)
		return
	}
	if err := json.Unmarshal(data, &config.Config{}); err != nil {
		_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "llmk: warning: %s is not valid JSON: %v\n", path, err)
	}
}

// NewConfigShowCmd constructs the "llmk config show" command, which reports
// the location and current values of the configuration file.
func NewConfigShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Show the location and contents of the configuration file",
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := config.Path()
			if err != nil {
				return err
			}
			cfg, err := config.LoadOrCreate()
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(),
				"config file: %s\n"+
					"api_base_url: %s\n"+
					"api_key: %s\n"+
					"chat_model: %s\n"+
					"default_language: %s\n",
				path,
				orUnset(cfg.APIBaseURL),
				orUnset(cfg.APIKey),
				orUnset(cfg.ChatModel),
				orUnset(cfg.DefaultLanguage),
			)
			return err
		},
	}
}

func orUnset(s string) string {
	if s == "" {
		return "(unset)"
	}
	return s
}

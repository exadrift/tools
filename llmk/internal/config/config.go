// Package config handles loading and creating the llmk configuration file.
//
// The configuration lives at ~/.config/llmk/config.json. If the file (or any
// part of its parent path) does not exist, it is created with the following
// permissions:
//
//   - parent directories: 0700
//   - config file:        0600
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	configDirName  = "llmk"
	configFileName = "config.json"

	dirPerm  os.FileMode = 0o700
	filePerm os.FileMode = 0o600
)

// Config is the on-disk representation of the llmk configuration file.
type Config struct {
	// APIBaseURL is the HTTP base URL of the OpenAI-compatible endpoint
	// against which all LLM calls are made.
	APIBaseURL string `json:"api_base_url"`

	// APIKey is the key used to authenticate LLM calls.
	APIKey string `json:"api_key"`

	// ChatModel is the conversational model used as the model selector for
	// operations such as "translate".
	ChatModel string `json:"chat_model"`

	// DefaultLanguage is the translation language used by "llmk translate"
	// when the --language flag is not provided. It is optional.
	DefaultLanguage string `json:"default_language"`
}

// Path returns the absolute path to the llmk config file, or an error if the
// user's home directory cannot be determined.
func Path() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("locating home directory: %w", err)
	}
	return filepath.Join(home, ".config", configDirName, configFileName), nil
}

// LoadOrCreate reads the config file, creating it (and any missing parent
// directories) with secure permissions if it does not already exist.
func LoadOrCreate() (*Config, error) {
	path, err := Path()
	if err != nil {
		return nil, err
	}

	data, readErr := os.ReadFile(path)
	if readErr == nil {
		cfg := &Config{}
		if err := json.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("parsing config %s: %w", path, err)
		}
		return cfg, nil
	}
	if !errors.Is(readErr, os.ErrNotExist) {
		return nil, fmt.Errorf("reading config %s: %w", path, readErr)
	}

	if err := create(path); err != nil {
		return nil, err
	}
	return &Config{}, nil
}

// Ensure makes sure the config file exists, creating it (with secure
// permissions) if it does not. Unlike LoadOrCreate it never parses the file,
// so a corrupt config can still be opened in an editor and repaired.
func Ensure() error {
	path, err := Path()
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("checking config %s: %w", path, err)
	}
	return create(path)
}

// create writes a default config file at path, ensuring parent directories
// and the file itself exist with the intended permissions.
func create(path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return fmt.Errorf("creating config directory %s: %w", dir, err)
	}

	// Open with O_CREATE so we only write defaults when the file is actually
	// absent (avoids clobbering a file created concurrently).
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, filePerm)
	if err != nil {
		return fmt.Errorf("creating config file %s: %w", path, err)
	}

	// Run the write steps in a closure so the file is always closed below,
	// even when one of them fails.
	writeErr := func() error {
		// os.OpenFile is subject to umask, so enforce the permissions
		// explicitly.
		if err := f.Chmod(filePerm); err != nil {
			return fmt.Errorf("setting permissions on %s: %w", path, err)
		}
		data, err := json.MarshalIndent(&Config{}, "", "  ")
		if err != nil {
			return fmt.Errorf("encoding config: %w", err)
		}
		if _, err := f.Write(append(data, '\n')); err != nil {
			return fmt.Errorf("writing config file %s: %w", path, err)
		}
		return nil
	}()

	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return fmt.Errorf("closing config file %s: %w", path, closeErr)
	}
	return nil
}

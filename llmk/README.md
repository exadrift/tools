# llmk

**llmk** ("llm knife") is a command-line tool for making LLM calls. It talks
to any OpenAI-compatible API endpoint and currently ships a `translate`
command that translates phrases using a configurable conversational model.

## Features

- Talks to any **OpenAI-compatible** endpoint via the official
  [`openai-go`](https://github.com/openai/openai-go) SDK (custom base URL and
  API key from your config).
- Secure local configuration at `~/.config/llmk/config.json`, created
  automatically on first run with `0600` permissions.
- `llmk translate` with a per-invocation `--language` flag and an optional
  `default_language` config fallback.
- `llmk config` opens your configuration file in `$EDITOR` for editing.

## Installation

### Build from source

Requires Go 1.27 or newer.

```sh
git clone <this repo>
cd llmk
go build -o llmk .
# optionally install onto your PATH
go install .
```

Prebuilt binaries for common platforms are produced in `bin/`:

| Binary                | Platform               |
| --------------------- | ---------------------- |
| `llmk-darwin-amd64`   | macOS (Intel)          |
| `llmk-darwin-arm64`   | macOS (Apple Silicon)  |
| `llmk-linux-amd64`    | Linux (x86-64)         |

## Configuration

On its first run, llmk creates the configuration file (and any missing parent
directories):

```
~/.config/llmk/config.json
```

The directory is created with `0700` permissions and the config file with
`0600` (owner read/write only), because it holds your API key.

### Keys

| Key                | Required | Description                                                                 |
| ------------------ | -------- | --------------------------------------------------------------------------- |
| `api_base_url`     | yes      | HTTP base URL of the OpenAI-compatible endpoint used for all LLM calls.     |
| `api_key`          | yes      | API key used to authenticate LLM calls (sent as a bearer token).            |
| `chat_model`       | yes      | Conversational model used as the model selector (e.g. by `translate`).      |
| `default_language` | no       | Translation language used by `translate` when `--language` is not provided. |

Example:

```json
{
  "api_base_url": "https://api.openai.com/v1",
  "api_key": "sk-...",
  "chat_model": "gpt-4o-mini",
  "default_language": "Spanish"
}
```

### Managing the configuration

Edit the configuration in your text editor:

```sh
llmk config
```

This creates the config file if it does not exist and opens it in your editor,
resolved in the conventional order: `$VISUAL`, then `$EDITOR`, then `vi`.
Arguments embedded in the editor value are honored, so `EDITOR="code -w"`
works. After the editor exits, llmk re-parses the file and prints a warning to
stderr if the result is not valid JSON (it does not fail the command). A
corrupt config file can always be opened and repaired with `llmk config`.

Print the current configuration:

```sh
llmk config show
```

```
config file: /home/you/.config/llmk/config.json
api_base_url: https://api.openai.com/v1
api_key: sk-...
chat_model: gpt-4o-mini
default_language: Spanish
```

## Usage

### translate

Translate a phrase and print the result to stdout:

```sh
llmk translate "good morning" --language German
```

```
Guten Morgen
```

The target language is resolved in this order:

1. the `--language` flag, if provided;
2. otherwise `default_language` from the configuration;
3. otherwise llmk exits with an error:
   `no target language: pass --language or set default_language in the llmk config`.

The phrase is sent to the configured `chat_model` as a prompt rendered from
the template:

```
translate the following into {{ language }}: {{ input }}
```

Examples:

```sh
# uses default_language from the config
llmk translate "hello world"

# overrides the default for this invocation
llmk translate "hello world" --language French

# phrases with spaces need quoting
llmk translate "where is the library?" --language Japanese
```

Exactly one phrase argument is required; the command exits non-zero on any
error (missing arguments, unset config keys, API failures).

### Exit codes

- `0` — success.
- `1` — any error (bad arguments, missing/unreadable/corrupt config, missing
  config keys, editor failure, LLM API errors). Errors are printed to stderr
  prefixed with `llmk:`.

## Project layout

```
.
├── main.go                    # entry point; prints errors, exits 1 on failure
├── cmd/                       # cobra commands, one constructor per command
│   ├── root.go                #   root command + shared deps wiring
│   ├── config.go              #   llmk config (edit) and llmk config show
│   └── translate.go           #   llmk translate
└── internal/
    ├── config/                # config file location, loading, secure creation
    └── llm/                   # OpenAI SDK client, prompt templates, LLM calls
```

### Conventions

- **No `init()` functions.** All commands are built with constructor functions
  (`NewRootCmd`, `NewTranslateCmd`, ...) and share state through an explicit
  `rootDeps` struct passed at construction time.
- **Dependencies are vendored.** After changing `go.mod`, run
  `go mod tidy && go mod vendor`; builds use the vendor directory by default.
- **LLM calls go through the official OpenAI SDK**
  (`github.com/openai/openai-go`), pointed at `api_base_url` from the config,
  so any OpenAI-compatible server (OpenAI, Ollama, vLLM, LiteLLM, ...) can be
  used.

## Development

```sh
go build -o llmk .                # build the local binary
go vet ./...                      # static analysis
gofmt -w .                        # format
go mod tidy && go mod vendor      # after dependency changes

# cross-platform release binaries
GOOS=darwin GOARCH=amd64 go build -o bin/llmk-darwin-amd64 .
GOOS=darwin GOARCH=arm64 go build -o bin/llmk-darwin-arm64 .
GOOS=linux  GOARCH=amd64 go build -o bin/llmk-linux-amd64  .
```

### Testing against a local server

Because `api_base_url` is configurable, you can point llmk at any
OpenAI-compatible mock or local server:

```sh
mkdir -p ~/.config/llmk
cat > ~/.config/llmk/config.json <<'EOF'
{
  "api_base_url": "http://127.0.0.1:11434/v1",
  "api_key": "ollama",
  "chat_model": "llama3.2",
  "default_language": "Spanish"
}
EOF
chmod 600 ~/.config/llmk/config.json
llmk translate "hello world"
```
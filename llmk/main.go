// llmk (llm knife) is a CLI for making LLM calls.
package main

import (
	"fmt"
	"os"

	"github.com/exadrift/llmk/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "llmk: "+err.Error())
		os.Exit(1)
	}
}

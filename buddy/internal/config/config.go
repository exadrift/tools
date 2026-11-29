package config

import (
	"sync"

	cfg "github.com/exadrift/go/config"
)

type appConfig struct {
	OPENAI_ENDPOINT    string `env:"BUDDY_OPENAI_ENDPOINT" default:"localhost:8081"`
	OPENAI_API_KEY     string `env:"BUDDY_OPENAI_API_KEY"`
	CONVERSATION_MODEL string `env:"BUDDY_CONVERSATION_MODEL" default:"qwen3-conversation"`
	TTS_MODEL          string `env:"BUDDY_TTS_MODEL" default:"qwen3-tts"`
	STT_MODEL          string `env:"BUDDY_STT_MODEL" default:"qwen3-asr"`
	PERSONA_PATH       string `env:"BUDDY_PERSONA_PATH" default:""`
}

var (
	c    *appConfig
	lock sync.Mutex
)

func Get() *appConfig {
	if c == nil {
		lock.Lock()
		defer lock.Unlock()

		ac := &appConfig{}
		if err := cfg.Apply(ac); err != nil {
			panic(err)
		}

		c = ac
	}

	return c
}

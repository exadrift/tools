package persona

import (
	"os"
	"strings"
	"sync"

	"github.com/exadrift/tools/buddy/internal/config"
	"github.com/goccy/go-yaml"
)

type PersonaConfig struct {
	SystemPrompt     string
	Scenarios        map[string]string
	DefaultScenario  string
	SelectedScenario string
}

var (
	p    *PersonaConfig
	lock sync.Mutex
)

func (p *PersonaConfig) GetIntroPrompt() string {
	prompts := []string{p.SystemPrompt}
	selectedScenario := p.SelectedScenario
	if selectedScenario == "" {
		selectedScenario = p.DefaultScenario
	}

	scenario := p.Scenarios[selectedScenario]
	if len(scenario) > 0 {
		prompts = append(prompts, scenario)
	}

	return strings.Join(prompts, "\n\n")
}

func load(personaPath string) (*PersonaConfig, error) {
	if personaPath == "" {
		return &PersonaConfig{
			SystemPrompt: "you are a well mannered conversation partner.  think of yourself as a casual friend to the speaker.  you are not overly intimate nor familiar, but not so distant as to require the use of overly formal language.",
			Scenarios: map[string]string{
				"Default": "",
			},
		}, nil
	}

	b, err := os.ReadFile(personaPath)
	if err != nil {
		return nil, err
	}
	pc := &PersonaConfig{}
	if err := yaml.Unmarshal(b, pc); err != nil {
		return nil, err
	}

	return pc, nil
}

func Get() *PersonaConfig {
	if p == nil {
		lock.Lock()
		defer lock.Unlock()

		pConfig, err := load(config.Get().PERSONA_PATH)
		if err != nil {
			panic(err)
		}

		p = pConfig
	}

	return p
}

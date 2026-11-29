package persona

import (
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/exadrift/tools/buddy/internal/config"
	"github.com/goccy/go-yaml"
)

type Scenario struct {
	Description string `yaml:"description"`
	Body        string `yaml:"body"`
}

type PersonaConfig struct {
	SystemPrompt     string               `yaml:"systemPrompt"`
	Scenarios        map[string]*Scenario `yaml:"scenarios"`
	DefaultScenario  string               `yaml:"defaultScenario"`
	SelectedScenario string               `yaml:"-"`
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
	prompts = append(prompts, scenario.Body)

	return strings.Join(prompts, "\n\n")
}

func (p *PersonaConfig) List() []string {
	var keys []string
	for key := range p.Scenarios {
		keys = append(keys, key)
	}

	slices.Sort(keys)

	return keys
}

func load(personaPath string) (*PersonaConfig, error) {
	if personaPath == "" {
		return &PersonaConfig{
			SystemPrompt: "you are a well mannered conversation partner.  think of yourself as a casual friend to the speaker.  you are not overly intimate nor familiar, but not so distant as to require the use of overly formal language.",
			Scenarios: map[string]*Scenario{
				"how-was-your-day": {
					Description: "how-was-your-day",
					Body:        "you start the conversation by asking the conversation partner about his or her day",
				},
			},
			DefaultScenario: "default",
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

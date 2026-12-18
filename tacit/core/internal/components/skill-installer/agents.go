package skillinstaller

import "os/exec"

type target struct {
	command string
	dir     string
}

// Agent is one choice in setup. Each target gets the same embedded skills.
type Agent struct {
	Name    string `json:"name"`
	Label   string `json:"label"`
	targets []target
}

// Agents lists the supported agents. The first is the default.
var (
	claude = target{command: "claude", dir: ".claude"}
	codex  = target{command: "codex", dir: ".agents"}
	Agents = []Agent{
		{Name: "claude", Label: "Claude Code", targets: []target{claude}},
		{Name: "codex", Label: "Codex", targets: []target{codex}},
		{Name: "both", Label: "Claude Code and Codex", targets: []target{claude, codex}},
	}
)

// Installed reports whether every CLI in this choice is on PATH.
func (a Agent) Installed() bool {
	for _, target := range a.targets {
		if _, err := exec.LookPath(target.command); err != nil {
			return false
		}
	}
	return len(a.targets) > 0
}

// AgentNames returns the names of the supported agents.
func AgentNames() []string {
	names := make([]string, len(Agents))
	for i, a := range Agents {
		names[i] = a.Name
	}
	return names
}

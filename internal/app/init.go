package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/projectbrocolli/projectbrocolli/internal/config"
)

type bootstrapChoice struct {
	Template, Title, Description string
}

var bootstrapChoices = []bootstrapChoice{
	{"python-server", "Python FastAPI server", "uv, FastAPI, and Uvicorn"},
	{"python-mcp-server", "Python MCP server", "uv and FastMCP over stdio"},
	{"node-mcp-server", "Node.js MCP server", "Node.js MCP SDK over stdio"},
	{"node-ts-server", "Node + TypeScript server", "Fastify HTTP server"},
	{"nextjs-app", "Next.js application", "Next.js App Router and TypeScript"},
	{"go-server", "Go server", "Gin HTTP server"},
	{"custom", "Custom / empty project", "A neutral product specification"},
}

// Init selects a runtime profile interactively. Automated callers must specify
// a template so the CLI never makes a language assumption.
func Init(dir, template string) error {
	path := filepath.Join(dir, config.FileName)
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%s already exists", config.FileName)
	} else if !os.IsNotExist(err) {
		return err
	}
	if template == "" {
		if !isTerminal(os.Stdin) || !isTerminal(os.Stdout) {
			return fmt.Errorf("init needs an interactive terminal; use --template <name> for automation")
		}
		var err error
		template, err = chooseBootstrapTemplate()
		if err != nil {
			return err
		}
	}
	spec, err := specForTemplate(filepath.Base(dir), template)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(spec, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, append(data, '\n'), 0644); err != nil {
		return err
	}
	return scaffoldIfApplicable(dir, template)
}

// scaffoldIfApplicable asks the user whether to scaffold source files when a
// template was selected and the current directory is empty.
func scaffoldIfApplicable(dir, template string) error {
	if template == "custom" {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil // best-effort: skip scaffolding on read errors
	}
	// Filter out product-spec.json which we just wrote.
	nonSpec := 0
	for _, e := range entries {
		if e.Name() != config.FileName {
			nonSpec++
		}
	}
	if nonSpec != 0 {
		return nil // directory not empty; skip scaffolding silently
	}
	if !isTerminal(os.Stdin) || !isTerminal(os.Stdout) {
		return nil // non-interactive: skip scaffolding
	}
	final, err := tea.NewProgram(scaffoldModel{}).Run()
	if err != nil {
		return nil // best-effort: ignore prompt errors
	}
	model := final.(scaffoldModel)
	if !model.confirmed {
		return nil
	}
	return ScaffoldCurrentDirectory(dir, template)
}

func specForTemplate(name, template string) (config.Spec, error) {
	if name == "." || name == "" {
		name = "my-project"
	}
	spec := config.Spec{Name: name, Runtimes: map[string]config.Runtime{}, Commands: map[string]config.Command{}}
	switch template {
	case "custom":
		return spec, nil
	case "python-server":
		spec.Runtimes = map[string]config.Runtime{"python": {Version: "3.13", Strategy: "latest-patch"}, "uv": {Version: "latest"}}
		spec.Setup = []config.SetupStep{{ID: "dependencies", Run: "uv sync", DependsOn: []string{"python", "uv"}}}
		spec.Commands = map[string]config.Command{"dev": {Run: "uv run uvicorn main:app --reload", Description: "Start FastAPI"}, "test": {Run: "uv run python -m compileall main.py"}}
	case "python-mcp-server":
		spec.Runtimes = map[string]config.Runtime{"python": {Version: "3.12", Strategy: "latest-patch"}, "uv": {Version: "latest"}}
		spec.Setup = []config.SetupStep{{ID: "dependencies", Run: "uv sync", DependsOn: []string{"python", "uv"}}}
		spec.Commands = map[string]config.Command{"dev": {Run: "uv run python main.py", Description: "Start MCP server"}}
	case "node-mcp-server", "node-ts-server", "nextjs-app":
		spec.Runtimes = map[string]config.Runtime{"node": {Version: "22", Strategy: "latest-lts"}}
		spec.Setup = []config.SetupStep{{ID: "dependencies", Run: "npm install", DependsOn: []string{"node"}}}
		spec.Commands = map[string]config.Command{"dev": {Run: "npm run dev"}, "build": {Run: "npm run build"}, "test": {Run: "npm test"}}
	case "go-server":
		spec.Runtimes = map[string]config.Runtime{"go": {Version: "1.25", Strategy: "latest-patch"}}
		spec.Setup = []config.SetupStep{{ID: "modules", Run: "go mod download", DependsOn: []string{"go"}}}
		spec.Commands = map[string]config.Command{"dev": {Run: "go run ."}, "build": {Run: "go build ./..."}, "test": {Run: "go test ./..."}}
	default:
		return config.Spec{}, fmt.Errorf("unknown template %q", template)
	}
	return spec, nil
}

type initModel struct {
	cursor   int
	selected string
}

func chooseBootstrapTemplate() (string, error) {
	final, err := tea.NewProgram(initModel{}).Run()
	if err != nil {
		return "", err
	}
	model := final.(initModel)
	if model.selected == "" {
		return "", fmt.Errorf("initialization cancelled")
	}
	return model.selected, nil
}

// scaffoldModel handles the "scaffold source files?" confirmation prompt.
type scaffoldModel struct {
	confirmed bool
	cancelled bool
}

func (m scaffoldModel) Init() tea.Cmd { return nil }

func (m scaffoldModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}
	switch key.String() {
	case "y", "enter":
		m.confirmed = true
		return m, tea.Quit
	case "n", "q", "esc", "ctrl+c":
		m.cancelled = true
		return m, tea.Quit
	}
	return m, nil
}

func (m scaffoldModel) View() tea.View {
	var view strings.Builder
	view.WriteString("\n  " + brandStyle + "ProjectBrocolli" + resetStyle + "  " + mutedStyle + "scaffold source files" + resetStyle + "\n\n")
	view.WriteString("  Create starter source files from the selected template?\n\n")
	if m.confirmed {
		view.WriteString("  " + successStyle + "Yes" + resetStyle + "\n")
	} else if m.cancelled {
		view.WriteString("  " + mutedStyle + "No" + resetStyle + "\n")
	} else {
		view.WriteString("  " + successStyle + "[Y/n]" + resetStyle + "\n")
	}
	view.WriteString("\n  " + mutedStyle + "enter/Y confirm • n/q cancel" + resetStyle + "\n")
	return tea.NewView(view.String())
}

func (m initModel) Init() tea.Cmd { return nil }

func (m initModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}
	switch key.String() {
	case "up", "k":
		m.cursor = (m.cursor - 1 + len(bootstrapChoices)) % len(bootstrapChoices)
	case "down", "j":
		m.cursor = (m.cursor + 1) % len(bootstrapChoices)
	case "enter":
		m.selected = bootstrapChoices[m.cursor].Template
		return m, tea.Quit
	case "q", "esc", "ctrl+c":
		return m, tea.Quit
	}
	return m, nil
}

func (m initModel) View() tea.View {
	var view strings.Builder
	view.WriteString("\n  " + brandStyle + "ProjectBrocolli" + resetStyle + "  " + mutedStyle + "new product specification" + resetStyle + "\n\n")
	view.WriteString("  What are you building?\n\n")
	for index, choice := range bootstrapChoices {
		marker, style := "  ", mutedStyle
		if index == m.cursor {
			marker, style = successStyle+"› "+resetStyle, "\x1b[1m"
		}
		fmt.Fprintf(&view, "  %s%s%s\n     %s%s%s\n", marker, style, choice.Title+resetStyle, mutedStyle, choice.Description, resetStyle)
	}
	view.WriteString("\n  " + mutedStyle + "↑/↓ move • enter select • q cancel" + resetStyle + "\n")
	return tea.NewView(view.String())
}

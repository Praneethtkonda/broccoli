package installers

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
)

type Plan struct {
	Tool     string
	Version  string
	Provider string
	Command  []string
}

// BuildPlan selects the safest available native provider. A caller must still
// obtain explicit user approval before passing any plan to Execute.
func BuildPlan(tool, version string) (Plan, error) {
	if runtime.GOOS == "windows" {
		id, ok := map[string]string{"python": "Python.Python.3", "node": "OpenJS.NodeJS.LTS", "go": "GoLang.Go", "uv": "astral-sh.uv"}[tool]
		if !ok {
			return Plan{}, fmt.Errorf("no Windows installer mapping for %q", tool)
		}
		return Plan{Tool: tool, Version: version, Provider: "winget", Command: []string{"winget", "install", "--id", id, "--exact", "--accept-source-agreements", "--accept-package-agreements"}}, nil
	}
	if runtime.GOOS == "darwin" {
		pkg, ok := map[string]string{"python": "python", "node": "node", "go": "go", "uv": "uv"}[tool]
		if !ok {
			return Plan{}, fmt.Errorf("no macOS installer mapping for %q", tool)
		}
		return Plan{Tool: tool, Version: version, Provider: "brew", Command: []string{"brew", "install", pkg}}, nil
	}
	if runtime.GOOS == "linux" {
		manager, err := linuxManager()
		if err != nil {
			return Plan{}, err
		}
		pkg, ok := map[string]string{"python": "python3", "node": "nodejs", "go": "golang", "uv": "uv"}[tool]
		if !ok {
			return Plan{}, fmt.Errorf("no Linux installer mapping for %q", tool)
		}
		command := []string{manager, "install", "-y", pkg}
		if manager == "pacman" {
			command = []string{manager, "-S", "--needed", "--noconfirm", pkg}
		}
		return Plan{Tool: tool, Version: version, Provider: manager, Command: command}, nil
	}
	return Plan{}, fmt.Errorf("unsupported platform %s", runtime.GOOS)
}

func linuxManager() (string, error) {
	for _, manager := range []string{"apt-get", "dnf", "pacman"} {
		if _, err := exec.LookPath(manager); err == nil {
			return manager, nil
		}
	}
	return "", fmt.Errorf("no supported Linux package manager found (apt-get, dnf, pacman)")
}

func Execute(ctx context.Context, plan Plan, out io.Writer) error {
	if len(plan.Command) == 0 {
		return fmt.Errorf("empty installation command for %s", plan.Tool)
	}
	cmd := exec.CommandContext(ctx, plan.Command[0], plan.Command[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, out, out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("install %s with %s: %w", plan.Tool, plan.Provider, err)
	}
	return nil
}

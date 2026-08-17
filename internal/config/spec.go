package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const FileName = "product-spec.json"
const LockFileName = "brocolli.lock.json"

type Spec struct {
	Name     string             `json:"name"`
	Runtimes map[string]Runtime `json:"runtimes"`
	Setup    []SetupStep        `json:"setup"`
	Commands map[string]Command `json:"commands"`
}

type Runtime struct {
	Version  string `json:"version"`
	Strategy string `json:"strategy,omitempty"`
	Provider string `json:"provider,omitempty"`
}

type Lockfile struct {
	LockVersion int                   `json:"lockVersion"`
	Runtimes    map[string]LockedTool `json:"runtimes"`
}

type LockedTool struct {
	Version string `json:"version"`
	Source  string `json:"source"`
}

type SetupStep struct {
	ID        string   `json:"id"`
	Run       string   `json:"run"`
	DependsOn []string `json:"dependsOn,omitempty"`
}

func WriteLock(dir string, results map[string]string, source string) error {
	locked := Lockfile{LockVersion: 1, Runtimes: make(map[string]LockedTool, len(results))}
	for name, version := range results {
		locked.Runtimes[name] = LockedTool{Version: version, Source: source}
	}
	data, err := json.MarshalIndent(locked, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, LockFileName), append(data, '\n'), 0644)
}

type Command struct {
	Run         string `json:"run"`
	Description string `json:"description,omitempty"`
}

func Load(dir string) (Spec, error) {
	path := filepath.Join(dir, FileName)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Spec{}, fmt.Errorf("%s not found in %s", FileName, dir)
		}
		return Spec{}, err
	}
	var spec Spec
	if err := json.Unmarshal(data, &spec); err != nil {
		return Spec{}, fmt.Errorf("parse %s: %w", path, err)
	}
	return spec, Validate(spec)
}

func Validate(spec Spec) error {
	for name, runtime := range spec.Runtimes {
		if strings.TrimSpace(name) == "" || strings.TrimSpace(runtime.Version) == "" {
			return fmt.Errorf("each runtime needs a name and version")
		}
	}
	seen := make(map[string]bool, len(spec.Setup))
	for _, step := range spec.Setup {
		if step.ID == "" || step.Run == "" {
			return fmt.Errorf("each setup step needs id and run")
		}
		if seen[step.ID] {
			return fmt.Errorf("duplicate setup step %q", step.ID)
		}
		seen[step.ID] = true
	}
	for _, step := range spec.Setup {
		for _, dependency := range step.DependsOn {
			if !seen[dependency] && spec.Runtimes[dependency].Version == "" {
				return fmt.Errorf("setup step %q depends on unknown item %q", step.ID, dependency)
			}
		}
	}
	visiting := make(map[string]bool, len(spec.Setup))
	visited := make(map[string]bool, len(spec.Setup))
	steps := make(map[string]SetupStep, len(spec.Setup))
	for _, step := range spec.Setup {
		steps[step.ID] = step
	}
	var visit func(string) error
	visit = func(id string) error {
		if visited[id] {
			return nil
		}
		if visiting[id] {
			return fmt.Errorf("setup dependencies contain a cycle at %q", id)
		}
		visiting[id] = true
		for _, dependency := range steps[id].DependsOn {
			if _, isStep := steps[dependency]; isStep {
				if err := visit(dependency); err != nil {
					return err
				}
			}
		}
		visiting[id] = false
		visited[id] = true
		return nil
	}
	for id := range steps {
		if err := visit(id); err != nil {
			return err
		}
	}
	for name, command := range spec.Commands {
		if name == "" || strings.TrimSpace(command.Run) == "" {
			return fmt.Errorf("each command needs a name and run")
		}
	}
	return nil
}

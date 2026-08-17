package app

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"sync"

	"github.com/projectbrocolli/projectbrocolli/internal/config"
)

var versionPattern = regexp.MustCompile(`\d+(?:\.\d+)+`)

type checkResult struct {
	name    string
	wanted  string
	version string
	err     error
}

var executableNames = map[string]string{
	"python": "python",
	"node":   "node",
	"go":     "go",
	"uv":     "uv",
}

func Doctor(ctx context.Context, dir string, out io.Writer) error {
	spec, err := config.Load(dir)
	if err != nil {
		return err
	}
	if len(spec.Runtimes) == 0 {
		fmt.Fprintln(out, "No runtime requirements declared.")
		return nil
	}
	if isTerminal(out) {
		return runDoctorDashboard(ctx, spec)
	}
	results := checkRuntimes(ctx, spec.Runtimes)
	fmt.Fprintln(out, "Runtime diagnostics:")
	failed := false
	for _, result := range results {
		if result.err != nil {
			failed = true
			fmt.Fprintf(out, "  FAIL %-8s required %s (%v)\n", result.name, result.wanted, result.err)
			continue
		}
		fmt.Fprintf(out, "  OK   %-8s required %s, found %s\n", result.name, result.wanted, result.version)
	}
	if failed {
		return fmt.Errorf("one or more required runtimes are unavailable")
	}
	return nil
}

func isTerminal(out io.Writer) bool {
	file, ok := out.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func checkRuntimes(ctx context.Context, requirements map[string]config.Runtime) []checkResult {
	results := make([]checkResult, 0, len(requirements))
	resultCh := make(chan checkResult, len(requirements))
	var wg sync.WaitGroup
	for name, requirement := range requirements {
		name, requirement := name, requirement
		wg.Add(1)
		go func() {
			defer wg.Done()
			resultCh <- checkRuntime(ctx, name, requirement.Version)
		}()
	}
	wg.Wait()
	close(resultCh)
	for result := range resultCh {
		results = append(results, result)
	}
	// Keep terminal output stable despite concurrent checks.
	for i := range results {
		for j := i + 1; j < len(results); j++ {
			if results[j].name < results[i].name {
				results[i], results[j] = results[j], results[i]
			}
		}
	}
	return results
}

func checkRuntime(ctx context.Context, name, wanted string) checkResult {
	executable := executableNames[name]
	if executable == "" {
		return checkResult{name: name, wanted: wanted, err: fmt.Errorf("no installer/checker is implemented for this runtime")}
	}
	path, err := exec.LookPath(executable)
	if err != nil && name == "python" && runtime.GOOS == "windows" {
		path, err = exec.LookPath("py")
	}
	if err != nil {
		return checkResult{name: name, wanted: wanted, err: fmt.Errorf("not found on PATH")}
	}
	cmd := exec.CommandContext(ctx, path, "--version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return checkResult{name: name, wanted: wanted, err: fmt.Errorf("version check: %w", err)}
	}
	version := strings.TrimSpace(string(output))
	if !versionCompatible(version, wanted) {
		return checkResult{name: name, wanted: wanted, version: version, err: fmt.Errorf("found %s; requested %s", version, wanted)}
	}
	return checkResult{name: name, wanted: wanted, version: version}
}

func versionCompatible(found, wanted string) bool {
	if wanted == "" || wanted == "latest" || wanted == "system" {
		return true
	}
	actual := versionPattern.FindString(found)
	requested := versionPattern.FindString(wanted)
	if actual == "" || requested == "" {
		return true
	}
	if actual == requested {
		return true
	}
	return strings.HasPrefix(actual, requested+".")
}

func Run(ctx context.Context, dir, name string) error {
	spec, err := config.Load(dir)
	if err != nil {
		return err
	}
	command, ok := spec.Commands[name]
	if !ok {
		return fmt.Errorf("command %q is not defined", name)
	}
	return runShell(ctx, dir, command.Run, name)
}

func runShell(ctx context.Context, dir, statement, label string) error {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-Command", statement)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", statement)
	}
	cmd.Dir = dir
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s failed: %w", label, err)
	}
	return nil
}

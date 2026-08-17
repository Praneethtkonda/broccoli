package app

import (
	"context"
	"fmt"
	"io"

	"github.com/projectbrocolli/projectbrocolli/internal/config"
)

type stepResult struct {
	id  string
	err error
}

// runSetupSteps schedules independent declared setup steps concurrently. Runtime
// dependencies have already been verified by Doctor; only step-to-step edges
// need to be considered here.
func runSetupSteps(ctx context.Context, dir string, out io.Writer, steps []config.SetupStep, limit int) error {
	if len(steps) == 0 {
		return nil
	}
	if limit < 1 {
		limit = 1
	}
	stepIDs := make(map[string]bool, len(steps))
	for _, step := range steps {
		stepIDs[step.ID] = true
	}
	completed := make(map[string]bool, len(steps))
	started := make(map[string]bool, len(steps))
	results := make(chan stepResult, len(steps))
	childCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	running := 0
	for len(completed) < len(steps) {
		for running < limit {
			step, ok := nextReadyStep(steps, stepIDs, started, completed)
			if !ok {
				break
			}
			started[step.ID] = true
			running++
			fmt.Fprintf(out, "Running setup step %q: %s\n", step.ID, step.Run)
			go func(step config.SetupStep) {
				results <- stepResult{id: step.ID, err: runShell(childCtx, dir, step.Run, step.ID)}
			}(step)
		}
		if running == 0 {
			return fmt.Errorf("no runnable setup step; check dependency declarations")
		}
		result := <-results
		running--
		if result.err != nil {
			cancel()
			return result.err
		}
		completed[result.id] = true
	}
	return nil
}

func nextReadyStep(steps []config.SetupStep, stepIDs, started, completed map[string]bool) (config.SetupStep, bool) {
	for _, step := range steps {
		if started[step.ID] {
			continue
		}
		ready := true
		for _, dependency := range step.DependsOn {
			if stepIDs[dependency] && !completed[dependency] {
				ready = false
				break
			}
		}
		if ready {
			return step, true
		}
	}
	return config.SetupStep{}, false
}

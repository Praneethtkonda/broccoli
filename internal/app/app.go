package app

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/projectbrocolli/projectbrocolli/internal/config"
	"github.com/projectbrocolli/projectbrocolli/internal/installers"
)

type SetupOptions struct {
	InstallMissing bool
	Yes            bool
	CheckOnly      bool
}

func Setup(ctx context.Context, dir string, out io.Writer, options SetupOptions) error {
	if err := Doctor(ctx, dir, out); err != nil {
		if options.CheckOnly {
			return err
		}
		spec, loadErr := config.Load(dir)
		if loadErr != nil {
			return loadErr
		}
		plans := missingPlans(ctx, spec)
		if len(plans) == 0 {
			return err
		}
		fmt.Fprintln(out, "\nSuggested installation plan:")
		for _, plan := range plans {
			fmt.Fprintf(out, "  %-8s via %-8s %s\n", plan.Tool, plan.Provider, strings.Join(plan.Command, " "))
		}
		if !options.InstallMissing {
			return fmt.Errorf("missing runtimes; rerun with --install-missing to approve this plan")
		}
		if !options.Yes && !confirm(out) {
			return fmt.Errorf("installation cancelled")
		}
		for _, plan := range plans {
			fmt.Fprintf(out, "Installing %s via %s…\n", plan.Tool, plan.Provider)
			if installErr := installers.Execute(ctx, plan, out); installErr != nil {
				return installErr
			}
		}
		if verifyErr := Doctor(ctx, dir, out); verifyErr != nil {
			return verifyErr
		}
	}
	if options.CheckOnly {
		return nil
	}
	spec, err := config.Load(dir)
	if err != nil {
		return err
	}
	if err := runSetupSteps(ctx, dir, out, spec.Setup, 2); err != nil {
		return err
	}
	results := checkRuntimes(ctx, spec.Runtimes)
	locked := make(map[string]string, len(results))
	for _, result := range results {
		if result.err == nil {
			locked[result.name] = result.version
		}
	}
	return config.WriteLock(dir, locked, "local-path")
}

func missingPlans(ctx context.Context, spec config.Spec) []installers.Plan {
	results := checkRuntimes(ctx, spec.Runtimes)
	plans := make([]installers.Plan, 0, len(results))
	for _, result := range results {
		if result.err == nil {
			continue
		}
		if plan, err := installers.BuildPlan(result.name, result.wanted); err == nil {
			plans = append(plans, plan)
		}
	}
	return plans
}

func confirm(out io.Writer) bool {
	fmt.Fprint(out, "Continue with these machine changes? [y/N] ")
	answer, err := bufio.NewReader(os.Stdin).ReadString('\n')
	return err == nil && strings.EqualFold(strings.TrimSpace(answer), "y")
}

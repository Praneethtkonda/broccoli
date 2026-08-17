package app

import (
	"context"
	"fmt"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/projectbrocolli/projectbrocolli/internal/config"
)

const (
	brandStyle   = "\x1b[1;38;5;42m"
	mutedStyle   = "\x1b[38;5;245m"
	successStyle = "\x1b[38;5;42m"
	failureStyle = "\x1b[38;5;196m"
	resetStyle   = "\x1b[0m"
)

type runtimeCheckMsg checkResult

type doctorModel struct {
	ctx          context.Context
	requirements map[string]config.Runtime
	results      map[string]checkResult
	completed    bool
}

func runDoctorDashboard(ctx context.Context, spec config.Spec) error {
	program := tea.NewProgram(doctorModel{
		ctx:          ctx,
		requirements: spec.Runtimes,
		results:      make(map[string]checkResult, len(spec.Runtimes)),
	})
	final, err := program.Run()
	if err != nil {
		return err
	}
	model := final.(doctorModel)
	for _, result := range model.results {
		if result.err != nil {
			return fmt.Errorf("one or more required runtimes are unavailable")
		}
	}
	return nil
}

func (m doctorModel) Init() tea.Cmd {
	commands := make([]tea.Cmd, 0, len(m.requirements))
	for name, requirement := range m.requirements {
		name, requirement := name, requirement
		commands = append(commands, func() tea.Msg {
			return runtimeCheckMsg(checkRuntime(m.ctx, name, requirement.Version))
		})
	}
	return tea.Batch(commands...)
}

func (m doctorModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if result, ok := msg.(runtimeCheckMsg); ok {
		m.results[result.name] = checkResult(result)
		if len(m.results) == len(m.requirements) {
			m.completed = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m doctorModel) View() tea.View {
	names := make([]string, 0, len(m.requirements))
	for name := range m.requirements {
		names = append(names, name)
	}
	sort.Strings(names)

	var view strings.Builder
	view.WriteString("\n  " + brandStyle + "ProjectBrocolli" + resetStyle + "  " + mutedStyle + "environment check" + resetStyle + "\n\n")
	for _, name := range names {
		requirement := m.requirements[name]
		result, ready := m.results[name]
		switch {
		case !ready:
			fmt.Fprintf(&view, "  %s●%s  %-10s %schecking %s%s\n", mutedStyle, resetStyle, name, mutedStyle, requirement.Version, resetStyle)
		case result.err != nil:
			fmt.Fprintf(&view, "  %s✗%s  %-10s %s%s%s\n", failureStyle, resetStyle, name, failureStyle, result.err, resetStyle)
		default:
			fmt.Fprintf(&view, "  %s✓%s  %-10s %s%s%s\n", successStyle, resetStyle, name, mutedStyle, result.version, resetStyle)
		}
	}
	if m.completed {
		view.WriteString("\n  " + mutedStyle + "Checks complete" + resetStyle + "\n")
	} else {
		view.WriteString("\n  " + mutedStyle + "Verifying local toolchain…" + resetStyle + "\n")
	}
	return tea.NewView(view.String())
}

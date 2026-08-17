package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/projectbrocolli/projectbrocolli/internal/app"
)

func main() {
	ctx := context.Background()
	args := os.Args[1:]
	if len(args) == 0 {
		printUsage()
		return
	}

	workDir, err := os.Getwd()
	if err != nil {
		fail(err)
	}

	switch args[0] {
	case "init":
		err = app.Init(workDir, parseInitTemplate(args[1:]))
	case "doctor":
		err = app.Doctor(ctx, workDir, os.Stdout)
	case "setup":
		err = app.Setup(ctx, workDir, os.Stdout, parseSetupOptions(args[1:]))
	case "run":
		if len(args) != 2 {
			fail(fmt.Errorf("usage: brocolli run <command>"))
		}
		err = app.Run(ctx, workDir, args[1])
	case "new":
		if len(args) != 3 {
			fail(fmt.Errorf("usage: brocolli new python-server <directory>"))
		}
		err = app.New(filepath.Join(workDir, args[2]), args[1])
	case "help", "--help", "-h":
		printUsage()
		return
	default:
		// Project-defined commands are available directly: `brocolli dev` is
		// equivalent to `brocolli run dev`.
		err = app.Run(ctx, workDir, args[0])
	}
	if err != nil {
		fail(err)
	}
}

func printUsage() {
	fmt.Fprint(os.Stdout, `ProjectBrocolli - local development environment bootstrapper

Usage:
  brocolli init                       Create a product-spec.json (optionally scaffold source files)
  brocolli doctor                     Check declared runtime requirements
  brocolli setup [--check-only]       Check runtimes and run setup steps
  brocolli setup --install-missing    Confirm and install missing runtimes
  brocolli setup --yes                Skip confirmation with --install-missing
  brocolli run <command>              Run a command from product-spec.json
  brocolli <command>                  Run a project command directly
  brocolli new <template> <path>      Create a bundled starter project

Templates: python-server, python-mcp-server, node-mcp-server,
           node-ts-server, nextjs-app, go-server
`)
}

func parseInitTemplate(args []string) string {
	if len(args) == 0 {
		return ""
	}
	if len(args) != 2 || args[0] != "--template" {
		fail(fmt.Errorf("usage: brocolli init [--template <template|custom>]"))
	}
	return args[1]
}

func parseSetupOptions(args []string) app.SetupOptions {
	options := app.SetupOptions{}
	for _, arg := range args {
		switch arg {
		case "--install-missing":
			options.InstallMissing = true
		case "--yes", "-y":
			options.Yes = true
		case "--check-only":
			options.CheckOnly = true
		default:
			fail(fmt.Errorf("unknown setup option %q", arg))
		}
	}
	return options
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

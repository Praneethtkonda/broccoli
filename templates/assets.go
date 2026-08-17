package templates

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Embed normal directory contents recursively. The explicit .gitignore is
// needed because dot-files are intentionally skipped by directory patterns.
// This also prevents a locally-created Python .venv from becoming an asset.
//
//go:embed python-server python-server/.gitignore python-mcp-server node-mcp-server node-ts-server nextjs-app go-server
var bundled embed.FS

var names = map[string]bool{
	"python-server": true, "python-mcp-server": true, "node-mcp-server": true,
	"node-ts-server": true, "nextjs-app": true, "go-server": true,
}

func Copy(name, target string) error {
	if !names[name] {
		return fmt.Errorf("unknown template %q", name)
	}
	if _, err := os.Stat(target); err == nil {
		return fmt.Errorf("target already exists: %s", target)
	} else if !os.IsNotExist(err) {
		return err
	}
	return copyTemplate(name, target)
}

// CopyIntoEmpty copies a template into an existing empty directory. It is used
// by `brocolli init` after a user chooses to scaffold the current directory.
// A single product-spec.json is tolerated since init writes it before calling
// this function.
func CopyIntoEmpty(name, target string) error {
	if !names[name] {
		return fmt.Errorf("unknown template %q", name)
	}
	entries, err := os.ReadDir(target)
	if err != nil {
		return err
	}
	// Allow exactly one product-spec.json (written by init) or a truly empty dir.
	if len(entries) > 1 {
		return fmt.Errorf("target must be empty to scaffold into it: %s", target)
	}
	if len(entries) == 1 && entries[0].Name() != "product-spec.json" {
		return fmt.Errorf("target must be empty to scaffold into it: %s", target)
	}
	return copyTemplate(name, target)
}

func copyTemplate(name, target string) error {
	root := name
	return fs.WalkDir(bundled, root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return os.MkdirAll(target, 0755)
		}
		destination := filepath.Join(target, rel)
		if filepath.Ext(destination) == ".tmpl" {
			destination = destination[:len(destination)-len(".tmpl")]
		}
		if entry.IsDir() {
			return os.MkdirAll(destination, 0755)
		}
		content, err := bundled.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(destination, content, 0644)
	})
}

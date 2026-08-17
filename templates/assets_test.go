package templates

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCopyAllTemplates(t *testing.T) {
	for name := range names {
		t.Run(name, func(t *testing.T) {
			target := filepath.Join(t.TempDir(), name)
			if err := Copy(name, target); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(target, "product-spec.json")); err != nil {
				t.Fatalf("product spec is missing: %v", err)
			}
			if name == "python-server" {
				if _, err := os.Stat(filepath.Join(target, ".gitignore")); err != nil {
					t.Fatalf("Python gitignore is missing: %v", err)
				}
				if _, err := os.Stat(filepath.Join(target, ".venv")); !os.IsNotExist(err) {
					t.Fatal("local .venv must not be embedded into the template")
				}
			}
			if name == "go-server" {
				if _, err := os.Stat(filepath.Join(target, "go.mod")); err != nil {
					t.Fatalf("Go module is missing: %v", err)
				}
				if _, err := os.Stat(filepath.Join(target, "main.go")); err != nil {
					t.Fatalf("Go server source is missing: %v", err)
				}
			}
		})
	}
}

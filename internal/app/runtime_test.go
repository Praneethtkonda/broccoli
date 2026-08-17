package app

import "testing"

func TestVersionCompatible(t *testing.T) {
	tests := []struct {
		found, wanted string
		want          bool
	}{
		{"Python 3.12.8", "3.12", true},
		{"v22.14.0", "22", true},
		{"go version go1.24.1 windows/amd64", "1.24", true},
		{"Python 3.13.0", "3.12", false},
		{"uv 0.6.0", "latest", true},
	}
	for _, test := range tests {
		if got := versionCompatible(test.found, test.wanted); got != test.want {
			t.Errorf("versionCompatible(%q, %q) = %v, want %v", test.found, test.wanted, got, test.want)
		}
	}
}

func TestSpecForTemplateDoesNotAssumePython(t *testing.T) {
	spec, err := specForTemplate("website", "nextjs-app")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := spec.Runtimes["node"]; !ok {
		t.Fatal("Next.js profile should require Node.js")
	}
	if _, ok := spec.Runtimes["python"]; ok {
		t.Fatal("Next.js profile must not assume Python")
	}
}

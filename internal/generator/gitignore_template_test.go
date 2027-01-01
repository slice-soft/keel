package generator

import (
	"os"
	"strings"
	"testing"
)

// keel run dev starts Air with .air.toml, so a fresh clone needs the file.
func TestGitignoreTemplate_KeepsAirConfig(t *testing.T) {
	content, err := os.ReadFile("templates/project/gitignore.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(content), "\n") {
		if strings.TrimSpace(line) == ".air.toml" {
			t.Fatal(".air.toml must be committed with the project")
		}
	}
}

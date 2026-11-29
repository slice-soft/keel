// Package project detects whether the working directory holds a Keel project.
package project

import (
	"fmt"
	"os"
)

// requiredPaths are the files every Keel project has. internal/ is not one of
// them: `keel new --without-starter-module` does not create it, and git does
// not keep empty directories, so a fresh clone may not have it either. The
// generators create internal/ on demand.
var requiredPaths = []string{"go.mod", "cmd/main.go"}

// Validate returns an error naming the command when the working directory is
// not a Keel project.
func Validate(command string) error {
	for _, path := range requiredPaths {
		if _, err := os.Stat(path); err != nil {
			return fmt.Errorf("%s must be executed inside a Keel project (missing %s)", command, path)
		}
	}
	return nil
}

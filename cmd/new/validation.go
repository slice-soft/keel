package new

import (
	"fmt"
	"strings"
)

func validateProjectName(value string) error {
	name := strings.TrimSpace(value)
	if name == "" {
		return fmt.Errorf("project name cannot be empty")
	}
	if strings.ContainsAny(name, " \t\n\r") {
		return fmt.Errorf("project name cannot contain spaces")
	}
	if strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("project name must not contain '/' or '\\'")
	}
	return nil
}

package generate

import "github.com/slice-soft/keel/internal/project"

const invalidProjectMessage = "keel generate must be executed inside a Keel project"

func validateKeelProject() error {
	return project.Validate("keel generate")
}

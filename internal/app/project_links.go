package app

import "github.com/fdelillo/crm/internal/project"

// ProjectLinks is the application composition of the installed project-link providers.
type ProjectLinks = project.CompositeLinks

// NewProjectLinks composes the installed module providers using the shared project guard.
func NewProjectLinks(providers ...project.CommercialLinks) *ProjectLinks {
	return project.NewCompositeLinks(providers...)
}

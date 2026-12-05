package project

import (
	"uuid"
)

// Store is an stores relevant data concerning the Project service
type Store interface {
	//Adds the project to the store. AddTask returns DuplicateProjectError if a duplicate project id is requested to be added.
	AddProject(project *_project) (*Project, error)

	//Removes the project from the store.
	//RemoveProject returns ProjectNotFoundError if projectId is not found.
	RemoveProject(projectId uuid.UUID) (*Project, error)

	//FindAllProjects returns all projects
	FindAllProjects() ([]Project, error)

	// UpdateProjectDisplayName updates the display name of the task.
	// UpdateProjectDisplayName returns ProjectNotFoundError if projectId is not found.
	UpdateProjectDisplayName(projectId uuid.UUID, displayName string) (string, error)
}

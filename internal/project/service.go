package project

import (
	"uuid"
)

func NewService(store Store) *Service {
	s := &Service{
		store: store,
	}
	return s
}

type Service struct {
	store Store
}

// Adds the project to the store. AddTask returns DuplicateProjectError if a duplicate project id is requested to be added.
func (s *Service) AddProject(project *_project) (*Project, error) {
	t, err := s.store.AddProject(project)
	if err != nil {
		return nil, err
	}
	return t, nil
}

// Removes the project from the store.
// RemoveProject returns ProjectNotFoundError if projectId is not found.
func (s *Service) RemoveProject(projectId uuid.UUID) (*Project, error) {
	t, err := s.store.RemoveProject(projectId)
	if err != nil {
		return nil, err
	}
	return t, nil
}

// FindAllProjects returns all projects
func (s *Service) FindAllProjects() ([]Project, error) {
	t, err := s.store.FindAllProjects()
	if err != nil {
		return nil, err
	}
	return t, nil
}

// UpdateProjectDisplayName updates the display name of the task.
// UpdateProjectDisplayName returns ProjectNotFoundError if projectId is not found.
func (s *Service) UpdateProjectDisplayName(projectId uuid.UUID, displayName string) (string, error) {
	t, err := s.store.UpdateProjectDisplayName(projectId, displayName)
	if err != nil {
		return "", err
	}
	return t, nil
}

package task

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

// AddTask adds the task to the store. AddTask returns ProjectNotFoundError if projectId is not found
// and DuplicateTaskError if a duplicate task id is requested to be added.
func (s *Service) AddTask(projectId uuid.UUID, task *_task) (*Task, error) {
	if err := s.store.AddTask(projectId, task); err != nil {
		return nil, err
	}
	return &task.Task, nil
}

// RemoveTask removes the task from and all dependency links to the removed task from the store.
// RemoveTask returns TaskNotFoundError if taskId is not found.
func (s *Service) RemoveTask(taskId uuid.UUID) (*Task, error) {
	t, err := s.store.RemoveTask(taskId)
	if err != nil {
		return nil, err
	}
	return t, nil
}

// FindAllTasks returns all tasks associated with the projectId.
// FindAllTasks returns ProjectNotFoundError if projectId is not found.
func (s *Service) FindAllTasks(projectId uuid.UUID) ([]Task, error) {
	t, err := s.store.FindAllTasks(projectId)
	if err != nil {
		return nil, err
	}
	return t, nil
}

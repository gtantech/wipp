package task

import (
	"time"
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
// and DuplicateTaskError if a duplicate task id or display name is requested to be added.
func (s *Service) AddTask(projectId uuid.UUID, task *_task) (*Task, error) {
	t, err := s.store.AddTask(projectId, task)
	if err != nil {
		return nil, err
	}
	return t, nil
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

// GetPredecessorTaskNames returns all task names associated with the projectId. The key for the returned map is each element of successorTaskIds.
// GetPredecessorTaskNames returns ProjectNotFoundError if projectId is not found and TaskNotFoundError if taskId is not found.
func (s *Service) GetPredecessorTaskNames(projectId uuid.UUID, successorTaskId []uuid.UUID) (map[uuid.UUID][]string, error) {
	m, err := s.store.GetPredecessorTaskNames(projectId, successorTaskId)
	if err != nil {
		return nil, err
	}
	return m, nil
}

// UpdateTaskDisplayName updates the display name of the task.
// UpdateTaskDisplayName returns TaskNotFoundError if taskId is not found.
func (s *Service) UpdateTaskDisplayName(taskId uuid.UUID, displayName string) (string, error) {
	t, err := s.store.UpdateTaskDisplayName(taskId, displayName)
	if err != nil {
		return "", err
	}
	return t, nil
}

// UpdateTaskDuration updates the duration of the task.
// UpdateTaskDuration returns TaskNotFoundError if taskId is not found.
func (s *Service) UpdateTaskDuration(taskId uuid.UUID, duration time.Duration) (time.Duration, error) {
	t, err := s.store.UpdateTaskDuration(taskId, duration)
	if err != nil {
		return 0, err
	}
	return t, nil
}

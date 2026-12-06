package task

import (
	"time"
	"uuid"
)

// Store is an stores relevant data concerning the Task service
type Store interface {
	//Adds the task to the store. AddTask returns ProjectNotFoundError if projectId is not found
	//and DuplicateTaskError if a duplicate task id or display name is requested to be added.
	AddTask(projectId uuid.UUID, task *Task) (*Task, error)

	//Removes the task from and all dependency links to the removed task from the store.
	//RemoveTask returns TaskNotFoundError if taskId is not found.
	RemoveTask(taskId uuid.UUID) (*Task, error)

	//FindAllTasks returns all tasks associated with the projectId.
	//FindAllTasks returns ProjectNotFoundError if projectId is not found.
	FindAllTasks(projectId uuid.UUID) ([]Task, error)

	//GetPredecessorTaskNames returns all task names associated with the projectId. The key for the returned map is each element of successorTaskIds.
	//GetPredecessorTaskNames returns ProjectNotFoundError if projectId is not found and TaskNotFoundError if taskId is not found.
	GetPredecessorTaskNames(projectId uuid.UUID, successorTaskIds []uuid.UUID) (map[uuid.UUID][]string, error)

	// UpdateTaskDisplayName updates the display name of the task.
	// UpdateTaskDisplayName returns TaskNotFoundError if taskId is not found.
	UpdateTaskDisplayName(taskId uuid.UUID, displayName string) (string, error)

	// UpdateTaskDuration updates the duration of the task.
	// UpdateTaskDuration returns TaskNotFoundError if taskId is not found.
	UpdateTaskDuration(taskId uuid.UUID, duration time.Duration) (time.Duration, error)
}

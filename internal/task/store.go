package task

import (
	"uuid"
)

// Store is an stores relevant data concerning the PDM service
type Store interface {
	//Adds the task to the store. AddTask returns ProjectNotFoundError if projectId is not found
	//and DuplicateTaskError if a duplicate task id is requested to be added.
	AddTask(projectId uuid.UUID, task *_task) (*Task, error)

	//Removes the task from and all dependency links to the removed task from the store.
	//RemoveTask returns TaskNotFoundError if taskId is not found.
	RemoveTask(taskId uuid.UUID) (*Task, error)

	//FindAllTasks returns all tasks associated with the projectId.
	//FindAllTasks returns ProjectNotFoundError if projectId is not found.
	FindAllTasks(projectId uuid.UUID) ([]Task, error)

	//GetPredecessorTaskNames returns all task names associated with the projectId. They key for the returned map is each element of successorTaskIds.
	//GetPredecessorTaskNames returns ProjectNotFoundError if projectId is not found and TaskNotFoundError if taskId is not found.
	GetPredecessorTaskNames(projectId uuid.UUID, successorTaskIds []uuid.UUID) (map[uuid.UUID][]string, error)
}

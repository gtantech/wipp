package project

import (
	"uuid"
)

// Store is an stores relevant data concerning the PDM service
type Store interface {
	//Adds a project to the store.
	//AddProject returns DuplicateProjectError if a duplicate projectId is requested to be added.
	AddProject(project *Project) error

	//RemoveProject removes the project from and all related tasks from the store.
	//RemoveProject returns ProjectNotFoundError if projectId is not found.
	RemoveProject(projectId uuid.UUID) (*Task, error)

	//Adds the task to the store. AddTask returns ProjectNotFoundError if projectId is not found
	//and DuplicateTaskError if a duplicate task id is requested to be added.
	AddTask(projectId uuid.UUID, task *Task) error

	//Removes the task from and all dependency links to the removed task from the store.
	//RemoveTask returns TaskNotFoundError if taskId is not found.
	RemoveTask(taskId uuid.UUID) (*Task, error)

	//FindAllTasks returns all tasks associated with the projectId.
	//FindAllTasks returns ProjectNotFoundError if projectId is not found.
	FindAllTasks(projectId uuid.UUID) ([]Task, error)
}

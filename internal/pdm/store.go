package pdm

import (
	"time"
	"uuid"
)

// Store is an stores relevant data concerning the PDM service
type Store interface {
	//Adds the task to the store. AddTask returns ProjectNotFoundError if projectId is not found
	//and DuplicateTaskError if a duplicate task id is requested to be added.
	AddTask(projectId uuid.UUID, task Task) error

	//Removes the task from and all dependency links to the removed task from the store.
	//RemoveTask returns ProjectNotFoundError if projectId is not found and returns TaskNotFoundError if taskId is not found.
	RemoveTask(projectId uuid.UUID, taskId uuid.UUID) error

	//Removes the dependency between the successor task and predecessor task.
	//RemoveDependency returns TaskNotFoundError if successorTaskId or predecessorTaskId is not found.
	RemoveDependencies(dependencies []SuccessorPredecessorIdPair) error

	//Adds a dependency between the successor task and predecessor task
	//AddDependency returns TaskNotFoundError if successorTaskId or predecessorTaskId is not found.
	AddDependencies(dependencies []SuccessorPredecessorRelationshipIdPair) error

	//FindAllDependencies returns all dependencies associated with a projectId.
	//FindAllDependencies returns ProjectNotFoundError if projectId is not found.
	FindAllDependencies(projectId uuid.UUID) ([]Dependency, error)

	//FindAllActivities returns all activities associated with the projectId.
	//FindAllActivities returns ProjectNotFoundError if projectId is not found.
	FindAllActivities(projectId uuid.UUID) ([]Task, error)

	//FindTaskDuration returns the duration of the taskId.
	//FindTaskDuration returns TaskNotFoundError if taskId is not found.
	FindTaskDuration(taskId uuid.UUID) (time.Duration, error)
}

type Dependency struct {
	Successor    Task
	Predecessor  Task
	Relationship RelationshipType
}

type SuccessorPredecessorIdPair struct {
	SuccessorId   uuid.UUID
	PredecessorId uuid.UUID
}
type SuccessorPredecessorRelationshipIdPair struct {
	SuccessorId   uuid.UUID
	PredecessorId uuid.UUID
	Relationship  RelationshipType
}

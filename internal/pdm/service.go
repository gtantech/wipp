package pdm

import (
	"errors"
	"uuid"

	"github.com/gtantech/pdm"
	"github.com/gtantech/pdm/activity"
	"github.com/gtantech/pdm/enums"
	"github.com/gtantech/pdm/relationship"
)

func New(store Store) *Service {
	s := &Service{
		store:            store,
		projects:         make(map[uuid.UUID]pdm.PDM[Task]),
		activities:       make(map[uuid.UUID]activity.Activity[Task]),
		taskDependencies: make(map[uuid.UUID][]uuid.UUID),
	}
	return s
}

type Service struct {
	store            Store
	projects         map[uuid.UUID]pdm.PDM[Task]
	activities       map[uuid.UUID]activity.Activity[Task]
	taskDependencies map[uuid.UUID][]uuid.UUID
}

// loadPdmFromStore returns ProjectNotFoundError if projectId is not found or CircularDependencyFoundError if a circular dependency is loaded.
func (s *Service) loadPdmFromStore(projectId uuid.UUID, store Store) error {
	project := pdm.New[Task]()

	tasks, err := store.FindAllActivities(projectId)
	if err != nil {
		return err
	}

	for _, task := range tasks {
		a := project.AddActivity(activity.New(task))
		if _, ok := s.activities[task.id]; !ok {
			s.activities[task.id] = a
		}
	}

	dependencies, err := store.FindAllDependencies(projectId)
	if err != nil {
		return err
	}

	for _, dependency := range dependencies {
		predecessor := s.activities[dependency.Predecessor.id]
		successor := s.activities[dependency.Successor.id]
		project.AddDependency(
			predecessor,
			successor,
			relationship.New(enums.RelationshipType(dependency.Relationship)))

		if _, ok := s.taskDependencies[dependency.Successor.id]; !ok {
			s.taskDependencies[dependency.Successor.id] = make([]uuid.UUID, 0)
		}

		s.taskDependencies[dependency.Successor.id] = append(s.taskDependencies[dependency.Successor.id], predecessor.Data().id)
	}

	//check for no circular dependencies
	if err := project.UpdateActivityTimestamps(); err != nil {
		var e *pdm.CycleDetectedError[activity.Activity[Task], relationship.Relationship]
		if errors.As(err, &e) {
			return NewCircularDependencyFoundError(e.Predecessor.Data().id, e.Successor.Data().id)
		}
	}

	s.projects[projectId] = project

	return nil
}

// RemoveProjectFromService returns ProjectNotFoundError if projectId is not found.
func (s *Service) RemoveProjectFromService(projectId uuid.UUID) error {
	project, ok := s.projects[projectId]
	if !ok {
		return NewProjectNotFoundError(projectId)
	}

	for a := range project.Activities() {
		delete(s.activities, a.Data().id)
		delete(s.taskDependencies, a.Data().id)
	}

	delete(s.projects, projectId)

	return nil
}

// AddTask returns ProjectNotFoundError if projectId is not found and returns DuplicateTaskError if caller adds a duplicate task id.
func (s *Service) AddTask(projectId uuid.UUID, task Task) error {
	project, ok := s.projects[projectId]
	if !ok {
		if err := s.loadPdmFromStore(projectId, s.store); err != nil {
			return NewProjectNotFoundError(projectId)
		}
		project, ok = s.projects[projectId]
		if !ok {
			panic("failed to load project from store")
		}
	}
	if _, ok := s.activities[task.id]; !ok {
		s.activities[task.id] = project.AddActivity(activity.New(task))
		s.taskDependencies[task.id] = make([]uuid.UUID, 0)
		if err := s.store.AddTask(projectId, task); err != nil {
			return err
		}
	} else {
		return NewDuplicateTaskError(task.id)
	}
	return nil
}

// AddTask returns ProjectNotFoundError if projectId is not found and TaskNotFoundError if taskId does not exist.
func (s *Service) RemoveTask(projectId uuid.UUID, taskId uuid.UUID) error {
	project, ok := s.projects[projectId]
	if !ok {
		if err := s.loadPdmFromStore(projectId, s.store); err != nil {
			return NewProjectNotFoundError(projectId)
		}
		project, ok = s.projects[projectId]
		if !ok {
			panic("failed to load project from store")
		}
	}
	if _, ok := s.activities[taskId]; ok {
		project.RemoveActivity(s.activities[taskId])
		delete(s.taskDependencies, taskId)
		delete(s.activities, taskId)
		if err := s.store.RemoveTask(projectId, taskId); err != nil {
			return err
		}
	} else {
		return NewTaskNotFoundError(taskId)
	}
	return nil
}

// UpdateDependencies will update a what predecessor task ids are to be associated with a successor task id.
// UpdateDependencies returns ProjectNotFoundError, TaskNotFoundError, and CircularDependencyFoundError.
func (s *Service) UpdateDependencies(projectId uuid.UUID, successorTaskId uuid.UUID, predecessorTaskIds []uuid.UUID) error {
	project, ok := s.projects[projectId]
	if !ok {
		if err := s.loadPdmFromStore(projectId, s.store); err != nil {
			return NewProjectNotFoundError(projectId)
		}
		project, ok = s.projects[projectId]
		if !ok {
			panic("failed to load project from store")
		}
	}

	successor, ok := s.activities[successorTaskId]
	if !ok {
		return NewTaskNotFoundError(successorTaskId)
	}

	//create a map for O(1) access
	trueDependencies := make(map[uuid.UUID]struct{})
	for i := range len(predecessorTaskIds) {
		dependencyId := predecessorTaskIds[i]
		trueDependencies[dependencyId] = struct{}{}
	}

	internalDependencies := make(map[uuid.UUID]struct{})
	for i := range len(s.taskDependencies[successorTaskId]) {
		dependencyId := s.taskDependencies[successorTaskId][i]
		internalDependencies[dependencyId] = struct{}{}
	}

	taskIdToRemove := keysNotInMap(trueDependencies, internalDependencies) //return the keys in internalDependencies that do not exist in trueDependencies to determine what keys to remove
	taskIdToAdd := keysNotInMap(internalDependencies, trueDependencies)    //return the keys in trueDependencies that do not exist in internalDependencies to determine what keys to add

	//update internal cached project

	for k := range taskIdToRemove {
		project.RemoveDependency(s.activities[k], successor)
	}

	for k := range taskIdToAdd {
		project.AddDependency(s.activities[k], successor, relationship.New(enums.FS))
	}

	//check for no circular dependencies
	if err := project.UpdateActivityTimestamps(); err != nil {
		var e *pdm.CycleDetectedError[activity.Activity[Task], relationship.Relationship]
		if errors.As(err, &e) {
			return NewCircularDependencyFoundError(e.Predecessor.Data().id, e.Successor.Data().id)
		}
	}

	//save new state to store
	for k := range taskIdToRemove {
		err := s.store.RemoveDependency(successorTaskId, k)
		if err != nil {
			return err
		}
	}

	for k := range taskIdToAdd {
		err := s.store.AddDependency(successorTaskId, k, FS)
		if err != nil {
			return err
		}
	}

	return nil
}

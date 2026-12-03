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
		store:      store,
		projects:   make(map[uuid.UUID]pdm.PDM[Task]),
		activities: make(map[uuid.UUID]activity.Activity[Task]),
	}
	return s
}

type Service struct {
	store      Store
	projects   map[uuid.UUID]pdm.PDM[Task]
	activities map[uuid.UUID]activity.Activity[Task]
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
			relationship.New(enums.RelationshipType(dependency.Relationship)),
		)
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
	}

	delete(s.projects, projectId)

	return nil
}

// AddExistingTask returns ProjectNotFoundError if projectId is not found, returns DuplicateTaskError if caller adds a duplicate task id, and returns TaskNotFoundError if the task does not exist.
func (s *Service) AddExistingTask(projectId uuid.UUID, taskId uuid.UUID) error {
	project, ok := s.projects[projectId]
	if !ok {
		if err := s.loadPdmFromStore(projectId, s.store); err != nil {
			var e *pdm.CycleDetectedError[activity.Activity[Task], relationship.Relationship]
			if errors.As(err, &e) {
				panic(NewCircularDependencyFoundError(e.Predecessor.Data().id, e.Successor.Data().id))
			}
			return NewProjectNotFoundError(projectId)
		}
		project, ok = s.projects[projectId]
		if !ok {
			panic("failed to load project from store")
		}
	}
	if _, ok := s.activities[taskId]; !ok {
		taskDuration, err := s.store.FindTaskDuration(taskId)
		if err != nil {
			return NewTaskNotFoundError(taskId)
		}
		task := NewTask(taskId, taskDuration)
		s.activities[taskId] = project.AddActivity(activity.New(*task))
	} else {
		return NewDuplicateTaskError(taskId)
	}
	return nil
}

// AddTask returns ProjectNotFoundError if projectId is not found and TaskNotFoundError if taskId does not exist.
func (s *Service) RemoveTask(projectId uuid.UUID, taskId uuid.UUID) error {
	project, ok := s.projects[projectId]
	if !ok {
		if err := s.loadPdmFromStore(projectId, s.store); err != nil {
			var e *pdm.CycleDetectedError[activity.Activity[Task], relationship.Relationship]
			if errors.As(err, &e) {
				panic(NewCircularDependencyFoundError(e.Predecessor.Data().id, e.Successor.Data().id))
			}
			return NewProjectNotFoundError(projectId)
		}
		project, ok = s.projects[projectId]
		if !ok {
			panic("failed to load project from store")
		}
	}
	if _, ok := s.activities[taskId]; ok {
		project.RemoveActivity(s.activities[taskId])
		if err := s.store.RemoveTask(projectId, taskId); err != nil {
			project.AddActivity(s.activities[taskId])
			return err
		}
		delete(s.activities, taskId)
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
			var e *pdm.CycleDetectedError[activity.Activity[Task], relationship.Relationship]
			if errors.As(err, &e) {
				panic(NewCircularDependencyFoundError(e.Predecessor.Data().id, e.Successor.Data().id))
			}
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

	internalPredecessors := make(map[uuid.UUID]struct{})
	internalPredecessorRelationships := make(map[uuid.UUID]relationship.Relationship)
	for predecessor, relationship := range project.IncomingDependencies(s.activities[successorTaskId]) {
		internalPredecessors[predecessor.Data().id] = struct{}{}
		internalPredecessorRelationships[predecessor.Data().id] = relationship
	}

	taskIdToRemove := keysNotInMap(trueDependencies, internalPredecessors) //return the keys in internalDependencies that do not exist in trueDependencies to determine what keys to remove
	taskIdToAdd := keysNotInMap(internalPredecessors, trueDependencies)    //return the keys in trueDependencies that do not exist in internalDependencies to determine what keys to add

	//update internal cached project

	for k := range taskIdToRemove {
		project.RemoveDependency(s.activities[k], successor)
	}

	for k := range taskIdToAdd {
		project.AddDependency(s.activities[k], successor, relationship.New(enums.FS))
	}

	//check for no circular dependencies
	if err := project.UpdateActivityTimestamps(); err != nil {
		for k := range taskIdToAdd {
			project.RemoveDependency(s.activities[k], successor)
		}
		for k := range taskIdToRemove {
			project.AddDependency(s.activities[k], successor, internalPredecessorRelationships[s.activities[k].Data().id])
		}
		var e *pdm.CycleDetectedError[activity.Activity[Task], relationship.Relationship]
		if errors.As(err, &e) {
			return NewCircularDependencyFoundError(e.Predecessor.Data().id, e.Successor.Data().id)
		}
	}

	//save new state to store
	if err := s.store.RemoveDependencies(func() []SuccessorPredecessorIdPair {
		dependencies := []SuccessorPredecessorIdPair{}
		for k := range taskIdToRemove {
			dependencies = append(dependencies, SuccessorPredecessorIdPair{SuccessorId: successorTaskId, PredecessorId: k})
		}
		return dependencies
	}()); err != nil {
		for k := range taskIdToAdd {
			project.RemoveDependency(s.activities[k], successor)
		}
		for k := range taskIdToRemove {
			project.AddDependency(s.activities[k], successor, internalPredecessorRelationships[s.activities[k].Data().id])
		}
		return err
	}

	if err := s.store.AddDependencies(func() []SuccessorPredecessorRelationshipIdPair {
		dependencies := []SuccessorPredecessorRelationshipIdPair{}
		for k := range taskIdToAdd {
			dependencies = append(dependencies, SuccessorPredecessorRelationshipIdPair{SuccessorId: successorTaskId, PredecessorId: k, Relationship: FS})
		}
		return dependencies
	}()); err != nil {
		for k := range taskIdToAdd {
			project.RemoveDependency(s.activities[k], successor)
		}
		for k := range taskIdToRemove {
			project.AddDependency(s.activities[k], successor, internalPredecessorRelationships[s.activities[k].Data().id])
		}
		return err
	}
	return nil
}

// Predecessors will return all predecessor tasks to the successorTaskId
// Predecessors returns ProjectNotFoundError, TaskNotFoundError.
func (s *Service) Predecessors(projectId uuid.UUID, successorTaskId uuid.UUID) ([]Task, error) {
	project, ok := s.projects[projectId]
	if !ok {
		if err := s.loadPdmFromStore(projectId, s.store); err != nil {
			return nil, NewProjectNotFoundError(projectId)
		}
		project, ok = s.projects[projectId]
		if !ok {
			panic("failed to load project from store")
		}
	}

	successor, ok := s.activities[successorTaskId]
	if !ok {
		return nil, NewTaskNotFoundError(successorTaskId)
	}

	predecessors := []Task{}
	for p := range project.IncomingDependencies(successor) {
		predecessors = append(predecessors, p.Data())
	}

	return predecessors, nil
}

// Tasks will return all tasks associated with the project id.
// Tasks returns ProjectNotFoundError.
func (s *Service) Tasks(projectId uuid.UUID) ([]Task, error) {
	project, ok := s.projects[projectId]
	if !ok {
		if err := s.loadPdmFromStore(projectId, s.store); err != nil {
			return nil, NewProjectNotFoundError(projectId)
		}
		project, ok = s.projects[projectId]
		if !ok {
			panic("failed to load project from store")
		}
	}

	tasks := []Task{}
	for a := range project.Activities() {
		tasks = append(tasks, a.Data())
	}

	return tasks, nil
}

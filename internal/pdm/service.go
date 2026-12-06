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
		store: store,
	}
	return s
}

type Service struct {
	store Store
}

// GetPdmFromStore returns ProjectNotFoundError if projectId is not found or CircularDependencyFoundError if a circular dependency is loaded.
func (s *Service) GetPdmFromStore(projectId uuid.UUID, store Store) (pdm.PDM[Task], map[uuid.UUID]activity.Activity[Task], error) {
	project := pdm.New[Task]()
	activities := make(map[uuid.UUID]activity.Activity[Task])

	tasks, err := store.FindAllActivities(projectId)
	if err != nil {
		return nil, nil, err
	}

	for _, task := range tasks {
		a := project.AddActivity(activity.New(task))
		if _, ok := activities[task.id]; !ok {
			activities[task.id] = a
		}
	}

	dependencies, err := store.FindAllDependencies(projectId)
	if err != nil {
		return nil, nil, err
	}

	for _, dependency := range dependencies {
		predecessor := activities[dependency.Predecessor.id]
		successor := activities[dependency.Successor.id]
		project.AddDependency(
			predecessor,
			successor,
			relationship.NewWithLag(enums.RelationshipType(dependency.Relationship), dependency.Lag),
		)
	}

	//check for no circular dependencies
	if err := project.UpdateActivityTimestamps(); err != nil {
		var e *pdm.CycleDetectedError[activity.Activity[Task], relationship.Relationship]
		if errors.As(err, &e) {
			return nil, nil, NewCircularDependencyFoundError(e.Predecessor.Data().id, e.Successor.Data().id)
		}
	}
	return project, activities, nil
}

// UpdateDependencies will update a what predecessor task ids are to be associated with a successor task id.
// UpdateDependencies returns ProjectNotFoundError, TaskNotFoundError, and CircularDependencyFoundError.
func (s *Service) UpdateDependencies(projectId uuid.UUID, successorTaskId uuid.UUID, predecessorTaskIds []uuid.UUID) error {
	project, activities, err := s.GetPdmFromStore(projectId, s.store)
	if err != nil {
		var e *pdm.CycleDetectedError[activity.Activity[Task], relationship.Relationship]
		if errors.As(err, &e) {
			panic(NewCircularDependencyFoundError(e.Predecessor.Data().id, e.Successor.Data().id))
		}
		return NewProjectNotFoundError(projectId)
	}

	successor, ok := activities[successorTaskId]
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
	for predecessor, relationship := range project.IncomingDependencies(activities[successorTaskId]) {
		internalPredecessors[predecessor.Data().id] = struct{}{}
		internalPredecessorRelationships[predecessor.Data().id] = relationship
	}

	taskIdToRemove := keysNotInMap(trueDependencies, internalPredecessors) //return the keys in internalDependencies that do not exist in trueDependencies to determine what keys to remove
	taskIdToAdd := keysNotInMap(internalPredecessors, trueDependencies)    //return the keys in trueDependencies that do not exist in internalDependencies to determine what keys to add

	//update project

	for k := range taskIdToRemove {
		project.RemoveDependency(activities[k], successor)
	}

	for k := range taskIdToAdd {
		project.AddDependency(activities[k], successor, relationship.New(enums.FS))
	}

	//check for no circular dependencies
	if err := project.UpdateActivityTimestamps(); err != nil {
		var e *pdm.CycleDetectedError[activity.Activity[Task], relationship.Relationship]
		if errors.As(err, &e) {
			return NewCircularDependencyFoundError(e.Predecessor.Data().id, e.Successor.Data().id)
		}
	}

	//save new state to store
	if err := s.store.RemoveDependencies(projectId, func() []SuccessorPredecessorIdPair {
		dependencies := []SuccessorPredecessorIdPair{}
		for k := range taskIdToRemove {
			dependencies = append(dependencies, SuccessorPredecessorIdPair{SuccessorId: successorTaskId, PredecessorId: k})
		}
		return dependencies
	}()); err != nil {
		return err
	}

	if err := s.store.AddDependencies(projectId, func() []SuccessorPredecessorRelationshipIdPair {
		dependencies := []SuccessorPredecessorRelationshipIdPair{}
		for k := range taskIdToAdd {
			dependencies = append(dependencies, SuccessorPredecessorRelationshipIdPair{SuccessorId: successorTaskId, PredecessorId: k, Relationship: FS, Lag: 0})
		}
		return dependencies
	}()); err != nil {
		return err
	}
	return nil
}

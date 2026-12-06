package pdm

import (
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/gtantech/pdm/activity"
)

var _ Store = (*mockStore)(nil) //ensures mockStore implements Store at compile time

func newMockStore() *mockStore {
	return &mockStore{}
}

type mockStore struct {
	AddDependenciesCallback     func(projectId uuid.UUID, dependencies []SuccessorPredecessorRelationshipIdPair) error
	FindAllDependenciesCallback func(projectId uuid.UUID) ([]Dependency, error)
	RemoveDependenciesCallback  func(projectId uuid.UUID, dependencies []SuccessorPredecessorIdPair) error
	FindAllActivitiesCallback   func(projectId uuid.UUID) ([]Task, error)
}

// AddDependencies implements [Store].
func (m *mockStore) AddDependencies(projectId uuid.UUID, dependencies []SuccessorPredecessorRelationshipIdPair) error {
	return m.AddDependenciesCallback(projectId, dependencies)
}

// RemoveDependencies implements [Store].
func (m *mockStore) RemoveDependencies(projectId uuid.UUID, dependencies []SuccessorPredecessorIdPair) error {
	return m.RemoveDependenciesCallback(projectId, dependencies)
}

// FindAllActivities implements [Store].
func (m *mockStore) FindAllActivities(projectId uuid.UUID) ([]Task, error) {
	return m.FindAllActivitiesCallback(projectId)
}

// FindAllDependencies implements [Store].
func (m *mockStore) FindAllDependencies(projectId uuid.UUID) ([]Dependency, error) {
	return m.FindAllDependenciesCallback(projectId)
}

func TestUpdateDependencies(t *testing.T) {
	store := newMockStore()
	projectId := uuid.MustParse("a1ce71fe-c0e3-4821-97b2-3a3c6147caaa")
	taskDuration := 5 * time.Minute
	task1 := NewTask(uuid.MustParse("901c9e8f-20f6-4928-98f5-86cddde2e872"), taskDuration)
	task2 := NewTask(uuid.MustParse("60fdae6a-4494-4781-b40a-8a19502cbbdf"), taskDuration)

	store.FindAllActivitiesCallback = func(gotProjectId uuid.UUID) ([]Task, error) {
		if gotProjectId != projectId {
			t.Fatalf("got %v, want %v", gotProjectId, projectId)
		}
		return []Task{*task1, *task2}, nil
	}
	findAllDependenciesCallbackResult := []Dependency{}
	store.FindAllDependenciesCallback = func(gotProjectId uuid.UUID) ([]Dependency, error) {
		if gotProjectId != projectId {
			t.Fatalf("got %v, want %v", gotProjectId, projectId)
		}
		return findAllDependenciesCallbackResult, nil
	}
	store.AddDependenciesCallback = func(gotProjectId uuid.UUID, dependencies []SuccessorPredecessorRelationshipIdPair) error {
		if got, want := gotProjectId, projectId; got != want {
			t.Fatalf("got %v, want %v", got, want)
		}
		if len(dependencies) != 1 {
			t.Fatalf("expected 1 dependency, got %v", len(dependencies))
		}
		if got, want := dependencies[0].PredecessorId, task2.id; got != want {
			t.Fatalf("got %v, want %v", got, want)
		}
		if got, want := dependencies[0].SuccessorId, task1.id; got != want {
			t.Fatalf("got %v, want %v", got, want)
		}
		return nil
	}

	store.RemoveDependenciesCallback = func(gotProjectId uuid.UUID, dependencies []SuccessorPredecessorIdPair) error {
		if got, want := gotProjectId, projectId; got != want {
			t.Fatalf("got %v, want %v", got, want)
		}
		if len(dependencies) != 0 {
			t.Fatalf("expected 0 dependency, got %v", len(dependencies))
		}
		return nil
	}
	service := New(store)

	//test UpdateDependencies does not throw error
	if err := service.UpdateDependencies(projectId, task1.id, []uuid.UUID{task2.id}); err != nil {
		t.Errorf("unexpected error occurred. encountered error: %v", err)
	} else {
		findAllDependenciesCallbackResult = []Dependency{{Successor: *task1, Predecessor: *task2, Relationship: FS}}
	}

	dependencies := []activity.Activity[Task]{}
	project, activities, _ := service.GetPdmFromStore(projectId, store)
	for a := range project.IncomingDependencies(activities[task1.id]) {
		dependencies = append(dependencies, a)
	}

	if len(dependencies) != 1 {
		t.Fatalf("expected 1 dependency, got %v", len(dependencies))
	}

	if got, want := dependencies[0].Data().id, task2.id; got != want {
		t.Errorf("got %v, want %v", got, want)
	}

}

func TestUpdateDependenciesWithCycle(t *testing.T) {
	store := newMockStore()
	projectId := uuid.MustParse("a1ce71fe-c0e3-4821-97b2-3a3c6147caaa")
	taskDuration := 5 * time.Minute
	task1 := NewTask(uuid.MustParse("901c9e8f-20f6-4928-98f5-86cddde2e872"), taskDuration)
	task2 := NewTask(uuid.MustParse("60fdae6a-4494-4781-b40a-8a19502cbbdf"), taskDuration)

	store.FindAllActivitiesCallback = func(gotProjectId uuid.UUID) ([]Task, error) {
		if gotProjectId != projectId {
			t.Fatalf("got %v, want %v", gotProjectId, projectId)
		}
		return []Task{*task1, *task2}, nil
	}
	store.FindAllDependenciesCallback = func(gotProjectId uuid.UUID) ([]Dependency, error) {
		if gotProjectId != projectId {
			t.Fatalf("got %v, want %v", gotProjectId, projectId)
		}
		return []Dependency{{Successor: *task2, Predecessor: *task1, Relationship: FS}}, nil
	}
	store.AddDependenciesCallback = func(gotProjectId uuid.UUID, dependencies []SuccessorPredecessorRelationshipIdPair) error {
		if got, want := gotProjectId, projectId; got != want {
			t.Fatalf("got %v, want %v", got, want)
		}
		if len(dependencies) != 1 {
			t.Fatalf("expected 1 dependency, got %v", len(dependencies))
		}
		if got, want := dependencies[0].PredecessorId, task2.id; got != want {
			t.Fatalf("got %v, want %v", got, want)
		}
		if got, want := dependencies[0].SuccessorId, task1.id; got != want {
			t.Fatalf("got %v, want %v", got, want)
		}
		return nil
	}

	store.RemoveDependenciesCallback = func(gotProjectId uuid.UUID, dependencies []SuccessorPredecessorIdPair) error {
		if got, want := gotProjectId, projectId; got != want {
			t.Fatalf("got %v, want %v", got, want)
		}
		if len(dependencies) != 0 {
			t.Fatalf("expected 0 dependency, got %v", len(dependencies))
		}
		return nil
	}
	service := New(store)

	//test UpdateDependencies does throw error
	if err := service.UpdateDependencies(projectId, task1.id, []uuid.UUID{task2.id}); err == nil {
		t.Fatal("expected error to occurr")
	} else {
		var e *CircularDependencyFoundError
		if !errors.As(err, &e) {
			t.Errorf("expected circular error, got %v", err)
		}
	}
}

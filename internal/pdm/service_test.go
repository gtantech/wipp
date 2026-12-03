package pdm

import (
	"errors"
	"maps"
	"slices"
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
	AddDependenciesCallback     func(dependencies []SuccessorPredecessorRelationshipIdPair) error
	AddTaskCallback             func(projectId uuid.UUID, task Task) error
	FindAllDependenciesCallback func(projectId uuid.UUID) ([]Dependency, error)
	RemoveDependenciesCallback  func(dependencies []SuccessorPredecessorIdPair) error
	RemoveTaskCallback          func(projectId uuid.UUID, taskId uuid.UUID) error
	FindAllActivitiesCallback   func(projectId uuid.UUID) ([]Task, error)
	FindTaskDurationCallback    func(taskId uuid.UUID) (time.Duration, error)
}

// FindTaskDuration implements [Store].
func (m *mockStore) FindTaskDuration(taskId uuid.UUID) (time.Duration, error) {
	return m.FindTaskDurationCallback(taskId)
}

// AddDependencies implements [Store].
func (m *mockStore) AddDependencies(dependencies []SuccessorPredecessorRelationshipIdPair) error {
	return m.AddDependenciesCallback(dependencies)
}

// RemoveDependencies implements [Store].
func (m *mockStore) RemoveDependencies(dependencies []SuccessorPredecessorIdPair) error {
	return m.RemoveDependenciesCallback(dependencies)
}

// FindAllActivities implements [Store].
func (m *mockStore) FindAllActivities(projectId uuid.UUID) ([]Task, error) {
	return m.FindAllActivitiesCallback(projectId)
}

// AddTask implements [Store].
func (m *mockStore) AddTask(projectId uuid.UUID, task Task) error {
	return m.AddTaskCallback(projectId, task)
}

// FindAllDependencies implements [Store].
func (m *mockStore) FindAllDependencies(projectId uuid.UUID) ([]Dependency, error) {
	return m.FindAllDependenciesCallback(projectId)
}

// RemoveTask implements [Store].
func (m *mockStore) RemoveTask(projectId uuid.UUID, taskId uuid.UUID) error {
	return m.RemoveTaskCallback(projectId, taskId)
}

func TestRemoveProjectFromService(t *testing.T) {
	store := newMockStore()
	projectId1 := uuid.MustParse("a1ce71fe-c0e3-4821-97b2-3a3c6147caaa")
	projectId2 := uuid.MustParse("e50252c9-dd99-4f29-b71d-d6100699a4f4")
	taskDuration := 5 * time.Minute
	task1 := NewTask(uuid.MustParse("901c9e8f-20f6-4928-98f5-86cddde2e872"), taskDuration)
	task2 := NewTask(uuid.MustParse("60fdae6a-4494-4781-b40a-8a19502cbbdf"), taskDuration)
	store.FindAllActivitiesCallback = func(gotProjectId uuid.UUID) ([]Task, error) {
		switch gotProjectId {
		case projectId1:
			return []Task{*task1}, nil
		case projectId2:
			return []Task{*task2}, nil
		}
		panic("unknown project id")
	}
	store.FindAllDependenciesCallback = func(gotProjectId uuid.UUID) ([]Dependency, error) {
		return []Dependency{}, nil
	}
	service := New(store)
	service.loadPdmFromStore(projectId1, store)
	service.loadPdmFromStore(projectId2, store)

	if got, want := len(service.activities), 2; got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	if got, want := len(service.projects), 2; got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	service.RemoveProjectFromService(projectId1)

	if got, want := len(service.activities), 1; got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	if got, want := len(service.projects), 1; got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	if _, ok := service.activities[task2.id]; !ok {
		t.Errorf("expected task id %v to exist", task2.id)
	}

	if _, ok := service.projects[projectId2]; !ok {
		t.Errorf("expected project id %v to exist", projectId2)
	}
}

func TestAddTask(t *testing.T) {
	store := newMockStore()
	projectId := uuid.MustParse("a1ce71fe-c0e3-4821-97b2-3a3c6147caaa")
	taskId := uuid.MustParse("901c9e8f-20f6-4928-98f5-86cddde2e872")
	taskDuration := 5 * time.Minute
	store.FindAllActivitiesCallback = func(gotProjectId uuid.UUID) ([]Task, error) {
		if gotProjectId != projectId {
			t.Fatalf("got %v, want %v", gotProjectId, projectId)
		}
		return []Task{}, nil
	}
	store.FindAllDependenciesCallback = func(gotProjectId uuid.UUID) ([]Dependency, error) {
		if gotProjectId != projectId {
			t.Fatalf("got %v, want %v", gotProjectId, projectId)
		}
		return []Dependency{}, nil
	}
	addTaskCallbackCalled := false
	store.AddTaskCallback = func(gotProjectId uuid.UUID, gotTask Task) error {
		addTaskCallbackCalled = true
		if gotProjectId != projectId {
			t.Fatalf("got %v, want %v", gotProjectId, projectId)
		}
		if gotTask.id != taskId {
			t.Fatalf("got %v, want %v", gotTask.id, taskId)
		}
		if gotTask.Duration() != taskDuration {
			t.Fatalf("got %v, want %v", gotTask.Duration(), taskDuration)
		}
		return nil
	}
	service := New(store)

	//test add task does not throw error
	if err := service.AddTask(projectId, *NewTask(taskId, taskDuration)); err != nil {
		t.Errorf("unexpected error occurred")
	}

	//test store.AddTask is called
	if !addTaskCallbackCalled {
		t.Errorf("expected store.AddTask to be called")
	}

	//test add task adds to activity cache
	if !slices.Contains(slices.Collect(maps.Keys(service.activities)), taskId) {
		t.Errorf("activity with id %v not in activity map", taskId)
	}

	//test cache got created properly
	if got, want := service.activities[taskId].Data().id, taskId; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := service.activities[taskId].Data().Duration(), taskDuration; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestRemoveTask(t *testing.T) {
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
		return []Dependency{{Successor: *task1, Predecessor: *task2, Relationship: FS}}, nil
	}
	removeTaskCallbackCalled := false
	store.RemoveTaskCallback = func(gotProjectId, gotTaskId uuid.UUID) error {
		removeTaskCallbackCalled = true
		if gotProjectId != projectId {
			t.Fatalf("got %v, want %v", gotProjectId, projectId)
		}
		if gotTaskId != task1.id {
			t.Fatalf("got %v, want %v", gotTaskId, task1.id)
		}
		return nil
	}

	service := New(store)

	//test remove task does not throw error
	if err := service.RemoveTask(projectId, task1.id); err != nil {
		t.Errorf("unexpected error occurred")
	}

	//test store.RemoveTask is called
	if !removeTaskCallbackCalled {
		t.Errorf("expected store.RemoveTask to be called")
	}

	//test activity map key size is 1 after removal
	if got, want := len(service.activities), 1; got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	//test remove task removes activity from cache
	if slices.Contains(slices.Collect(maps.Keys(service.activities)), task1.id) {
		t.Errorf("unexpected activity with id %v in activity map", task1.id)
	}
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
	store.FindAllDependenciesCallback = func(gotProjectId uuid.UUID) ([]Dependency, error) {
		if gotProjectId != projectId {
			t.Fatalf("got %v, want %v", gotProjectId, projectId)
		}
		return []Dependency{}, nil
	}
	store.AddDependenciesCallback = func(dependencies []SuccessorPredecessorRelationshipIdPair) error {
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

	store.RemoveDependenciesCallback = func(dependencies []SuccessorPredecessorIdPair) error {
		if len(dependencies) != 0 {
			t.Fatalf("expected 0 dependency, got %v", len(dependencies))
		}
		return nil
	}
	service := New(store)

	//test UpdateDependencies does not throw error
	if err := service.UpdateDependencies(projectId, task1.id, []uuid.UUID{task2.id}); err != nil {
		t.Errorf("unexpected error occurred. encountered error: %v", err)
	}

	dependencies := []activity.Activity[Task]{}
	for a := range service.projects[projectId].IncomingDependencies(service.activities[task1.id]) {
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
	store.AddDependenciesCallback = func(dependencies []SuccessorPredecessorRelationshipIdPair) error {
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

	store.RemoveDependenciesCallback = func(dependencies []SuccessorPredecessorIdPair) error {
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

func TestTasks(t *testing.T) {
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
		return []Dependency{}, nil
	}
	service := New(store)

	//test Tasks does not throw error
	tasks, err := service.Tasks(projectId)
	if err != nil {
		t.Fatal("unexpected error to occurr")
	}

	if got, want := len(tasks), 2; got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	if !slices.Contains(tasks, *task1) {
		t.Errorf("slice expected to contain task %v", task1.id)
	}

	if !slices.Contains(tasks, *task2) {
		t.Errorf("slice expected to contain task %v", task2.id)
	}
}

func TestPredecessors(t *testing.T) {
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
	service := New(store)

	//test Predecessors does not throw error
	predecessor, err := service.Predecessors(projectId, task2.id)
	if err != nil {
		t.Fatal("unexpected error to occurr")
	}

	if got, want := len(predecessor), 1; got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	if !slices.Contains(predecessor, *task1) {
		t.Errorf("slice expected to contain task %v", task1.id)
	}

}

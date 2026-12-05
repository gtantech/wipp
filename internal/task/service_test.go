package task

import (
	"fmt"
	"slices"
	"testing"
	"time"
	"uuid"
)

var _ Store = (*mockStore)(nil) //ensures mockStore implements Store at compile time

func newMockStore() *mockStore {
	return &mockStore{}
}

type mockStore struct {
	AddTaskCallback                 func(projectId uuid.UUID, task *_task) (*Task, error)
	FindAllTasksCallback            func(projectId uuid.UUID) ([]Task, error)
	RemoveTaskCallback              func(taskId uuid.UUID) (*Task, error)
	GetPredecessorTaskNamesCallback func(projectId uuid.UUID, successorTaskIds []uuid.UUID) (map[uuid.UUID][]string, error)
	UpdateTaskDisplayNameCallback   func(taskId uuid.UUID, displayName string) (string, error)
	UpdateTaskDurationCallback      func(taskId uuid.UUID, duration time.Duration) (time.Duration, error)
}

// UpdateTaskDisplayName implements [Store].
func (m *mockStore) UpdateTaskDisplayName(taskId uuid.UUID, displayName string) (string, error) {
	return m.UpdateTaskDisplayNameCallback(taskId, displayName)
}

// UpdateTaskDuration implements [Store].
func (m *mockStore) UpdateTaskDuration(taskId uuid.UUID, duration time.Duration) (time.Duration, error) {
	return m.UpdateTaskDurationCallback(taskId, duration)
}

// GetPredecessorTaskNames implements [Store].
func (m *mockStore) GetPredecessorTaskNames(projectId uuid.UUID, successorTaskIds []uuid.UUID) (map[uuid.UUID][]string, error) {
	return m.GetPredecessorTaskNamesCallback(projectId, successorTaskIds)
}

// AddTask implements [Store].
func (m *mockStore) AddTask(projectId uuid.UUID, task *_task) (*Task, error) {
	return m.AddTaskCallback(projectId, task)
}

// FindAllTasks implements [Store].
func (m *mockStore) FindAllTasks(projectId uuid.UUID) ([]Task, error) {
	return m.FindAllTasksCallback(projectId)
}

// RemoveTask implements [Store].
func (m *mockStore) RemoveTask(taskId uuid.UUID) (*Task, error) {
	return m.RemoveTaskCallback(taskId)
}

func TestAddTask(t *testing.T) {
	store := newMockStore()
	projectId := uuid.New()
	taskDisplayName := "test_name"
	taskDuration := 5 * time.Minute
	testTask := NewTask(taskDisplayName, taskDuration)

	store.AddTaskCallback = func(gotProjectId uuid.UUID, task *_task) (*Task, error) {
		if gotProjectId != projectId {
			t.Fatalf("got %v, want %v", gotProjectId, projectId)
		}
		return &task.Task, nil
	}

	s := NewService(store)

	task, err := s.AddTask(projectId, testTask)

	if err != nil {
		t.Fatalf("unexpected error occurred: %v", err)
	}

	if got, want := *task, testTask.Task; got != want {
		t.Errorf("expected %+v, got %+v", got, want)
	}
}

func TestRemoveTask(t *testing.T) {
	store := newMockStore()
	taskDisplayName := "test_name"
	taskDuration := 5 * time.Minute
	testTask := NewTask(taskDisplayName, taskDuration)

	store.RemoveTaskCallback = func(gotTaskId uuid.UUID) (*Task, error) {
		if gotTaskId != testTask.Id {
			t.Fatalf("got %v, want %v", gotTaskId, testTask.Id)
		}
		return &testTask.Task, nil
	}

	s := NewService(store)

	task, err := s.RemoveTask(testTask.Id)

	if err != nil {
		t.Fatalf("unexpected error occurred: %v", err)
	}

	if got, want := *task, testTask.Task; got != want {
		t.Errorf("expected %+v, got %+v", got, want)
	}
}

func TestFindAllTasks(t *testing.T) {
	store := newMockStore()
	projectId := uuid.New()
	tasks := []Task{}
	for i := range 3 {
		tasks = append(tasks, Task{Id: uuid.New(), DisplayName: fmt.Sprintf("test_name_%v", i), Duration: time.Minute * 5})
	}

	store.FindAllTasksCallback = func(gotProjectId uuid.UUID) ([]Task, error) {
		if gotProjectId != projectId {
			t.Fatalf("got %v, want %v", gotProjectId, projectId)
		}
		return tasks, nil
	}

	s := NewService(store)

	tasks, err := s.FindAllTasks(projectId)

	if err != nil {
		t.Fatalf("unexpected error occurred: %v", err)
	}

	if got, want := len(tasks), 3; got != want {
		t.Fatalf("got %v, want %v", got, want)
	}

	for _, task := range tasks {
		if !slices.Contains(tasks, task) {
			t.Errorf("unexpected task: %+v", task)
		}
	}
}

func TestGetPredecessorTaskNames(t *testing.T) {
	store := newMockStore()
	projectId := uuid.New()
	tasks := []Task{}
	for i := range 3 {
		tasks = append(tasks, Task{Id: uuid.New(), DisplayName: fmt.Sprintf("test_name_%v", i), Duration: time.Minute * 5})
	}

	store.GetPredecessorTaskNamesCallback = func(gotProjectId uuid.UUID, successorTaskIds []uuid.UUID) (map[uuid.UUID][]string, error) {
		if gotProjectId != projectId {
			t.Fatalf("got %v, want %v", gotProjectId, projectId)
		}

		if got, want := len(successorTaskIds), 1; got != want {
			t.Fatalf("got %v, want %v", got, want)
		}
		if successorTaskIds[0] != tasks[0].Id {
			t.Fatalf("got %v, want %v", successorTaskIds[0], tasks[0].Id)
		}

		m := make(map[uuid.UUID][]string)

		m[tasks[0].Id] = []string{tasks[1].DisplayName, tasks[2].DisplayName}
		return m, nil
	}

	s := NewService(store)

	predecessorNames, err := s.GetPredecessorTaskNames(projectId, []uuid.UUID{tasks[0].Id})

	if err != nil {
		t.Fatalf("unexpected error occurred: %v", err)
	}

	if got, want := len(predecessorNames), 1; got != want {
		t.Fatalf("got %v, want %v", got, want)
	}

	if got, want := len(predecessorNames[tasks[0].Id]), 2; got != want {
		t.Fatalf("got %v, want %v", got, want)
	}

	for i, task := range predecessorNames[tasks[0].Id] {
		if tasks[i+1].DisplayName != task {
			t.Errorf("unexpected task: %+v", task)
		}
	}
}

func TestUpdateTaskDisplayName(t *testing.T) {
	store := newMockStore()
	taskDisplayName := "test_name"
	taskDuration := 5 * time.Minute
	testTask := NewTask(taskDisplayName, taskDuration)

	store.UpdateTaskDisplayNameCallback = func(taskId uuid.UUID, displayName string) (string, error) {
		if taskId != testTask.Id {
			t.Fatalf("got %v, want %v", taskId, testTask.Id)
		}
		if displayName != testTask.DisplayName {
			t.Fatalf("got %v, want %v", displayName, testTask.DisplayName)
		}
		return displayName, nil
	}

	s := NewService(store)

	name, err := s.UpdateTaskDisplayName(testTask.Id, testTask.DisplayName)

	if err != nil {
		t.Fatalf("unexpected error occurred: %v", err)
	}

	if got, want := name, testTask.DisplayName; got != want {
		t.Errorf("expected %+v, got %+v", got, want)
	}
}

func TestUpdateTaskDuration(t *testing.T) {
	store := newMockStore()
	taskDisplayName := "test_name"
	taskDuration := 5 * time.Minute
	testTask := NewTask(taskDisplayName, taskDuration)

	store.UpdateTaskDurationCallback = func(taskId uuid.UUID, duration time.Duration) (time.Duration, error) {
		if taskId != testTask.Id {
			t.Fatalf("got %v, want %v", taskId, testTask.Id)
		}
		if duration != testTask.Duration {
			t.Fatalf("got %v, want %v", duration, testTask.Duration)
		}
		return duration, nil
	}

	s := NewService(store)

	duration, err := s.UpdateTaskDuration(testTask.Id, testTask.Duration)

	if err != nil {
		t.Fatalf("unexpected error occurred: %v", err)
	}

	if got, want := duration, testTask.Duration; got != want {
		t.Errorf("expected %+v, got %+v", got, want)
	}
}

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
	AddTaskCallback                 func(projectId uuid.UUID, task *Task) (*Task, error)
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
func (m *mockStore) AddTask(projectId uuid.UUID, task *Task) (*Task, error) {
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

	store.AddTaskCallback = func(gotProjectId uuid.UUID, task *Task) (*Task, error) {
		if gotProjectId != projectId {
			t.Fatalf("got %v, want %v", gotProjectId, projectId)
		}
		return task, nil
	}

	s := NewService(store)

	task, err := s.AddTask(projectId, testTask)

	if err != nil {
		t.Fatalf("unexpected error occurred: %v", err)
	}

	if got, want := task, testTask; got != want {
		t.Errorf("expected %+v, got %+v", got, want)
	}
}

func TestRemoveTask(t *testing.T) {
	store := newMockStore()
	taskDisplayName := "test_name"
	taskDuration := 5 * time.Minute
	testTask := NewTask(taskDisplayName, taskDuration)

	store.RemoveTaskCallback = func(gotTaskId uuid.UUID) (*Task, error) {
		if gotTaskId != testTask.fields.Id {
			t.Fatalf("got %v, want %v", gotTaskId, testTask.fields.Id)
		}
		return testTask, nil
	}

	s := NewService(store)

	task, err := s.RemoveTask(testTask.fields.Id)

	if err != nil {
		t.Fatalf("unexpected error occurred: %v", err)
	}

	if got, want := task, testTask; got != want {
		t.Errorf("expected %+v, got %+v", got, want)
	}
}

func TestFindAllTasks(t *testing.T) {
	store := newMockStore()
	projectId := uuid.New()
	tasks := []Task{}
	for i := range 3 {
		tasks = append(tasks, Task{fields: &_task{Id: uuid.New(), DisplayName: fmt.Sprintf("test_name_%v", i), Duration: time.Minute * 5}})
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
		tasks = append(tasks, Task{fields: &_task{Id: uuid.New(), DisplayName: fmt.Sprintf("test_name_%v", i), Duration: time.Minute * 5}})
	}

	store.GetPredecessorTaskNamesCallback = func(gotProjectId uuid.UUID, successorTaskIds []uuid.UUID) (map[uuid.UUID][]string, error) {
		if gotProjectId != projectId {
			t.Fatalf("got %v, want %v", gotProjectId, projectId)
		}

		if got, want := len(successorTaskIds), 1; got != want {
			t.Fatalf("got %v, want %v", got, want)
		}
		if successorTaskIds[0] != tasks[0].fields.Id {
			t.Fatalf("got %v, want %v", successorTaskIds[0], tasks[0].fields.Id)
		}

		m := make(map[uuid.UUID][]string)

		m[tasks[0].fields.Id] = []string{tasks[1].fields.DisplayName, tasks[2].fields.DisplayName}
		return m, nil
	}

	s := NewService(store)

	predecessorNames, err := s.GetPredecessorTaskNames(projectId, []uuid.UUID{tasks[0].fields.Id})

	if err != nil {
		t.Fatalf("unexpected error occurred: %v", err)
	}

	if got, want := len(predecessorNames), 1; got != want {
		t.Fatalf("got %v, want %v", got, want)
	}

	if got, want := len(predecessorNames[tasks[0].fields.Id]), 2; got != want {
		t.Fatalf("got %v, want %v", got, want)
	}

	for i, task := range predecessorNames[tasks[0].fields.Id] {
		if tasks[i+1].fields.DisplayName != task {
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
		if taskId != testTask.fields.Id {
			t.Fatalf("got %v, want %v", taskId, testTask.fields.Id)
		}
		if displayName != testTask.fields.DisplayName {
			t.Fatalf("got %v, want %v", displayName, testTask.fields.DisplayName)
		}
		return displayName, nil
	}

	s := NewService(store)

	name, err := s.UpdateTaskDisplayName(testTask.fields.Id, testTask.fields.DisplayName)

	if err != nil {
		t.Fatalf("unexpected error occurred: %v", err)
	}

	if got, want := name, testTask.fields.DisplayName; got != want {
		t.Errorf("expected %+v, got %+v", got, want)
	}
}

func TestUpdateTaskDuration(t *testing.T) {
	store := newMockStore()
	taskDisplayName := "test_name"
	taskDuration := 5 * time.Minute
	testTask := NewTask(taskDisplayName, taskDuration)

	store.UpdateTaskDurationCallback = func(taskId uuid.UUID, duration time.Duration) (time.Duration, error) {
		if taskId != testTask.fields.Id {
			t.Fatalf("got %v, want %v", taskId, testTask.fields.Id)
		}
		if duration != testTask.fields.Duration {
			t.Fatalf("got %v, want %v", duration, testTask.fields.Duration)
		}
		return duration, nil
	}

	s := NewService(store)

	duration, err := s.UpdateTaskDuration(testTask.fields.Id, testTask.fields.Duration)

	if err != nil {
		t.Fatalf("unexpected error occurred: %v", err)
	}

	if got, want := duration, testTask.fields.Duration; got != want {
		t.Errorf("expected %+v, got %+v", got, want)
	}
}

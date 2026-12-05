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
	AddTaskCallback      func(projectId uuid.UUID, task *_task) (*Task, error)
	FindAllTasksCallback func(projectId uuid.UUID) ([]Task, error)
	RemoveTaskCallback   func(taskId uuid.UUID) (*Task, error)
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

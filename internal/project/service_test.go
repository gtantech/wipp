package project

import (
	"fmt"
	"slices"
	"testing"
	"uuid"
)

var _ Store = (*mockStore)(nil) //ensures mockStore implements Store at compile time

func newMockStore() *mockStore {
	return &mockStore{}
}

type mockStore struct {
	AddProjectCallback               func(project *_project) (*Project, error)
	FindAllProjectsCallback          func() ([]Project, error)
	RemoveProjectCallback            func(projectId uuid.UUID) (*Project, error)
	UpdateProjectDisplayNameCallback func(projectId uuid.UUID, displayName string) (string, error)
}

// AddProject implements [Store].
func (m *mockStore) AddProject(project *_project) (*Project, error) {
	return m.AddProjectCallback(project)
}

// FindAllProjects implements [Store].
func (m *mockStore) FindAllProjects() ([]Project, error) {
	return m.FindAllProjectsCallback()
}

// RemoveProject implements [Store].
func (m *mockStore) RemoveProject(projectId uuid.UUID) (*Project, error) {
	return m.RemoveProjectCallback(projectId)
}

// UpdateProjectDisplayName implements [Store].
func (m *mockStore) UpdateProjectDisplayName(projectId uuid.UUID, displayName string) (string, error) {
	return m.UpdateProjectDisplayNameCallback(projectId, displayName)
}

func TestProjectTask(t *testing.T) {
	store := newMockStore()
	projectDisplayName := "test_name"
	testProject := NewProject(projectDisplayName)

	store.AddProjectCallback = func(task *_project) (*Project, error) {
		if task.Id != testProject.Id {
			t.Fatalf("got %v, want %v", task.Id, testProject.Id)
		}
		return &task.Project, nil
	}

	s := NewService(store)

	p, err := s.AddProject(testProject)

	if err != nil {
		t.Fatalf("unexpected error occurred: %v", err)
	}

	if got, want := *p, testProject.Project; got != want {
		t.Errorf("expected %+v, got %+v", got, want)
	}
}

func TestRemoveProject(t *testing.T) {
	store := newMockStore()
	projectDisplayName := "test_name"
	testProject := NewProject(projectDisplayName)

	store.RemoveProjectCallback = func(gotProjectId uuid.UUID) (*Project, error) {
		if gotProjectId != testProject.Id {
			t.Fatalf("got %v, want %v", gotProjectId, testProject.Id)
		}
		return &testProject.Project, nil

	}

	s := NewService(store)

	task, err := s.RemoveProject(testProject.Id)

	if err != nil {
		t.Fatalf("unexpected error occurred: %v", err)
	}

	if got, want := *task, testProject.Project; got != want {
		t.Errorf("expected %+v, got %+v", got, want)
	}
}

func TestFindAllTasks(t *testing.T) {
	store := newMockStore()
	projects := []Project{}
	for i := range 3 {
		projects = append(projects, Project{Id: uuid.New(), DisplayName: fmt.Sprintf("test_name_%v", i)})
	}

	store.FindAllProjectsCallback = func() ([]Project, error) {
		return projects, nil
	}

	s := NewService(store)

	projects, err := s.FindAllProjects()

	if err != nil {
		t.Fatalf("unexpected error occurred: %v", err)
	}

	if got, want := len(projects), 3; got != want {
		t.Fatalf("got %v, want %v", got, want)
	}

	for _, task := range projects {
		if !slices.Contains(projects, task) {
			t.Errorf("unexpected task: %+v", task)
		}
	}
}

func TestUpdateProjectDisplayName(t *testing.T) {
	store := newMockStore()
	projectDisplayName := "test_name"
	testProject := NewProject(projectDisplayName)

	store.UpdateProjectDisplayNameCallback = func(projectId uuid.UUID, displayName string) (string, error) {
		if projectId != testProject.Id {
			t.Fatalf("got %v, want %v", projectId, testProject.Id)
		}
		if displayName != testProject.DisplayName {
			t.Fatalf("got %v, want %v", displayName, testProject.DisplayName)
		}
		return displayName, nil
	}

	s := NewService(store)

	name, err := s.UpdateProjectDisplayName(testProject.Id, testProject.DisplayName)

	if err != nil {
		t.Fatalf("unexpected error occurred: %v", err)
	}

	if got, want := name, testProject.DisplayName; got != want {
		t.Errorf("expected %+v, got %+v", got, want)
	}
}

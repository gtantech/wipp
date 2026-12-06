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
	AddProjectCallback               func(project *Project) (*Project, error)
	FindAllProjectsCallback          func() ([]Project, error)
	RemoveProjectCallback            func(projectId uuid.UUID) (*Project, error)
	UpdateProjectDisplayNameCallback func(projectId uuid.UUID, displayName string) (string, error)
}

// AddProject implements [Store].
func (m *mockStore) AddProject(project *Project) (*Project, error) {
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

	store.AddProjectCallback = func(task *Project) (*Project, error) {
		if task.fields.Id != testProject.fields.Id {
			t.Fatalf("got %v, want %v", task.fields.Id, testProject.fields.Id)
		}
		return task, nil
	}

	s := NewService(store)

	p, err := s.AddProject(testProject)

	if err != nil {
		t.Fatalf("unexpected error occurred: %v", err)
	}

	if got, want := p, testProject; got != want {
		t.Errorf("expected %+v, got %+v", got, want)
	}
}

func TestRemoveProject(t *testing.T) {
	store := newMockStore()
	projectDisplayName := "test_name"
	testProject := NewProject(projectDisplayName)

	store.RemoveProjectCallback = func(gotProjectId uuid.UUID) (*Project, error) {
		if gotProjectId != testProject.fields.Id {
			t.Fatalf("got %v, want %v", gotProjectId, testProject.fields.Id)
		}
		return testProject, nil

	}

	s := NewService(store)

	task, err := s.RemoveProject(testProject.fields.Id)

	if err != nil {
		t.Fatalf("unexpected error occurred: %v", err)
	}

	if got, want := task, testProject; got != want {
		t.Errorf("expected %+v, got %+v", got, want)
	}
}

func TestFindAllTasks(t *testing.T) {
	store := newMockStore()
	projects := []Project{}
	for i := range 3 {
		projects = append(projects, Project{fields: &_project{Id: uuid.New(), DisplayName: fmt.Sprintf("test_name_%v", i)}})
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
		if projectId != testProject.fields.Id {
			t.Fatalf("got %v, want %v", projectId, testProject.fields.Id)
		}
		if displayName != testProject.fields.DisplayName {
			t.Fatalf("got %v, want %v", displayName, testProject.fields.DisplayName)
		}
		return displayName, nil
	}

	s := NewService(store)

	name, err := s.UpdateProjectDisplayName(testProject.fields.Id, testProject.fields.DisplayName)

	if err != nil {
		t.Fatalf("unexpected error occurred: %v", err)
	}

	if got, want := name, testProject.fields.DisplayName; got != want {
		t.Errorf("expected %+v, got %+v", got, want)
	}
}

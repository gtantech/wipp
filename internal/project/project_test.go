package project

import (
	"testing"
	"uuid"
)

func TestNewProject(t *testing.T) {
	projectName := "test_name"
	task := NewProject(projectName)

	if got, want := task.Id, uuid.Nil(); got == want {
		t.Errorf("got %v, do not want %v", got, want)
	}

	if got, want := task.DisplayName, projectName; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

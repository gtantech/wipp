package project

import (
	"fmt"
	"testing"
	"uuid"
)

func TestProjectNotFoundError(t *testing.T) {
	projectId := uuid.Max()
	e := NewProjectNotFoundError(projectId)
	if got, want := e.Id, projectId; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	errMsg := fmt.Sprintf("Project not found for id: %v", projectId)
	if got, want := e.Message, errMsg; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := e.Error(), errMsg; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDuplicateProjectError(t *testing.T) {
	projectId := uuid.Max()
	e := NewDuplicateProjectError(projectId)
	if got, want := e.Id, projectId; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	errMsg := fmt.Sprintf("Project already exists for id: %v", projectId)
	if got, want := e.Message, errMsg; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := e.Error(), errMsg; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

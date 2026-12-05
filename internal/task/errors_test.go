package task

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

func TestTaskNotFoundError(t *testing.T) {
	taskId := uuid.Max()
	e := NewTaskNotFoundError(taskId)
	if got, want := e.Id, taskId; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	errMsg := fmt.Sprintf("Task not found for id: %v", taskId)
	if got, want := e.Message, errMsg; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := e.Error(), errMsg; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDuplicateTaskError(t *testing.T) {
	taskId := uuid.Max()
	e := NewDuplicateTaskError(taskId)
	if got, want := e.Id, taskId; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	errMsg := fmt.Sprintf("Task already exists for id: %v", taskId)
	if got, want := e.Message, errMsg; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := e.Error(), errMsg; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

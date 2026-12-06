package project

import (
	"testing"
	"uuid"
)

func TestNewProject(t *testing.T) {
	projectName := "test_name"
	task := NewProject(projectName)

	task2 := NewProjectWithId(task.fields.Id, projectName)

	if *task.Fields() != *task2.Fields() {
		t.Errorf("got %+v, want %+v", *task2, *task)
	}

	if got, want := task.fields.Id, uuid.Nil(); got == want {
		t.Errorf("got %v, do not want %v", got, want)
	}

	if got, want := task.fields.DisplayName, projectName; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestFields(t *testing.T) {
	projectName := "test_name"
	project := NewProject(projectName)

	if project.Fields() != project.fields {
		t.Fatalf("got %+v, want %+v", project.Fields(), project.fields)
	}
}

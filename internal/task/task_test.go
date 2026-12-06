package task

import (
	"testing"
	"time"
	"uuid"
)

func TestNewTask(t *testing.T) {
	taskName := "test_name"
	taskDuration := 5 * time.Minute
	task := NewTask(taskName, taskDuration)

	task2 := NewTaskWithId(task.fields.Id, taskName, taskDuration)

	if *task.Fields() != *task2.Fields() {
		t.Errorf("got %+v, want %+v", task2, task)
	}

	if got, want := task.fields.Id, uuid.Nil(); got == want {
		t.Errorf("got %v, do not want %v", got, want)
	}

	if got, want := task.fields.Duration, taskDuration; got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	if got, want := task.fields.DisplayName, taskName; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestFields(t *testing.T) {

	taskName := "test_name"
	taskDuration := 5 * time.Minute
	task := NewTask(taskName, taskDuration)

	if task.Fields() != task.fields {
		t.Fatalf("got %+v, want %+v", task.Fields(), task.fields)
	}
}

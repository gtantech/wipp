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

	if got, want := task.Id, uuid.Nil(); got == want {
		t.Errorf("got %v, do not want %v", got, want)
	}

	if got, want := task.Duration, taskDuration; got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	if got, want := task.DisplayName, taskName; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

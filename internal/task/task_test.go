package task

import (
	"testing"
	"time"
	"uuid"
)

func TestNewTask(t *testing.T) {
	taskId := uuid.Max()
	taskName := "test_name"
	taskDuration := 5 * time.Minute
	task := NewTask(taskId, taskName, taskDuration)

	if got, want := task.Id, taskId; got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	if got, want := task.Duration, taskDuration; got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	if got, want := task.DisplayName, taskName; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

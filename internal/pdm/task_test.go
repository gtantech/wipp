package pdm

import (
	"testing"
	"time"
	"uuid"
)

func TestNewTask(t *testing.T) {
	taskId := uuid.Max()
	taskDuration := 5 * time.Minute
	task := NewTask(taskId, taskDuration)

	if got, want := task.id, taskId; got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	if got, want := task.Duration(), taskDuration; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

package task

import (
	"time"
	"uuid"
)

type Task struct {
	Id          uuid.UUID
	Duration    time.Duration
	DisplayName string
}

func NewTask(id uuid.UUID, displayName string, duration time.Duration) *Task {
	return &Task{Id: id, Duration: duration, DisplayName: displayName}
}

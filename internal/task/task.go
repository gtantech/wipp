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

func NewTask(displayName string, duration time.Duration) *_task {
	id := uuid.NewV7()
	return &_task{Id: id, Duration: duration, DisplayName: displayName}
}

type _task struct {
	Task
}

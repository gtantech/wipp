package task

import (
	"time"
	"uuid"
)

type Task struct {
	fields *_task
}

func (t *Task) Fields() *_task {
	return t.fields
}

func NewTask(displayName string, duration time.Duration) *Task {
	id := uuid.NewV7()
	return NewTaskWithId(id, displayName, duration)
}

func NewTaskWithId(id uuid.UUID, displayName string, duration time.Duration) *Task {
	return &Task{fields: &_task{Id: id, Duration: duration, DisplayName: displayName}}
}

type _task struct {
	Id          uuid.UUID
	Duration    time.Duration
	DisplayName string
}

package pdm

import (
	"time"
	"uuid"

	"github.com/gtantech/pdm/activity"
)

type Task struct {
	id uuid.UUID
	activity.Data
}

func NewTask(id uuid.UUID, duration time.Duration) *Task {
	return &Task{id: id, Data: activity.NewData(duration)}
}

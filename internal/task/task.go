package project

import (
	"time"
	"uuid"
)

type Task struct {
	Id          uuid.UUID
	Duration    time.Duration
	DisplayName string
}

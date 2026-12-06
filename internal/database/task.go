package database

import (
	"time"
	"uuid"

	sqlitedb "github.com/gtantech/wipp/internal/database/sqlite"
	"github.com/gtantech/wipp/internal/task"
)

var _ task.Store = (*TaskStoreSqliteBridge)(nil) //ensures TaskStoreSqliteBridge implements task.Store at compile time

func NewTaskStoreSqliteBridge(queries *sqlitedb.Queries) *TaskStoreSqliteBridge {
	return &TaskStoreSqliteBridge{queries: queries}
}

type TaskStoreSqliteBridge struct {
	queries *sqlitedb.Queries
}

// AddTask implements [task.Store].
func (t *TaskStoreSqliteBridge) AddTask(projectId uuid.UUID, task *task.Task) (*task.Task, error) {
	panic("unimplemented")
}

// FindAllTasks implements [task.Store].
func (t *TaskStoreSqliteBridge) FindAllTasks(projectId uuid.UUID) ([]task.Task, error) {
	panic("unimplemented")
}

// GetPredecessorTaskNames implements [task.Store].
func (t *TaskStoreSqliteBridge) GetPredecessorTaskNames(projectId uuid.UUID, successorTaskIds []uuid.UUID) (map[uuid.UUID][]string, error) {
	panic("unimplemented")
}

// RemoveTask implements [task.Store].
func (t *TaskStoreSqliteBridge) RemoveTask(taskId uuid.UUID) (*task.Task, error) {
	panic("unimplemented")
}

// UpdateTaskDisplayName implements [task.Store].
func (t *TaskStoreSqliteBridge) UpdateTaskDisplayName(taskId uuid.UUID, displayName string) (string, error) {
	panic("unimplemented")
}

// UpdateTaskDuration implements [task.Store].
func (t *TaskStoreSqliteBridge) UpdateTaskDuration(taskId uuid.UUID, duration time.Duration) (time.Duration, error) {
	panic("unimplemented")
}

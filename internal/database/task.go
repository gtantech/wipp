package database

import (
	"context"
	"database/sql"
	"errors"
	"time"
	"uuid"

	sqlitedb "github.com/gtantech/wipp/internal/database/sqlite"
	"github.com/gtantech/wipp/internal/task"
	"modernc.org/sqlite"
)

var _ task.Store = (*TaskStoreSqliteBridge)(nil) //ensures TaskStoreSqliteBridge implements task.Store at compile time

func NewTaskStoreSqliteBridge(queries *sqlitedb.Queries) *TaskStoreSqliteBridge {
	return &TaskStoreSqliteBridge{queries: queries}
}

type TaskStoreSqliteBridge struct {
	queries *sqlitedb.Queries
}

// AddTask implements [task.Store].
func (t *TaskStoreSqliteBridge) AddTask(projectId uuid.UUID, tk *task.Task) (*task.Task, error) {
	taskFields := tk.Fields()
	result, err := t.queries.InsertActivity(context.Background(), sqlitedb.InsertActivityParams{ID: taskFields.Id.String(), ProjectID: projectId.String(), DispName: taskFields.DisplayName, Duration: int64(taskFields.Duration)})
	if err != nil {
		var sqliteErr *sqlite.Error
		if errors.As(err, &sqliteErr) {
			if sqliteErr.Code() == sqlitedb.CONSTRAINT_PRIMARYKEY_ERR_CODE || sqliteErr.Code() == sqlitedb.CONSTRAINT_UNIQUE_ERR_CODE {
				return nil, task.NewDuplicateTaskError(taskFields.Id)
			}
			if sqliteErr.Code() == sqlitedb.CONSTRAINT_FOREIGNKEY_ERR_CODE {
				return nil, task.NewProjectNotFoundError(projectId)
			}
		}
		panic(err)
	}
	return task.NewTaskWithId(uuid.MustParse(result.ID), result.DispName, time.Duration(result.Duration)), nil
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
// Removes the task from and all dependency links to the removed task from the store.
// RemoveTask returns TaskNotFoundError if taskId is not found.
func (t *TaskStoreSqliteBridge) RemoveTask(taskId uuid.UUID) (*task.Task, error) {
	result, err := t.queries.DeleteActivityById(context.Background(), taskId.String())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, task.NewTaskNotFoundError(taskId)
		}
	}
	return task.NewTaskWithId(uuid.MustParse(result.ID), result.DispName, time.Duration(result.Duration)), nil
}

// UpdateTaskDisplayName implements [task.Store].
func (t *TaskStoreSqliteBridge) UpdateTaskDisplayName(taskId uuid.UUID, displayName string) (string, error) {
	panic("unimplemented")
}

// UpdateTaskDuration implements [task.Store].
func (t *TaskStoreSqliteBridge) UpdateTaskDuration(taskId uuid.UUID, duration time.Duration) (time.Duration, error) {
	panic("unimplemented")
}

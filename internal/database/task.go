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
// Adds the task to the store. AddTask returns ProjectNotFoundError if projectId is not found
// and DuplicateTaskError if a duplicate task id or display name is requested to be added.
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
// FindAllTasks returns all tasks associated with the projectId.
// FindAllTasks returns ProjectNotFoundError if projectId is not found.
func (t *TaskStoreSqliteBridge) FindAllTasks(projectId uuid.UUID) ([]task.Task, error) {
	results, err := t.queries.FindAllActivitiesByProject(context.Background(), projectId.String())
	if err != nil {
		panic(err)
	}
	if len(results) == 0 {
		if _, pErr := t.queries.FindProjectById(context.Background(), projectId.String()); errors.Is(pErr, sql.ErrNoRows) {
			return nil, task.NewProjectNotFoundError(projectId)
		}
	}
	tasks := make([]task.Task, len(results))

	for i, tk := range results {
		tasks[i] = *task.NewTaskWithId(uuid.MustParse(tk.ID), tk.DispName, time.Duration(tk.Duration))
	}
	return tasks, nil
}

// GetPredecessorTaskNames implements [task.Store].
// GetPredecessorTaskNames returns all task names associated with the projectId. The key for the returned map is each element of successorTaskIds.
// GetPredecessorTaskNames returns ProjectNotFoundError if projectId is not found and TaskNotFoundError if taskId is not found.
func (t *TaskStoreSqliteBridge) GetPredecessorTaskNames(projectId uuid.UUID, successorTaskIds []uuid.UUID) (map[uuid.UUID][]string, error) {
	_, err := t.queries.FindProjectById(context.Background(), projectId.String())
	if errors.Is(err, sql.ErrNoRows) {
		return nil, task.NewProjectNotFoundError(projectId)
	}

	successorResult, err := t.FindAllTasks(projectId)
	if err != nil {
		return nil, err
	}
	successorsMap := make(map[uuid.UUID]struct{})
	for _, sr := range successorResult {
		successorsMap[sr.Fields().Id] = struct{}{}
	}

	for _, successorId := range successorTaskIds {
		if _, ok := successorsMap[successorId]; !ok {
			return nil, task.NewTaskNotFoundError(successorId)
		}
	}

	predecessorsMap := make(map[uuid.UUID][]string)
	for _, id := range successorTaskIds {
		predecessorsMap[id] = []string{}
	}
	result, err := t.queries.FindAllPredecessorNamesByProjectId(context.Background(), projectId.String())
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
	}
	for _, dependency := range result {
		id := uuid.MustParse(dependency.SuccessorActivityID)
		if _, ok := predecessorsMap[id]; ok {
			predecessorsMap[id] = append(predecessorsMap[id], dependency.PredecessorActivityName)
		}
	}
	return predecessorsMap, nil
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
// UpdateTaskDisplayName updates the display name of the task.
// UpdateTaskDisplayName returns TaskNotFoundError if taskId is not found.
func (t *TaskStoreSqliteBridge) UpdateTaskDisplayName(taskId uuid.UUID, displayName string) (string, error) {
	result, err := t.queries.UpdateActivityName(context.Background(), sqlitedb.UpdateActivityNameParams{ID: taskId.String(), DispName: displayName})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", task.NewTaskNotFoundError(taskId)
		}
	}
	return result.DispName, nil
}

// UpdateTaskDuration implements [task.Store].
// UpdateTaskDuration updates the duration of the task.
// UpdateTaskDuration returns TaskNotFoundError if taskId is not found.
func (t *TaskStoreSqliteBridge) UpdateTaskDuration(taskId uuid.UUID, duration time.Duration) (time.Duration, error) {
	result, err := t.queries.UpdateActivityDuration(context.Background(), sqlitedb.UpdateActivityDurationParams{ID: taskId.String(), Duration: int64(duration)})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, task.NewTaskNotFoundError(taskId)
		}
	}
	return time.Duration(result.Duration), nil
}

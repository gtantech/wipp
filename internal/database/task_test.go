package database

import (
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/gtantech/wipp/internal/database/sqlite"
	"github.com/gtantech/wipp/internal/project"
	"github.com/gtantech/wipp/internal/task"
)

func createTaskStoreWithProjects(t *testing.T, projects []project.Project) []task.Store {
	t.Helper()
	sqliteDb := sqlite.NewSQLiteDb(":memory:?_foreign_keys=on")
	for _, p := range projects {
		fields := p.Fields()
		sqliteDb.Exec("INSERT INTO projects (id, disp_name) VALUES (?, ?)", fields.Id, fields.DisplayName)
	}
	return []task.Store{
		NewTaskStoreSqliteBridge(sqlite.New(sqliteDb)),
	}
}

func createTaskStoreWithProjectAndTasks(t *testing.T, project project.Project, tasks []task.Task) []task.Store {
	t.Helper()
	sqliteDb := sqlite.NewSQLiteDb(":memory:?_foreign_keys=on")
	projectFields := project.Fields()
	sqliteDb.Exec("INSERT INTO projects (id, disp_name) VALUES (?, ?)", projectFields.Id, projectFields.DisplayName)
	for _, t := range tasks {
		fields := t.Fields()
		sqliteDb.Exec("INSERT INTO activities (id, project_id, disp_name, duration) VALUES (?, ?, ?, ?)", fields.Id, projectFields.Id, fields.DisplayName, int64(fields.Duration))
	}
	return []task.Store{
		NewTaskStoreSqliteBridge(sqlite.New(sqliteDb)),
	}
}
func createTaskStoreFromDependency(t *testing.T, project project.Project, predecessorId uuid.UUID, predecessorName string, successorId uuid.UUID, successorName string) []task.Store {
	t.Helper()
	sqliteDb := sqlite.NewSQLiteDb(":memory:?_foreign_keys=on")
	projectFields := project.Fields()
	sqliteDb.Exec("INSERT INTO projects (id, disp_name) VALUES (?, ?)", projectFields.Id, projectFields.DisplayName)
	sqliteDb.Exec("INSERT INTO activities (id, project_id, disp_name, duration) VALUES (?, ?, ?, ?)", predecessorId, projectFields.Id, predecessorName, 0)
	sqliteDb.Exec("INSERT INTO activities (id, project_id, disp_name, duration) VALUES (?, ?, ?, ?)", successorId, projectFields.Id, successorName, 0)
	sqliteDb.Exec("INSERT INTO dependencies (id, project_id, relationship, predecessor_activity_id, successor_activity_id, lag) VALUES (?, ?, ?, ?, ?, ?)",
		uuid.New(), projectFields.Id, "FS", predecessorId.String(), successorId.String(), 0)
	return []task.Store{
		NewTaskStoreSqliteBridge(sqlite.New(sqliteDb)),
	}
}

func TestTaskStore(t *testing.T) {
	t.Run("AddTask", func(t *testing.T) {
		t.Run("AddTaskWithNoErr", func(t *testing.T) {
			p := []project.Project{*project.NewProject("test_name"), *project.NewProject("test_name2")}
			taskId := uuid.New()
			taskName := "test_name"
			taskDuration := 5 * time.Minute
			tk := task.NewTaskWithId(taskId, taskName, taskDuration)
			for i, store := range createTaskStoreWithProjects(t, p) {
				result, err := store.AddTask(p[0].Fields().Id, tk)
				if err != nil {
					t.Fatalf("unexpected error thrown for store at index: %v", i)
				}
				if got, want := *result.Fields(), *tk.Fields(); got != want {
					t.Fatalf("got %+v, want %+v for result from store at index: %v", got, want, i)
				}
			}
		})

		t.Run("AddTaskWithDuplicateErrorFromId", func(t *testing.T) {
			p := project.NewProject("test_name")
			taskId := uuid.New()
			taskName := "test_name"
			taskDuration := 5 * time.Minute
			tk := task.NewTaskWithId(taskId, taskName, taskDuration)
			tk2 := task.NewTaskWithId(taskId, "diff name", taskDuration)
			for i, store := range createTaskStoreWithProjectAndTasks(t, *p, []task.Task{*tk}) {
				if _, err := store.AddTask(p.Fields().Id, tk2); err != nil {
					var e *task.DuplicateTaskError
					if !errors.As(err, &e) {
						t.Fatalf("expected duplicate task error to be thrown for store at index: %v, got %v", i, err)
					}
					if e.Id != tk2.Fields().Id {
						t.Fatalf("unexpected id in err thrown for store at index: %v. Got %v, want %v", i, e.Id, tk.Fields().Id)
					}
				} else {
					t.Fatalf("expected error thrown for store at index: %v", i)
				}
			}
		})

		t.Run("AddTaskWithDuplicateErrorFromName", func(t *testing.T) {
			p := project.NewProject("test_name")
			taskId := uuid.MustParse("070d6176-15fe-45d3-a56e-9ccaffca64f4")
			taskName := "test_name"
			taskDuration := 5 * time.Minute
			tk := task.NewTaskWithId(taskId, taskName, taskDuration)
			tk2 := task.NewTaskWithId(uuid.MustParse("714e78fd-e8a7-4cf8-ad12-641ec1aa60c1"), taskName, taskDuration)
			for i, store := range createTaskStoreWithProjectAndTasks(t, *p, []task.Task{*tk}) {
				if _, err := store.AddTask(p.Fields().Id, tk2); err != nil {
					var e *task.DuplicateTaskError
					if !errors.As(err, &e) {
						t.Fatalf("expected duplicate task error to be thrown for store at index: %v, got %v", i, err)
					}
					if e.Id != tk2.Fields().Id {
						t.Fatalf("unexpected id in err thrown for store at index: %v. Got %v, want %v", i, e.Id, tk.Fields().Id)
					}
				} else {
					t.Fatalf("expected error thrown for store at index: %v", i)
				}
			}
		})

		t.Run("AddTaskWithProjectNotFoundError", func(t *testing.T) {
			p := project.NewProjectWithId(uuid.MustParse("070d6176-15fe-45d3-a56e-9ccaffca64f4"), "test_name")
			taskId := uuid.New()
			taskName := "test_name"
			taskDuration := 5 * time.Minute
			tk := task.NewTaskWithId(taskId, taskName, taskDuration)
			for i, store := range createTaskStoreWithProjectAndTasks(t, *p, []task.Task{}) {
				p2Id := uuid.MustParse("714e78fd-e8a7-4cf8-ad12-641ec1aa60c1")
				if _, err := store.AddTask(p2Id, tk); err != nil {
					var e *task.ProjectNotFoundError
					if !errors.As(err, &e) {
						t.Fatalf("expected project not found error to be thrown for store at index: %v", i)
					}
					if e.Id != p2Id {
						t.Fatalf("unexpected id in err thrown for store at index: %v. Got %v, want %v", i, e.Id, p2Id)
					}
				} else {
					t.Fatalf("expected error thrown for store at index: %v", i)
				}
			}
		})

		t.Run("AddTaskWithProjectNotFoundErrorEmptyStore", func(t *testing.T) {
			taskId := uuid.New()
			taskName := "test_name"
			taskDuration := 5 * time.Minute
			tk := task.NewTaskWithId(taskId, taskName, taskDuration)
			for i, store := range createTaskStoreWithProjects(t, []project.Project{}) {
				p2Id := uuid.MustParse("714e78fd-e8a7-4cf8-ad12-641ec1aa60c1")
				if _, err := store.AddTask(p2Id, tk); err != nil {
					var e *task.ProjectNotFoundError
					if !errors.As(err, &e) {
						t.Fatalf("expected duplicate task error to be thrown for store at index: %v", i)
					}
					if e.Id != p2Id {
						t.Fatalf("unexpected id in err thrown for store at index: %v. Got %v, want %v", i, e.Id, p2Id)
					}
				} else {
					t.Fatalf("expected error thrown for store at index: %v", i)
				}
			}
		})
	})

	t.Run("RemoveTask", func(t *testing.T) {
		t.Run("RemoveTaskWithNoErr", func(t *testing.T) {
			p := project.NewProject("test_name")
			taskId := uuid.New()
			taskName := "test_name"
			taskDuration := 5 * time.Minute
			tk := task.NewTaskWithId(taskId, taskName, taskDuration)
			for i, store := range createTaskStoreWithProjectAndTasks(t, *p, []task.Task{*tk}) {
				result, err := store.RemoveTask(tk.Fields().Id)
				if err != nil {
					t.Fatalf("unexpected error thrown for store at index: %v. Err: %v", i, err)
				}
				if got, want := *result.Fields(), *tk.Fields(); got != want {
					t.Fatalf("got %+v, want %+v for result from store at index: %v", got, want, i)
				}
			}
		})
		t.Run("RemoveTaskWithTaskNotFoundErr", func(t *testing.T) {
			p := project.NewProject("test_name")
			taskId := uuid.MustParse("714e78fd-e8a7-4cf8-ad12-641ec1aa60c1")
			taskName := "test_name"
			taskDuration := 5 * time.Minute
			tk := task.NewTaskWithId(taskId, taskName, taskDuration)
			removeTaskId := uuid.MustParse("070d6176-15fe-45d3-a56e-9ccaffca64f4")
			for i, store := range createTaskStoreWithProjectAndTasks(t, *p, []task.Task{*tk}) {
				if _, err := store.RemoveTask(removeTaskId); err != nil {
					var e *task.TaskNotFoundError
					if !errors.As(err, &e) {
						t.Fatalf("expected task not found error to be thrown for store at index: %v", i)
					}
					if e.Id != removeTaskId {
						t.Fatalf("unexpected id in err thrown for store at index: %v. Got %v, want %v", i, e.Id, removeTaskId)
					}
				} else {
					t.Fatalf("expected error thrown for store at index: %v.", i)
				}
			}
		})
		t.Run("RemoveTaskWithTaskNotFoundErrEmptyStore", func(t *testing.T) {
			p := project.NewProject("test_name")
			taskId := uuid.MustParse("714e78fd-e8a7-4cf8-ad12-641ec1aa60c1")
			for i, store := range createTaskStoreWithProjectAndTasks(t, *p, []task.Task{}) {
				if _, err := store.RemoveTask(taskId); err != nil {
					var e *task.TaskNotFoundError
					if !errors.As(err, &e) {
						t.Fatalf("expected task not found error to be thrown for store at index: %v", i)
					}
					if e.Id != taskId {
						t.Fatalf("unexpected id in err thrown for store at index: %v. Got %v, want %v", i, e.Id, taskId)
					}
				} else {
					t.Fatalf("expected error thrown for store at index: %v.", i)
				}
			}
		})
	})

	t.Run("FindAllTasks", func(t *testing.T) {
		t.Run("FindAllTasksNoErr", func(t *testing.T) {
			p := project.NewProject("test_name")
			taskId := uuid.New()
			taskId2 := uuid.New()
			taskName := "test_name1"
			taskName2 := "test_name2"
			taskDuration := 5 * time.Minute
			tk := task.NewTaskWithId(taskId, taskName, taskDuration)
			tk2 := task.NewTaskWithId(taskId2, taskName2, taskDuration)
			tasks := []task.Task{*tk, *tk2}
			for i, store := range createTaskStoreWithProjectAndTasks(t, *p, tasks) {
				result, err := store.FindAllTasks(p.Fields().Id)
				if err != nil {
					t.Fatalf("unexpected error thrown for store at index: %v", i)
				}
				if got, want := *result[0].Fields(), *tk.Fields(); got != want {
					t.Fatalf("got %+v, want %+v for result from store at index: %v", got, want, i)
				}
				if got, want := *result[1].Fields(), *tk2.Fields(); got != want {
					t.Fatalf("got %+v, want %+v for result from store at index: %v", got, want, i)
				}
			}
		})

		t.Run("FindAllTasksProjectNotFoundErr", func(t *testing.T) {
			p := project.NewProjectWithId(uuid.MustParse("714e78fd-e8a7-4cf8-ad12-641ec1aa60c1"), "test_name")
			taskId := uuid.New()
			taskName := "test_name1"
			taskDuration := 5 * time.Minute
			tk := task.NewTaskWithId(taskId, taskName, taskDuration)
			tasks := []task.Task{*tk}
			for i, store := range createTaskStoreWithProjectAndTasks(t, *p, tasks) {
				projectQueryId := uuid.MustParse("070d6176-15fe-45d3-a56e-9ccaffca64f4")
				if _, err := store.FindAllTasks(projectQueryId); err != nil {
					var e *task.ProjectNotFoundError
					if !errors.As(err, &e) {
						t.Fatalf("expected project not found error to be thrown for store at index: %v", i)
					}
					if e.Id != projectQueryId {
						t.Fatalf("unexpected id in err thrown for store at index: %v. Got %v, want %v", i, e.Id, projectQueryId)
					}
				} else {
					t.Fatalf("expected error thrown for store at index: %v.", i)
				}
			}
		})

		t.Run("FindAllTasksProjectEmptyStore", func(t *testing.T) {
			p := project.NewProjectWithId(uuid.MustParse("714e78fd-e8a7-4cf8-ad12-641ec1aa60c1"), "test_name")
			tasks := []task.Task{}
			for i, store := range createTaskStoreWithProjectAndTasks(t, *p, tasks) {
				projectQueryId := p.Fields().Id
				result, err := store.FindAllTasks(projectQueryId)
				if err != nil {
					t.Fatalf("unexpected error thrown for store at index: %v", i)
				}
				if got, want := len(result), 0; got != want {
					t.Fatalf("got %v, want %v", got, want)
				}
			}
		})
	})

	t.Run("UpdateTaskDisplayName", func(t *testing.T) {
		t.Run("UpdateTaskDisplayNameWithNoErr", func(t *testing.T) {
			p := project.NewProject("test_name")
			taskId := uuid.New()
			taskName := "test_name"
			taskDuration := 5 * time.Minute
			tk := task.NewTaskWithId(taskId, taskName, taskDuration)
			taskNameUpdate := "test_name_update"
			stores := createTaskStoreWithProjectAndTasks(t, *p, []task.Task{*tk})
			for i, store := range stores {
				result, err := store.UpdateTaskDisplayName(tk.Fields().Id, taskNameUpdate)
				if err != nil {
					t.Fatalf("unexpected error thrown for store at index: %v. Err: %v", i, err)
				}
				if got, want := result, taskNameUpdate; got != want {
					t.Fatalf("got %+v, want %+v for result from store at index: %v", got, want, i)
				}
			}
		})
		t.Run("UpdateTaskDisplayNameWithTaskNotFoundErr", func(t *testing.T) {
			p := project.NewProject("test_name")
			taskId := uuid.MustParse("714e78fd-e8a7-4cf8-ad12-641ec1aa60c1")
			taskName := "test_name"
			taskDuration := 5 * time.Minute
			tk := task.NewTaskWithId(taskId, taskName, taskDuration)
			updateTaskId := uuid.MustParse("070d6176-15fe-45d3-a56e-9ccaffca64f4")
			for i, store := range createTaskStoreWithProjectAndTasks(t, *p, []task.Task{*tk}) {
				if _, err := store.UpdateTaskDisplayName(updateTaskId, "updated name"); err != nil {
					var e *task.TaskNotFoundError
					if !errors.As(err, &e) {
						t.Fatalf("expected task not found error to be thrown for store at index: %v", i)
					}
					if e.Id != updateTaskId {
						t.Fatalf("unexpected id in err thrown for store at index: %v. Got %v, want %v", i, e.Id, updateTaskId)
					}
				} else {
					t.Fatalf("expected error thrown for store at index: %v.", i)
				}
			}
		})
		t.Run("UpdateTaskDisplayNameWithTaskNotFoundErrEmptyStore", func(t *testing.T) {
			p := project.NewProject("test_name")
			taskId := uuid.MustParse("714e78fd-e8a7-4cf8-ad12-641ec1aa60c1")
			for i, store := range createTaskStoreWithProjectAndTasks(t, *p, []task.Task{}) {
				if _, err := store.UpdateTaskDisplayName(taskId, "updated name"); err != nil {
					var e *task.TaskNotFoundError
					if !errors.As(err, &e) {
						t.Fatalf("expected task not found error to be thrown for store at index: %v", i)
					}
					if e.Id != taskId {
						t.Fatalf("unexpected id in err thrown for store at index: %v. Got %v, want %v", i, e.Id, taskId)
					}
				} else {
					t.Fatalf("expected error thrown for store at index: %v.", i)
				}
			}
		})
	})

	t.Run("UpdateTaskDuration", func(t *testing.T) {
		t.Run("UpdateTaskDurationWithNoErr", func(t *testing.T) {
			p := project.NewProject("test_name")
			taskId := uuid.New()
			taskName := "test_name"
			taskDuration := 5 * time.Minute
			tk := task.NewTaskWithId(taskId, taskName, taskDuration)
			taskDurationUpdate := 2 * time.Minute
			stores := createTaskStoreWithProjectAndTasks(t, *p, []task.Task{*tk})
			for i, store := range stores {
				result, err := store.UpdateTaskDuration(tk.Fields().Id, taskDurationUpdate)
				if err != nil {
					t.Fatalf("unexpected error thrown for store at index: %v. Err: %v", i, err)
				}
				if got, want := result, taskDurationUpdate; got != want {
					t.Fatalf("got %+v, want %+v for result from store at index: %v", got, want, i)
				}
			}
		})
		t.Run("UpdateTaskDurationWithTaskNotFoundErr", func(t *testing.T) {
			p := project.NewProject("test_name")
			taskId := uuid.MustParse("714e78fd-e8a7-4cf8-ad12-641ec1aa60c1")
			taskName := "test_name"
			taskDuration := 5 * time.Minute
			tk := task.NewTaskWithId(taskId, taskName, taskDuration)
			updateTaskId := uuid.MustParse("070d6176-15fe-45d3-a56e-9ccaffca64f4")
			for i, store := range createTaskStoreWithProjectAndTasks(t, *p, []task.Task{*tk}) {
				if _, err := store.UpdateTaskDuration(updateTaskId, 0); err != nil {
					var e *task.TaskNotFoundError
					if !errors.As(err, &e) {
						t.Fatalf("expected task not found error to be thrown for store at index: %v", i)
					}
					if e.Id != updateTaskId {
						t.Fatalf("unexpected id in err thrown for store at index: %v. Got %v, want %v", i, e.Id, updateTaskId)
					}
				} else {
					t.Fatalf("expected error thrown for store at index: %v.", i)
				}
			}
		})
		t.Run("UpdateTaskDurationWithTaskNotFoundErrEmptyStore", func(t *testing.T) {
			p := project.NewProject("test_name")
			taskId := uuid.MustParse("714e78fd-e8a7-4cf8-ad12-641ec1aa60c1")
			for i, store := range createTaskStoreWithProjectAndTasks(t, *p, []task.Task{}) {
				if _, err := store.UpdateTaskDuration(taskId, 0); err != nil {
					var e *task.TaskNotFoundError
					if !errors.As(err, &e) {
						t.Fatalf("expected task not found error to be thrown for store at index: %v", i)
					}
					if e.Id != taskId {
						t.Fatalf("unexpected id in err thrown for store at index: %v. Got %v, want %v", i, e.Id, taskId)
					}
				} else {
					t.Fatalf("expected error thrown for store at index: %v.", i)
				}
			}
		})
	})

	t.Run("GetPredecessorTaskNames", func(t *testing.T) {
		t.Run("GetPredecessorTaskNamesWithNoErr", func(t *testing.T) {
			p := project.NewProject("test_name")
			predecessorId := uuid.New()
			predecessorName := "predecessor"
			successorName := "successor"
			successorId := uuid.New()
			stores := createTaskStoreFromDependency(t, *p, predecessorId, predecessorName, successorId, successorName)

			for i, store := range stores {
				result, err := store.GetPredecessorTaskNames(p.Fields().Id, []uuid.UUID{successorId})
				if err != nil {
					t.Fatalf("unexpected error thrown for store at index: %v. Encountered err: %v", i, err)
				}
				if got, want := len(result), 1; got != want {
					t.Fatalf("got %+v, want %+v for result from store at index: %v", got, want, i)
				}
				if got, want := len(result[successorId]), 1; got != want {
					t.Fatalf("got %+v, want %+v for result from store at index: %v", got, want, i)
				}
				if got, want := result[successorId][0], predecessorName; got != want {
					t.Fatalf("got %+v, want %+v for result from store at index: %v", got, want, i)
				}
			}
		})

		t.Run("GetPredecessorTaskNamesWithNoErrEmptyStore", func(t *testing.T) {
			p := project.NewProject("test_name")
			taskId := uuid.New()
			taskName := "test_name1"
			taskDuration := 5 * time.Minute
			tk := task.NewTaskWithId(taskId, taskName, taskDuration)
			tasks := []task.Task{*tk}
			stores := createTaskStoreWithProjectAndTasks(t, *p, tasks)

			for i, store := range stores {
				result, err := store.GetPredecessorTaskNames(p.Fields().Id, []uuid.UUID{tk.Fields().Id})
				if err != nil {
					t.Fatalf("unexpected error thrown for store at index: %v. Encountered err: %v", i, err)
				}
				if got, want := len(result), 1; got != want {
					t.Fatalf("got %+v, want %+v for result from store at index: %v", got, want, i)
				}
				if got, want := len(result[tk.Fields().Id]), 0; got != want {
					t.Fatalf("got %+v, want %+v for result from store at index: %v", got, want, i)
				}
			}
		})

		t.Run("GetPredecessorTaskNamesWithProjectNotFoundErr", func(t *testing.T) {
			p := project.NewProjectWithId(uuid.MustParse("714e78fd-e8a7-4cf8-ad12-641ec1aa60c1"), "test_name")
			predecessorId := uuid.New()
			predecessorName := "predecessor"
			successorName := "successor"
			successorId := uuid.New()
			stores := createTaskStoreFromDependency(t, *p, predecessorId, predecessorName, successorId, successorName)

			for i, store := range stores {
				projectQueryId := uuid.MustParse("070d6176-15fe-45d3-a56e-9ccaffca64f4")
				if _, err := store.GetPredecessorTaskNames(projectQueryId, []uuid.UUID{successorId}); err != nil {
					var e *task.ProjectNotFoundError
					if !errors.As(err, &e) {
						t.Fatalf("expected project not found error to be thrown for store at index: %v, got %v", i, err)
					}
					if e.Id != projectQueryId {
						t.Fatalf("unexpected id in err thrown for store at index: %v. Got %v, want %v", i, e.Id, projectQueryId)
					}
				} else {
					t.Fatalf("expected error thrown for store at index: %v", i)
				}
			}
		})

		t.Run("GetPredecessorTaskNamesWithTaskNotFoundErr", func(t *testing.T) {
			p := project.NewProject("test_name")
			predecessorId := uuid.MustParse("714e78fd-e8a7-4cf8-ad12-641ec1aa60c1")
			predecessorName := "predecessor"
			successorName := "successor"
			successorId := uuid.MustParse("ef62faa8-7691-4fa1-91b1-29084b1c118d")
			stores := createTaskStoreFromDependency(t, *p, predecessorId, predecessorName, successorId, successorName)

			for i, store := range stores {
				taskQueryId := uuid.MustParse("070d6176-15fe-45d3-a56e-9ccaffca64f4")
				if _, err := store.GetPredecessorTaskNames(p.Fields().Id, []uuid.UUID{taskQueryId}); err != nil {
					var e *task.TaskNotFoundError
					if !errors.As(err, &e) {
						t.Fatalf("expected task not found error to be thrown for store at index: %v, got %v", i, err)
					}
					if e.Id != taskQueryId {
						t.Fatalf("unexpected id in err thrown for store at index: %v. Got %v, want %v", i, e.Id, taskQueryId)
					}
				} else {
					t.Fatalf("expected error thrown for store at index: %v", i)
				}
			}
		})
	})
}

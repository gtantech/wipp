package database

import (
	"errors"
	"testing"
	"uuid"

	"github.com/gtantech/wipp/internal/database/sqlite"
	"github.com/gtantech/wipp/internal/project"
)

func createProjectStore(t *testing.T) []project.Store {
	t.Helper()
	return []project.Store{
		NewProjectStoreSqliteBridge(sqlite.New(sqlite.NewSQLiteDb(":memory:"))),
	}
}

func createProjectStoreWithProjects(t *testing.T, projects []project.Project) []project.Store {
	t.Helper()
	sqliteDb := sqlite.NewSQLiteDb(":memory:")
	for _, p := range projects {
		fields := p.Fields()
		sqliteDb.Exec("INSERT INTO projects (id, disp_name) VALUES (?, ?)", fields.Id, fields.DisplayName)
	}
	return []project.Store{
		NewProjectStoreSqliteBridge(sqlite.New(sqliteDb)),
	}
}

func TestProjectStore(t *testing.T) {
	t.Run("AddProject", func(t *testing.T) {
		t.Run("AddWithNoErr", func(t *testing.T) {
			for i, store := range createProjectStore(t) {
				projectId := uuid.New()
				projectName := "test_name"
				p := project.NewProjectWithId(projectId, projectName)
				result, err := store.AddProject(p)
				if err != nil {
					t.Fatalf("unexpected error thrown for store at index: %v", i)
				}
				if got, want := *result.Fields(), *p.Fields(); got != want {
					t.Fatalf("got %+v, want %+v for result from store at index: %v", got, want, i)
				}
			}
		})
		t.Run("AddWithDuplicateErr", func(t *testing.T) {
			for i, store := range createProjectStore(t) {
				//test duplicate project id
				projectId := uuid.New()
				projectName := "test_name"
				p := project.NewProjectWithId(projectId, projectName)
				_, err := store.AddProject(p)
				if err != nil {
					t.Fatalf("unexpected error thrown for store at index: %v", i)
				}
				projectName = "test_name2"
				pd := project.NewProjectWithId(projectId, projectName)
				if _, err := store.AddProject(pd); err != nil {
					var e *project.DuplicateProjectError
					if !errors.As(err, &e) {
						t.Fatalf("expected duplicate project error to be thrown for store at index: %v", i)
					}
				} else {
					t.Fatalf("expected error to be thrown for store at index: %v", i)
				}

				//test duplicate name does not throw error
				pd2 := project.NewProject(projectName)
				if _, err = store.AddProject(pd2); err != nil {
					t.Fatalf("unexpected error thrown for store at index: %v", i)
				}
			}
		})
	})

	t.Run("RemoveProject", func(t *testing.T) {
		t.Run("RemoveWithNoErr", func(t *testing.T) {
			p := []project.Project{*project.NewProject("test_name")}
			for i, store := range createProjectStoreWithProjects(t, p) {
				result, err := store.RemoveProject(p[0].Fields().Id)
				if err != nil {
					t.Fatalf("unexpected error thrown for store at index: %v", i)
				}
				if got, want := *result.Fields(), *p[0].Fields(); got != want {
					t.Fatalf("got %+v, want %+v for result from store at index: %v", got, want, i)
				}
			}
		})

		t.Run("RemoveWithProjectNotFoundErr", func(t *testing.T) {
			p := []project.Project{*project.NewProject("test_name")}
			for i, store := range createProjectStore(t) {
				if _, err := store.RemoveProject(p[0].Fields().Id); err != nil {
					var e *project.ProjectNotFoundError
					if !errors.As(err, &e) {
						t.Fatalf("expected project not found error to be thrown for store at index: %v", i)
					}
				} else {
					t.Fatalf("expected error to be thrown for store at index: %v", i)
				}
			}
		})
	})

	t.Run("FindAllProjects", func(t *testing.T) {
		t.Run("FindAllProjectsWithNoErr", func(t *testing.T) {
			p := []project.Project{*project.NewProject("test_name"), *project.NewProject("test_name2")}
			for i, store := range createProjectStoreWithProjects(t, p) {
				results, err := store.FindAllProjects()
				if err != nil {
					t.Fatalf("unexpected error thrown for store at index: %v", i)
				}
				if got, want := len(results), len(p); got != want {
					t.Fatalf("got %v, want %v", got, want)
				}
				for j, result := range results {
					if got, want := *result.Fields(), *p[j].Fields(); got != want {
						t.Fatalf("got %+v, want %+v for result from store at index: %v", got, want, i)
					}
				}
			}
		})

		t.Run("FindAllProjectsWithNoErrEmptyStore", func(t *testing.T) {
			for i, store := range createProjectStore(t) {
				results, err := store.FindAllProjects()
				if err != nil {
					t.Fatalf("unexpected error thrown for store at index: %v", i)
				}
				if got, want := len(results), 0; got != want {
					t.Fatalf("got %v, want %v", got, want)
				}
			}
		})
	})

	t.Run("UpdateProjectDisplayName", func(t *testing.T) {
		t.Run("UpdateProjectDisplayNameWithNoErr", func(t *testing.T) {
			updatedName := "test_name3"
			p := []project.Project{*project.NewProject("test_name"), *project.NewProject("test_name2")}
			stores := createProjectStoreWithProjects(t, p)
			p[1] = *project.NewProjectWithId(p[1].Fields().Id, updatedName)
			for i, store := range stores {
				result, err := store.UpdateProjectDisplayName(p[1].Fields().Id, p[1].Fields().DisplayName)
				if err != nil {
					t.Fatalf("unexpected error thrown for store at index: %v", i)
				}
				if got, want := result, p[1].Fields().DisplayName; got != want {
					t.Fatalf("got %+v, want %+v for result from store at index: %v", got, want, i)
				}
			}
		})
		t.Run("UpdateProjectDisplayNameWithProjectNotFoundErr", func(t *testing.T) {
			p := []project.Project{*project.NewProjectWithId(uuid.MustParse("714e78fd-e8a7-4cf8-ad12-641ec1aa60c1"), "test_name")}
			stores := createProjectStoreWithProjects(t, p)
			for i, store := range stores {
				if _, err := store.UpdateProjectDisplayName(uuid.MustParse("070d6176-15fe-45d3-a56e-9ccaffca64f4"), "updated name"); err != nil {
					var e *project.ProjectNotFoundError
					if !errors.As(err, &e) {
						t.Fatalf("expected project not found error to be thrown for store at index: %v", i)
					}
				} else {
					t.Fatalf("expected error to be thrown for store at index: %v", i)
				}
			}
		})
		t.Run("UpdateProjectDisplayNameWithProjectNotFoundErrEmptyStore", func(t *testing.T) {
			stores := createProjectStore(t)
			for i, store := range stores {
				if _, err := store.UpdateProjectDisplayName(uuid.MustParse("070d6176-15fe-45d3-a56e-9ccaffca64f4"), "updated name"); err != nil {
					var e *project.ProjectNotFoundError
					if !errors.As(err, &e) {
						t.Fatalf("expected project not found error to be thrown for store at index: %v", i)
					}
				} else {
					t.Fatalf("expected error to be thrown for store at index: %v", i)
				}
			}
		})
	})
}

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
}

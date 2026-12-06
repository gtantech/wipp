package database

import (
	"context"
	"database/sql"
	"errors"
	"uuid"

	sqlitedb "github.com/gtantech/wipp/internal/database/sqlite"
	"github.com/gtantech/wipp/internal/project"
	"modernc.org/sqlite"
)

var _ project.Store = (*ProjectStoreSqliteBridge)(nil) //ensures ProjectStoreQueriesBridge implements project.Store at compile time

func NewProjectStoreSqliteBridge(queries *sqlitedb.Queries) *ProjectStoreSqliteBridge {
	return &ProjectStoreSqliteBridge{queries: queries}
}

type ProjectStoreSqliteBridge struct {
	queries *sqlitedb.Queries
}

// AddProject implements [project.Store].
// Adds the project to the store. AddTask returns DuplicateProjectError if a duplicate project id is requested to be added.
func (s *ProjectStoreSqliteBridge) AddProject(p *project.Project) (*project.Project, error) {
	projectFields := p.Fields()
	result, err := s.queries.InsertProject(context.Background(), sqlitedb.InsertProjectParams{ID: projectFields.Id.String(), DispName: projectFields.DisplayName})
	if err != nil {
		var sqliteErr *sqlite.Error
		if errors.As(err, &sqliteErr) {
			if sqliteErr.Code() == 1555 || sqliteErr.Code() == 2067 {
				return nil, project.NewDuplicateProjectError(projectFields.Id)
			}
		}
		panic(err)
	}
	return project.NewProjectWithId(uuid.MustParse(result.ID), result.DispName), nil
}

// FindAllProjects implements [project.Store].
// FindAllProjects returns all projects
func (s *ProjectStoreSqliteBridge) FindAllProjects() ([]project.Project, error) {
	result, err := s.queries.FindAllProjects(context.Background())
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
	}
	projects := make([]project.Project, len(result))
	for i := range len(result) {
		projects[i] = *project.NewProjectWithId(uuid.MustParse(result[i].ID), result[i].DispName)
	}
	return projects, nil
}

// RemoveProject implements [project.Store].
// Removes the project from the store.
// RemoveProject returns ProjectNotFoundError if projectId is not found.
func (s *ProjectStoreSqliteBridge) RemoveProject(projectId uuid.UUID) (*project.Project, error) {
	result, err := s.queries.DeleteProjectById(context.Background(), projectId.String())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, project.NewProjectNotFoundError(projectId)
		}
	}
	return project.NewProjectWithId(uuid.MustParse(result.ID), result.DispName), nil
}

// UpdateProjectDisplayName implements [project.Store].
// UpdateProjectDisplayName updates the display name of the task.
// UpdateProjectDisplayName returns ProjectNotFoundError if projectId is not found.
func (s *ProjectStoreSqliteBridge) UpdateProjectDisplayName(projectId uuid.UUID, displayName string) (string, error) {
	result, err := s.queries.UpdateProjectName(context.Background(), sqlitedb.UpdateProjectNameParams{ID: projectId.String(), DispName: displayName})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", project.NewProjectNotFoundError(projectId)
		}
	}
	return result.DispName, nil
}

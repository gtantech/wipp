package database

import (
	"testing"

	"github.com/gtantech/wipp/internal/project"
	"github.com/gtantech/wipp/internal/task"
)

func createTaskStore(t *testing.T) []task.Store

func createTaskStoreWithProjects(t *testing.T, projects []project.Project) []task.Store

func TestTaskStore(t *testing.T) {
}

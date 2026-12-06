package project

import (
	"uuid"
)

type Project struct {
	fields *_project
}

func (p *Project) Fields() *_project {
	return p.fields
}

func NewProject(displayName string) *Project {
	id := uuid.NewV7()
	return NewProjectWithId(id, displayName)
}

func NewProjectWithId(id uuid.UUID, displayName string) *Project {
	return &Project{fields: &_project{Id: id, DisplayName: displayName}}
}

type _project struct {
	Id          uuid.UUID
	DisplayName string
}

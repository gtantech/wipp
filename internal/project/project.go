package project

import (
	"uuid"
)

type Project struct {
	Id          uuid.UUID
	DisplayName string
}

func NewProject(displayName string) *_project {
	id := uuid.NewV7()
	return &_project{Id: id, DisplayName: displayName}
}

type _project struct {
	Project
}

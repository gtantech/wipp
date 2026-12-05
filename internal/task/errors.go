package project

import (
	"fmt"
	"uuid"
)

type ProjectNotFoundError struct {
	Id      uuid.UUID
	Message string
}

func NewProjectNotFoundError(id uuid.UUID) *ProjectNotFoundError {
	return &ProjectNotFoundError{Id: id, Message: fmt.Sprintf("Project not found for id: %v", id)}
}

func (p *ProjectNotFoundError) Error() string {
	return p.Message
}

type TaskNotFoundError struct {
	Id      uuid.UUID
	Message string
}

func NewTaskNotFoundError(id uuid.UUID) *TaskNotFoundError {
	return &TaskNotFoundError{Id: id, Message: fmt.Sprintf("Task not found for id: %v", id)}
}

func (p *TaskNotFoundError) Error() string {
	return p.Message
}

type DuplicateTaskError struct {
	Id      uuid.UUID
	Message string
}

func NewDuplicateTaskError(id uuid.UUID) *DuplicateTaskError {
	return &DuplicateTaskError{Id: id, Message: fmt.Sprintf("Task already exists for id: %v", id)}
}

func (p *DuplicateTaskError) Error() string {
	return p.Message
}

type DuplicateProjectError struct {
	Id      uuid.UUID
	Message string
}

func NewDuplicateProjectError(id uuid.UUID) *DuplicateProjectError {
	return &DuplicateProjectError{Id: id, Message: fmt.Sprintf("Project already exists for id: %v", id)}
}

func (p *DuplicateProjectError) Error() string {
	return p.Message
}

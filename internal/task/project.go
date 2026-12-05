package project

import (
	"uuid"
)

type Project struct {
	Id          uuid.UUID
	DisplayName string
	Description string
}

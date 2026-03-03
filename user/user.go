package user

import "github.com/google/uuid"

type ID uuid.UUID

type User struct {
	FirstName string
	LastName  string
	biography string
}

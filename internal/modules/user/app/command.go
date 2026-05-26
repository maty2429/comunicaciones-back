package app

import "github.com/google/uuid"

type CreateUserCmd struct {
	RUT        string
	Email      string
	Password   string
	FirstName  string
	LastName   string
	Department *string
	JobTitle   *string
}

type UpdateUserCmd struct {
	ID         uuid.UUID
	FirstName  *string
	LastName   *string
	Department NullableStringPatch
	JobTitle   NullableStringPatch
	IsActive   *bool
}

type NullableStringPatch struct {
	Set   bool
	Value *string
}

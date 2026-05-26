package app

import "github.com/google/uuid"

type CreateCategoryCmd struct {
	Name   string
	Color  *string
	Module string
}

type UpdateCategoryCmd struct {
	ID     uuid.UUID
	Name   *string
	Color  NullableStringPatch
	Module *string
}

type NullableStringPatch struct {
	Set   bool
	Value *string
}

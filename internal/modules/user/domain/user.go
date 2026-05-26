package domain

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID                 uuid.UUID
	RUT                string
	Email              string
	PasswordHash       string
	FirstName          string
	LastName           string
	Department         *string
	JobTitle           *string
	AvatarURL          *string
	IsActive           bool
	MustChangePassword bool
	PasswordChangedAt  *time.Time
	DeletedAt          *time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func (u *User) FullName() string {
	return u.FirstName + " " + u.LastName
}

func (u *User) IsDeleted() bool {
	return u.DeletedAt != nil
}

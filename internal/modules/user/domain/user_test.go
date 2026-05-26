package domain_test

import (
	"testing"
	"time"

	"comunicaciones/internal/modules/user/domain"
	"github.com/stretchr/testify/assert"
)

func TestFullName(t *testing.T) {
	u := &domain.User{FirstName: "Ana", LastName: "González"}
	assert.Equal(t, "Ana González", u.FullName())
}

func TestIsDeleted_NilDeletedAt(t *testing.T) {
	u := &domain.User{}
	assert.False(t, u.IsDeleted())
}

func TestIsDeleted_WithDeletedAt(t *testing.T) {
	now := time.Now()
	u := &domain.User{DeletedAt: &now}
	assert.True(t, u.IsDeleted())
}

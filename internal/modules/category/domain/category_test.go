package domain_test

import (
	"testing"
	"time"

	"comunicaciones/internal/modules/category/domain"
	"github.com/stretchr/testify/assert"
)

func TestModuleIsValid(t *testing.T) {
	cases := []struct {
		module domain.Module
		valid  bool
	}{
		{domain.ModuleNews, true},
		{domain.ModuleBanners, true},
		{domain.ModuleBulletins, true},
		{domain.ModuleProtocols, true},
		{domain.ModuleGeneral, true},
		{"invalid", false},
		{"", false},
		{"NEWS", false}, // case-sensitive
	}

	for _, tc := range cases {
		t.Run(string(tc.module), func(t *testing.T) {
			assert.Equal(t, tc.valid, tc.module.IsValid())
		})
	}
}

func TestCategoryIsDeleted_NilDeletedAt(t *testing.T) {
	c := &domain.Category{}
	assert.False(t, c.IsDeleted())
}

func TestCategoryIsDeleted_WithDeletedAt(t *testing.T) {
	now := time.Now()
	c := &domain.Category{DeletedAt: &now}
	assert.True(t, c.IsDeleted())
}

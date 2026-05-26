package domain

import (
	"time"

	"github.com/google/uuid"
)

type Module string

const (
	ModuleNews      Module = "news"
	ModuleBanners   Module = "banners"
	ModuleBulletins Module = "bulletins"
	ModuleProtocols Module = "protocols"
	ModuleGeneral   Module = "general"
)

func (m Module) IsValid() bool {
	switch m {
	case ModuleNews, ModuleBanners, ModuleBulletins, ModuleProtocols, ModuleGeneral:
		return true
	}
	return false
}

type Category struct {
	ID        uuid.UUID
	Name      string
	Color     *string
	Module    Module
	DeletedAt *time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (c *Category) IsDeleted() bool {
	return c.DeletedAt != nil
}

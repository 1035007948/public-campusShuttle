package models

import (
	"time"
	"gorm.io/gorm"
)

type BaseModel struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type Statusable interface {
	GetStatus() string
	SetStatus(status string)
}

type Timestampable interface {
	GetCreatedAt() time.Time
	GetUpdatedAt() time.Time
}

type SoftDeletable interface {
	GetDeletedAt() *time.Time
}

func (m *BaseModel) BeforeCreate(tx *gorm.DB) error {
	m.CreatedAt = time.Now()
	m.UpdatedAt = time.Now()
	return nil
}

func (m *BaseModel) BeforeUpdate(tx *gorm.DB) error {
	m.UpdatedAt = time.Now()
	return nil
}

type QueryParams struct {
	Page     int
	PageSize  int
	SortBy    string
	Order     string
	Search    string
	Filters   map[string]interface{}
	StartDate *time.Time
	EndDate   *time.Time
}

func DefaultQueryParams() QueryParams {
	return QueryParams{
		Page:     1,
		PageSize: 10,
		SortBy:   "id",
		Order:    "desc",
		Search:   "",
		Filters:  make(map[string]interface{}),
	}
}

func (p *QueryParams) GetOffset() int {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PageSize < 1 || p.PageSize > 100 {
		p.PageSize = 10
	}
	return (p.Page - 1) * p.PageSize
}

func (p *QueryParams) GetLimit() int {
	return p.PageSize
}

func (p *QueryParams) Validate() error {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PageSize < 1 {
		p.PageSize = 10
	}
	if p.PageSize > 100 {
		p.PageSize = 100
	}
	if p.Order != "asc" && p.Order != "desc" {
		p.Order = "desc"
	}
	return nil
}

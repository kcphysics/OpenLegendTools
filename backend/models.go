package main

import (
	"time"

	"gorm.io/gorm"
)

// BaseModel provides standard ID, CreatedAt, and UpdatedAt fields
type BaseModel struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// Bane represents a Bane rule from the banes.yml file.
type Bane struct {
	BaseModel
	Name             string   `gorm:"uniqueIndex;not null" json:"name"`
	Tags             []string `gorm:"type:text[]" json:"tags"`
	PowerLevels      []int    `gorm:"type:integer[]" json:"power"`
	AttackAttributes []string `gorm:"type:text[]" json:"attack_attributes"`
	AttackTypes      []string `gorm:"type:text[]" json:"attack"`
	InvocationTime   string   `json:"invocation_time"`
	Duration         string   `json:"duration"`
	Description      string   `json:"description"`
	Effect           string   `json:"effect"`
	Special          string   `json:"special"`
}

// Boon represents a Boon rule from the boons.yml file.
type Boon struct {
	BaseModel
	Name            string   `gorm:"uniqueIndex;not null" json:"name"`
	Tags            []string `gorm:"type:text[]" json:"tags"`
	InvocationTime  string   `json:"invocation_time"`
	Duration        string   `json:"duration"`
	Description     string   `json:"description"`
	Effect          string   `json:"effect"`
	Special         string   `json:"special"`
	AttributePrereq string   `json:"attribute_prerequisites"`
	Cost            int      `json:"cost"`
}

// Feat represents a Feat from the feats.yml file.
type Feat struct {
	BaseModel
	Name         string `gorm:"uniqueIndex;not null" json:"name"`
	Cost         int    `json:"cost"`
	Description  string `json:"description"`
	Prerequisite string `json:"prerequisites"`
	Effect       string `json:"effect"`
	Special      string `json:"special"`
}

package main

import (
	"time"

	"github.com/lib/pq"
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
	Name             string         `gorm:"uniqueIndex;not null" json:"name"`
	Tags             pq.StringArray `gorm:"type:text[]" json:"tags"`
	PowerLevels      pq.Int64Array  `gorm:"type:integer[]" json:"power"`
	AttackAttributes pq.StringArray `gorm:"type:text[]" json:"attack_attributes"`
	AttackTypes      pq.StringArray `gorm:"type:text[]" json:"attack"`
	InvocationTime   string         `json:"invocation_time"`
	Duration         string         `json:"duration"`
	Description      string         `json:"description"`
	Effect           string         `json:"effect"`
	Special          string         `json:"special"`
}

// Boon represents a Boon rule from the boons.yml file.
type Boon struct {
	BaseModel
	Name            string         `gorm:"uniqueIndex;not null" json:"name"`
	Tags            pq.StringArray `gorm:"type:text[]" json:"tags"`
	InvocationTime  string         `json:"invocation_time"`
	Duration        string         `json:"duration"`
	Description     string         `json:"description"`
	Effect          string         `json:"effect"`
	Special         string         `json:"special"`
	AttributePrereq string         `json:"attribute_prerequisites"`
	Cost            int            `json:"cost"`
}

// Feat represents a Feat from the feats.yml file.
type Feat struct {
	BaseModel
	Name         string        `gorm:"uniqueIndex;not null" json:"name"`
	Cost         pq.Int64Array `gorm:"type:integer[]" json:"cost"`
	Description  string        `json:"description"`
	Prerequisite string        `json:"prerequisites"`
	Effect       string        `json:"effect"`
	Special      string        `json:"special"`
}

// Character represents a player character in the Open Legend RPG.
type Character struct {
	BaseModel
	Name        string `json:"name"`
	PlayerName  string `json:"player_name"`
	Campaign    string `json:"campaign"`
	Description string `json:"description"`
	Perks       pq.StringArray `gorm:"type:text[]" json:"perks"`
	Flaws       pq.StringArray `gorm:"type:text[]" json:"flaws"`

	Level int `json:"level"`
	XP    int `json:"xp"`

	// Physical Attributes
	Agility   int `json:"agility"`
	Fortitude int `json:"fortitude"`
	Might     int `json:"might"`

	// Mental Attributes
	Learning   int `json:"learning"`
	Logic      int `json:"logic"`
	Perception int `json:"perception"`
	Will       int `json:"will"`

	// Social Attributes
	Deception  int `json:"deception"`
	Persuasion int `json:"persuasion"`
	Presence   int `json:"presence"`

	// Extraordinary Attributes
	Alteration int `json:"alteration"`
	Creation   int `json:"creation"`
	Energy     int `json:"energy"`
	Entropy    int `json:"entropy"`
	Influence  int `json:"influence"`
	Movement   int `json:"movement"`
	Prescience int `json:"prescience"`
	Protection int `json:"protection"`

	// Relationships
	Boons []Boon `gorm:"many2many:character_boons;" json:"boons"`
	Feats []Feat `gorm:"many2many:character_feats;" json:"feats"`
}

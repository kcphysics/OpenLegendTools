package main

import (
	"fmt"
	"os"

	"github.com/lib/pq"
	"github.com/rs/zerolog/log"
	"gopkg.in/yaml.v3"
	"gorm.io/gorm"
)

type ParsedBane struct {
	Name             string   `yaml:"name"`
	Tags             []string `yaml:"tags"`
	PowerLevels      []int64  `yaml:"power"`
	AttackAttributes []string `yaml:"attackAttributes"`
	AttackTypes      []string `yaml:"attack"`
	InvocationTime   string   `yaml:"invocationTime"`
	Duration         string   `yaml:"duration"`
	Description      string   `yaml:"description"`
	Effect           string   `yaml:"effect"`
	Special          string   `yaml:"special"`
}

type ParsedBoon struct {
	Name            string   `yaml:"name"`
	Tags            []string `yaml:"tags"`
	InvocationTime  string   `yaml:"invocationTime"`
	Duration        string   `yaml:"duration"`
	Description     string   `yaml:"description"`
	Effect          string   `yaml:"effect"`
	Special         string   `yaml:"special"`
	AttributePrereq string   `yaml:"attributePrerequisites"`
	Cost            int      `yaml:"cost"`
}

type ParsedFeat struct {
	Name         string  `yaml:"name"`
	Cost         []int64 `yaml:"cost"`
	Description  string `yaml:"description"`
	Prerequisite string `yaml:"prerequisite"`
	Effect       string `yaml:"effect"`
	Special      string `yaml:"special"`
}

// SeedData reads the YAML files from the core-rules repository and inserts them into the database if they don't exist.
func SeedData(db *gorm.DB) error {
	log.Info().Msg("Starting Data Seeding Process...")

	// 1. Seed Banes
	if err := seedBanes(db, "core-rules/banes/banes.yml"); err != nil {
		log.Error().Err(err).Msg("Failed to seed banes")
	}

	// 2. Seed Boons
	if err := seedBoons(db, "core-rules/boons/boons.yml"); err != nil {
		log.Error().Err(err).Msg("Failed to seed boons")
	}

	// 3. Seed Feats
	if err := seedFeats(db, "core-rules/feats/feats.yml"); err != nil {
		log.Error().Err(err).Msg("Failed to seed feats")
	}

	return nil
}

func seedBanes(db *gorm.DB, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}

	var parsed []ParsedBane
	if err := yaml.Unmarshal(data, &parsed); err != nil {
		return fmt.Errorf("unmarshal %s: %w", path, err)
	}

	log.Info().Int("count", len(parsed)).Msg("Parsed Banes")
	for _, p := range parsed {
		bane := Bane{
			Name:             p.Name,
			Tags:             pq.StringArray(p.Tags),
			PowerLevels:      pq.Int64Array(p.PowerLevels),
			AttackAttributes: pq.StringArray(p.AttackAttributes),
			AttackTypes:      pq.StringArray(p.AttackTypes),
			InvocationTime:   p.InvocationTime,
			Duration:         p.Duration,
			Description:      p.Description,
			Effect:           p.Effect,
			Special:          p.Special,
		}

		err := db.Where(Bane{Name: bane.Name}).Assign(bane).FirstOrCreate(&bane).Error
		if err != nil {
			log.Error().Err(err).Str("bane", bane.Name).Msg("Could not save bane")
		}
	}
	return nil
}

func seedBoons(db *gorm.DB, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}

	var parsed []ParsedBoon
	if err := yaml.Unmarshal(data, &parsed); err != nil {
		return fmt.Errorf("unmarshal %s: %w", path, err)
	}

	log.Info().Int("count", len(parsed)).Msg("Parsed Boons")
	for _, p := range parsed {
		boon := Boon{
			Name:            p.Name,
			Tags:            pq.StringArray(p.Tags),
			InvocationTime:  p.InvocationTime,
			Duration:        p.Duration,
			Description:     p.Description,
			Effect:          p.Effect,
			Special:         p.Special,
			AttributePrereq: p.AttributePrereq,
			Cost:            p.Cost,
		}

		err := db.Where(Boon{Name: boon.Name}).Assign(boon).FirstOrCreate(&boon).Error
		if err != nil {
			log.Error().Err(err).Str("boon", boon.Name).Msg("Could not save boon")
		}
	}
	return nil
}

func seedFeats(db *gorm.DB, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}

	var parsed []ParsedFeat
	if err := yaml.Unmarshal(data, &parsed); err != nil {
		return fmt.Errorf("unmarshal %s: %w", path, err)
	}

	log.Info().Int("count", len(parsed)).Msg("Parsed Feats")
	for _, p := range parsed {
		feat := Feat{
			Name:         p.Name,
			Cost:         pq.Int64Array(p.Cost),
			Description:  p.Description,
			Prerequisite: p.Prerequisite,
			Effect:       p.Effect,
			Special:      p.Special,
		}

		err := db.Where(Feat{Name: feat.Name}).Assign(feat).FirstOrCreate(&feat).Error
		if err != nil {
			log.Error().Err(err).Str("feat", feat.Name).Msg("Could not save feat")
		}
	}
	return nil
}

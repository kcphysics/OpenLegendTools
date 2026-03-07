package main

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

// getBanes returns all parsed Banes.
func getBanes(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var banes []Bane
		if err := db.Find(&banes).Error; err != nil {
			log.Error().Err(err).Msg("Failed to query banes")
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(banes)
	}
}

// getBoons returns all parsed Boons.
func getBoons(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var boons []Boon
		if err := db.Find(&boons).Error; err != nil {
			log.Error().Err(err).Msg("Failed to query boons")
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(boons)
	}
}

// getFeats returns all parsed Feats.
func getFeats(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var feats []Feat
		if err := db.Find(&feats).Error; err != nil {
			log.Error().Err(err).Msg("Failed to query feats")
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(feats)
	}
}

// createCharacter creates a new character.
func createCharacter(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var char Character
		if err := json.NewDecoder(r.Body).Decode(&char); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if err := db.Create(&char).Error; err != nil {
			log.Error().Err(err).Msg("Failed to create character")
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(char)
	}
}

// getCharacters returns all characters.
func getCharacters(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var characters []Character
		if err := db.Preload("Boons").Preload("Feats").Find(&characters).Error; err != nil {
			log.Error().Err(err).Msg("Failed to query characters")
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(characters)
	}
}

// getCharacter returns a specific character by ID.
func getCharacter(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idParam := chi.URLParam(r, "id")
		id, err := strconv.Atoi(idParam)
		if err != nil {
			http.Error(w, "Invalid character ID", http.StatusBadRequest)
			return
		}

		var char Character
		if err := db.Preload("Boons").Preload("Feats").First(&char, id).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				http.Error(w, "Character not found", http.StatusNotFound)
			} else {
				log.Error().Err(err).Msg("Failed to query character")
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(char)
	}
}

// updateCharacter updates an existing character.
func updateCharacter(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idParam := chi.URLParam(r, "id")
		id, err := strconv.Atoi(idParam)
		if err != nil {
			http.Error(w, "Invalid character ID", http.StatusBadRequest)
			return
		}

		var existingChar Character
		if err := db.Preload("Boons").Preload("Feats").First(&existingChar, id).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				http.Error(w, "Character not found", http.StatusNotFound)
			} else {
				log.Error().Err(err).Msg("Failed to query character")
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}

		var updateData Character
		if err := json.NewDecoder(r.Body).Decode(&updateData); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Update base fields (excluding ID, etc that gorm protects)
		// We use Updates which only updates non-zero fields or use full Save
		existingChar.Name = updateData.Name
		existingChar.PlayerName = updateData.PlayerName
		existingChar.Campaign = updateData.Campaign
		existingChar.Description = updateData.Description
		existingChar.Level = updateData.Level
		existingChar.XP = updateData.XP
		
		existingChar.Agility = updateData.Agility
		existingChar.Fortitude = updateData.Fortitude
		existingChar.Might = updateData.Might
		existingChar.Learning = updateData.Learning
		existingChar.Logic = updateData.Logic
		existingChar.Perception = updateData.Perception
		existingChar.Will = updateData.Will
		existingChar.Deception = updateData.Deception
		existingChar.Persuasion = updateData.Persuasion
		existingChar.Presence = updateData.Presence
		existingChar.Alteration = updateData.Alteration
		existingChar.Creation = updateData.Creation
		existingChar.Energy = updateData.Energy
		existingChar.Entropy = updateData.Entropy
		existingChar.Influence = updateData.Influence
		existingChar.Movement = updateData.Movement
		existingChar.Prescience = updateData.Prescience
		existingChar.Protection = updateData.Protection

		if err := db.Save(&existingChar).Error; err != nil {
			log.Error().Err(err).Msg("Failed to save character updates")
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		// Update relationships
		if err := db.Model(&existingChar).Association("Boons").Replace(updateData.Boons); err != nil {
			log.Error().Err(err).Msg("Failed to update character boons")
		}
		if err := db.Model(&existingChar).Association("Feats").Replace(updateData.Feats); err != nil {
			log.Error().Err(err).Msg("Failed to update character feats")
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(existingChar)
	}
}

// deleteCharacter deletes a character.
func deleteCharacter(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idParam := chi.URLParam(r, "id")
		id, err := strconv.Atoi(idParam)
		if err != nil {
			http.Error(w, "Invalid character ID", http.StatusBadRequest)
			return
		}

		if err := db.Delete(&Character{}, id).Error; err != nil {
			log.Error().Err(err).Msg("Failed to delete character")
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

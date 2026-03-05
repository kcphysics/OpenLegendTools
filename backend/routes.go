package main

import (
	"encoding/json"
	"net/http"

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

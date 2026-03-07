package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/lib/pq"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// setupTestDB creates an in-memory SQLite database for testing
func setupTestDB() *gorm.DB {
	// Suppress logs during tests
	log.Logger = zerolog.Nop()

	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		panic("failed to connect to test database")
	}

	// Migrate schemas
	err = db.AutoMigrate(&Bane{}, &Boon{}, &Feat{}, &Character{})
	if err != nil {
		panic("failed to migrate test database")
	}

	return db
}

// setupRouter initializes the router with our subroutes
func setupRouter(db *gorm.DB) *chi.Mux {
	r := chi.NewRouter()

	r.Route("/api/compendium", func(r chi.Router) {
		r.Get("/banes", getBanes(db))
		r.Get("/boons", getBoons(db))
		r.Get("/feats", getFeats(db))
	})

	r.Route("/api/characters", func(r chi.Router) {
		r.Post("/", createCharacter(db))
		r.Get("/", getCharacters(db))
		r.Get("/{id}", getCharacter(db))
		r.Put("/{id}", updateCharacter(db))
		r.Delete("/{id}", deleteCharacter(db))
	})
	return r
}

func TestCharacterEndpoints(t *testing.T) {
	// Clean up environment variables to not conflict with local dev
	os.Unsetenv("DB_HOST")
	
	db := setupTestDB()
	r := setupRouter(db)

	t.Run("Create Character", func(t *testing.T) {
		charData := Character{
			Name:       "Test Hero",
			PlayerName: "Tester",
			Level:      1,
			Agility:    3,
			Fortitude:  2,
		}
		
		payload, _ := json.Marshal(charData)
		req, _ := http.NewRequest("POST", "/api/characters/", bytes.NewBuffer(payload))
		req.Header.Set("Content-Type", "application/json")
		
		recorder := httptest.NewRecorder()
		r.ServeHTTP(recorder, req)

		if status := recorder.Code; status != http.StatusCreated {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
		}

		var createdChar Character
		json.NewDecoder(recorder.Body).Decode(&createdChar)
		
		if createdChar.ID == 0 {
			t.Errorf("Expected character ID to be set, got 0")
		}
		if createdChar.Name != "Test Hero" {
			t.Errorf("Expected character name 'Test Hero', got %s", createdChar.Name)
		}
	})

	t.Run("Get All Characters", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/characters/", nil)
		recorder := httptest.NewRecorder()
		r.ServeHTTP(recorder, req)

		if status := recorder.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var characters []Character
		json.NewDecoder(recorder.Body).Decode(&characters)
		
		if len(characters) < 1 {
			t.Errorf("Expected at least 1 character, got %d", len(characters))
		}
	})

	t.Run("Get Single Character", func(t *testing.T) {
		// First verify we can get char with id 1
		req, _ := http.NewRequest("GET", "/api/characters/1", nil)
		recorder := httptest.NewRecorder()
		r.ServeHTTP(recorder, req)

		if status := recorder.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var char Character
		json.NewDecoder(recorder.Body).Decode(&char)
		if char.ID != 1 {
			t.Errorf("Expected character ID 1, got %d", char.ID)
		}
	})

	t.Run("Update Character", func(t *testing.T) {
		updateData := map[string]interface{}{
			"name":  "Updated Hero",
			"level": 2,
			"might": 4, // newly set value
		}
		
		payload, _ := json.Marshal(updateData)
		req, _ := http.NewRequest("PUT", "/api/characters/1", bytes.NewBuffer(payload))
		req.Header.Set("Content-Type", "application/json")
		
		recorder := httptest.NewRecorder()
		r.ServeHTTP(recorder, req)

		if status := recorder.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		// Verify in DB that might actually updated
		var updatedChar Character
		db.First(&updatedChar, 1)
		
		if updatedChar.Name != "Updated Hero" {
			t.Errorf("Expected character name 'Updated Hero', got %s", updatedChar.Name)
		}
		if updatedChar.Level != 2 {
			t.Errorf("Expected character level 2, got %d", updatedChar.Level)
		}
		if updatedChar.Might != 4 {
			t.Errorf("Expected character might 4, got %d", updatedChar.Might)
		}
	})

	t.Run("Delete Character", func(t *testing.T) {
		// Delete character with id 1
		req, _ := http.NewRequest("DELETE", "/api/characters/1", nil)
		recorder := httptest.NewRecorder()
		r.ServeHTTP(recorder, req)

		if status := recorder.Code; status != http.StatusNoContent {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
		}

		// Verify deletion
		var char Character
		res := db.First(&char, 1)
		if res.Error != gorm.ErrRecordNotFound {
			t.Errorf("Expected gorm.ErrRecordNotFound, got %v", res.Error)
		}
	})

	// Add more records to verify relationships map correctly logic
	t.Run("Create Character With Boons and Feats", func(t *testing.T) {
		// Insert mock data into DB
		boon1 := Boon{Name: "Flight", Cost: 2}
		db.Create(&boon1)
		
		feat1 := Feat{Name: "Tough", Cost: pq.Int64Array{3}}
		db.Create(&feat1)

		charData := Character{
			Name: "Magic Dude",
			Boons: []Boon{boon1},
			Feats: []Feat{feat1},
		}

		payload, _ := json.Marshal(charData)
		req, _ := http.NewRequest("POST", "/api/characters/", bytes.NewBuffer(payload))
		req.Header.Set("Content-Type", "application/json")
		
		recorder := httptest.NewRecorder()
		r.ServeHTTP(recorder, req)

		if status := recorder.Code; status != http.StatusCreated {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
		}

		var createdChar Character
		json.NewDecoder(recorder.Body).Decode(&createdChar)
		
		// We have to reload from DB to ensure associations saved correctly
		var loadedChar Character
		db.Preload("Boons").Preload("Feats").First(&loadedChar, createdChar.ID)
		
		if len(loadedChar.Boons) != 1 {
			t.Errorf("Expected 1 Boon, got %d", len(loadedChar.Boons))
		}
		if len(loadedChar.Feats) != 1 {
			t.Errorf("Expected 1 Feat, got %d", len(loadedChar.Feats))
		}
		if loadedChar.Boons[0].Name != "Flight" {
			t.Errorf("Expected Boon 'Flight', got '%s'", loadedChar.Boons[0].Name)
		}
	})
}

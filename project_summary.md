# Open Legend Tools - Project Summary

## Overview
The goal of this project is to build an interactive, step-by-step Character Creation tool for the Open Legend RPG. This tool supports level 1 characters, features point-buy and quick build systems, includes a compendium browser, and provides an interactive character sheet that can be saved to a database.

## Architecture Stack
The project is built using a modern, containerized stack defined via `docker-compose.yml`:
- **Database (PostgreSQL)**: Relational data storage for character stats and compendium data.
- **Backend (Go)**: A RESTful API utilizing GORM for database interactions and `zerolog` for structured logging. It is responsible for parsing core rules data (YAML) and seeding it into the database, as well as handling character persistence.
- **Frontend (Svelte + Vite)**: A Single Page Application (SPA) utilizing Svelte stores for state management and client-side routing.
- **Authentication**: Social authentication (Google) is planned but currently mocked out to facilitate local development.

## Task Tracking

- [x] **Project Initialization**
  - [x] Clone core rules
  - [x] Add core-rules to .gitignore
  - [x] Determine technology stack config
- [x] **Review Core Rules**
  - [x] Read rule markdown files
- [x] **Character Creation Tool - Planning**
  - [x] Investigate rules data format
  - [x] Draft implementation plan
  - [x] Await user approval
- [x] **Character Creation Tool - Infrastructure**
  - [x] Create docker-compose.yml (Postgres, Go backend, Svelte frontend)
  - [x] Setup Go project (zerolog, GORM, Postgres driver)
  - [x] Setup Svelte project via Vite
- [ ] **Character Creation Tool - Backend API**
  - [x] **Character Creation Tool - Frontend Web App**
  - [x] Scaffold step-by-step wizard UI
  - [x] Implement point-buy and quick build logic
  - [x] Create Character Sheet view
  - [x] Wire up save functionality to Backend API
- [x] **Character Creation Tool - Perks & Flaws**
  - [x] Add `Perks` and `Flaws` arrays of strings to `models.go` Character struct (and re-migrate DB)
  - [x] Add Form Inputs to Step 1 Basics for Users to enter custom Perks and Flaws
  - [x] Render the Perks and Flaws on the `CharacterSheet.svelte` component
- [x] **Character Creation Tool - Prebuilt Attributes & Campaigns**
  - [x] Implement Prebuilt Point Loadouts in Step 2 of the Wizard
  - [x] Create Campaign UI/UX to view grouped characters

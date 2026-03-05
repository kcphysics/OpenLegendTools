# Open Legend Tools - AI Guidelines & Project Standards

When working on this project, future LLMs and AI assistants must adhere to the following standards established for the codebase. Please read these specific instructions whenever adding or editing features in the project.

## Development Standards
1. **Unit Testing**: Code should be comprehensively unit tested. Both the Go backend and Svelte frontend components require unit tests. Do not submit or plan features without accounting for their unit tests.
2. **Integration Testing**: Integration tests should be provided whenever possible, particularly for the Go API. (Frontend integration tests requiring Web Browser automation are acknowledged as difficult and are optional unless explicitly requested).

## Backend (Go) specific
1. **Logging**: Use **Zerolog** (`github.com/rs/zerolog`) for all Server Logging. Do not use the standard `log` library or other third-party loggers.
2. **Data Abstraction**: Utilize a Database Abstraction Layer (DAL) and an ORM to keep the database interchangeable (e.g., swapping between local PostgreSQL and cloud-managed DBs) via configuration.

## Infrastructure & Authentication
1. **Login**: The application uses Social Login, strictly defaulting to Google.
2. **Secrets & Environment Variables**: No credentials should ever be hardcoded. Google OAuth and database credentials will be supplied via environment variables passed into the containers at runtime. 

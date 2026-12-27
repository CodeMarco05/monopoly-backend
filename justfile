# Variables from .env are passed to all recipes
set dotenv-load

# List all recipes
default:
    @just --list

# Run the API server
run:
    go run ./cmd/api

# Generate Go code from the SQL queries
generate:
    go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.32.0 generate

# Create a new SQL migration
migration name:
    go run github.com/pressly/goose/v3/cmd/goose@v3.30.2 -s -dir database/migrations create {{name}} sql

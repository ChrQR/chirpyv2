include .env
export

run:
	@air

sqlc:
	@echo "Generating SQL code with sqlc..."
	@sqlc generate
	@echo "SQL code generation complete"

up:
	cd internal/database/migrations && goose postgres ${DB_URL} up

down:
	cd internal/database/migrations && goose postgres ${DB_URL} down

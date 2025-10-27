include .env
export $(shell sed 's/=.*//' .env)

migration-up:
	cd sql/schema && goose postgres "$(DB_URL)" up

migration-down:
	cd sql/schema && goose postgres "$(DB_URL)" down
generate:
	sqlc generate

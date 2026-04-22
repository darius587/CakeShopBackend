DB_URL=postgres://postgres:201105@localhost:5432/cakeshop?sslmode=disable

migrate-up:
	migrate -path migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path migrations -database "$(DB_URL)" down

migrate-force:
	migrate -path migrations -database "$(DB_URL)" force $(v)

migrate-create:
	migrate create -ext sql -dir migrations -seq $(name)

run:
	go run main.go

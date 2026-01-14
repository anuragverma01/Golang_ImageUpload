postgres:
	docker run --name images \
	-e POSTGRES_USER=root \
	-e POSTGRES_PASSWORD=secret \
	-p 5432:5432 \
	-d postgres:16.11-alpine3.23

createdb:
	docker exec -it images createdb -U root images

dropdb:
	docker exec -it images dropdb -U root --if-exists images

migrateup:
	migrate -path db/migration -database "postgres://root:secret@localhost:5432/images?sslmode=disable" -verbose up

migratedown:
	migrate -path db/migration -database "postgres://root:secret@localhost:5432/images?sslmode=disable" -verbose down

sqlc:
	sqlc generate 

test:
	go test -v -cover ./...	

server:
	go run main.go

.PHONY: postgres createdb dropdb migrateup migratedown sqlc test server
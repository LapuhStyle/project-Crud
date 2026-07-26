run:
	go run cmd/app/main.go

start-sql:
	docker compose up -d

stop-sql:
	docker compose down -v
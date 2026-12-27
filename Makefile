include .env
export
migrate-up:
	migrate -path migrations -database $(CONN_STRING) up
migrate-down:
	migrate -path migrations -database $(CONN_STRING) down
service-deploy:
	docker compose up -d 
service-stop:
	docker compose down
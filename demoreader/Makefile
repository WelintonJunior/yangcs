migrate_up:
	@go run main.go migrate -o up

migrate_down:
	@go run main.go migrate -o down

worker_up:
	@go run main.go worker_up

sql_up:
	@echo "Iniciando PostgreSQL..."
	@docker run \
		--name postgres_cs \
		-e POSTGRES_USER=postgres \
		-e POSTGRES_PASSWORD=1234 \
		-e POSTGRES_DB=yangcs \
		-p 5432:5432 \
		-d postgres:17

	@echo "Aguardando inicialização..."
	@sleep 10

	@echo "PostgreSQL iniciado com sucesso!"

sql_down:
	@docker stop postgres_cs

sql_rm:
	@docker rm postgres_cs
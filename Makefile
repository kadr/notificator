export BROKER_URL=amqp://admin:secure_password@rabbitmq:5672/

up:
	docker compose up -d && docker compose logs -f web consumer
build:
	docker compose up --build -d && docker compose logs -f web consumer

down:
	docker compose down
logs:
	docker compose logs -f --tail=300 $(CON)
restart:
	docker compose down && docker compose up -d
ps:
	docker compose ps

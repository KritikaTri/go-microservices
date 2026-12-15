COMPOSE ?= docker compose

.PHONY: up up_build down

up:
	$(COMPOSE) up -d

up_build:
	$(COMPOSE) up --build -d

down:
	$(COMPOSE) down
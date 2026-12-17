COMPOSE ?= docker compose

.PHONY: up up_build down deploy_swarm undeploy_swarm deploy_k8s

deploy_swarm:
	docker swarm init 2>/dev/null || true
	docker stack deploy -c swarm.yml go-microservices

undeploy_swarm:
	docker stack rm go-microservices

deploy_k8s:
	kubectl apply -f k8s -f ingress.yml

up:
	$(COMPOSE) up -d

up_build:
	$(COMPOSE) up --build -d

down:
	$(COMPOSE) down
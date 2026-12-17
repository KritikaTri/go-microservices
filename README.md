# go-microservices

This is a project consisting of 6 different microservices written in GoLang. This is an End-to-End Distributed System that uses different protocols like rpc, GRPC , REST API's and Queueing Systems for communication between the services.

The main goal of this project is to provide a clear and concise understanding of the communication mechanisms utilized by this microservice architecture-based distributed system. By doing so, users can gain a comprehensive understanding of how the system operates and how these communication mechanisms enable seamless integration between different software services, leading to a more efficient and scalable application.

![Project Architecture](go-micro-arch.png)

## Services

| Service | Responsibility | Folder |
| --- | --- | --- |
| Authentication | Validates users with PostgreSQL-backed credentials. | [authentication-service](authentication-service/) |
| Broker | Public API entry point for authentication, logging, events, and mail. | [broker-service](broker-service/) |
| Frontend | Browser UI for exercising the microservice workflows. | [front-end](front-end/) |
| Listener | Consumes RabbitMQ events and forwards log entries. | [listener-service](listener-service/) |
| Logger | Stores log entries in MongoDB and exposes RPC/gRPC logging APIs. | [logger-service](logger-service/) |
| Mail | Sends messages through the configured SMTP server or local MailHog. | [mail-service](mail-service/) |


The primary deployment target is Kubernetes.

## Prerequisites

- Go 1.21 or newer
- Docker or Podman
- `kubectl`
- Minikube or another Kubernetes cluster

## Install dependencies

Run this from the repository root:

```bash
for service in authentication-service broker-service front-end listener-service logger-service mail-service; do
	(cd "$service" && go mod download)
done
```

## Run locally

Start the complete local stack with Docker Compose:

```bash
cd project
docker compose up --build
```

The broker is available at `http://localhost:8082` and the frontend at `http://localhost:8083`.

## Run on Kubernetes

Optional: use your own container registry images, then apply the Kubernetes resources:

```bash
cd project
make deploy_k8s
```

The manifests are in `project/k8s`, with ingress rules in `project/ingress.yml`.

## Demo video

[Watch the project demo video](docs/demo.webm)

FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o frontEndApp ./cmd/web

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/frontEndApp .

EXPOSE 8082

CMD ["./frontEndApp"]
FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o booking-service ./services/booking/cmd/api/main.go

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o booking-worker ./services/booking/cmd/worker/main.go


FROM alpine:latest

WORKDIR /app

RUN apk add --no-cache ca-certificates && update-ca-certificates

COPY --from=builder /app/booking-service .
COPY --from=builder /app/booking-worker .
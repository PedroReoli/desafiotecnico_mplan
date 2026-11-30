FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/api ./cmd/api

FROM alpine:3.21

RUN apk add --no-cache tzdata ca-certificates

WORKDIR /app

COPY --from=builder /bin/api /app/api
COPY migrations /app/migrations
COPY seeds /app/seeds

EXPOSE 8080

ENTRYPOINT ["/app/api"]

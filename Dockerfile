# ---------------- Builder Stage ----------------
FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git gcc musl-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Enable CGO for SQLite
ENV CGO_ENABLED=1

# Build server binary with SQLite driver
RUN go build -tags "sqlite" -o /app/bin/server ./cmd/api/main.go

# Build migrate binary with SQLite support
RUN go install -tags "sqlite" github.com/golang-migrate/migrate/v4/cmd/migrate@latest \
    && go install github.com/golang-migrate/migrate/v4/database/sqlite3

# ---------------- Runtime Stage ----------------
FROM alpine:3.18

# Required for CGO and SQLite
RUN apk add --no-cache tzdata git gcc musl-dev sqlite sqlite-dev bash

WORKDIR /app

# Copy server binary
COPY --from=builder /app/bin/server /app/server

# Copy migrate binary
COPY --from=builder /go/bin/migrate /app/migrate

# Copy migrations folder
COPY ./cmd/migrate/migrations ./cmd/migrate/migrations

# Copy entrypoint script
COPY docker-entrypoint.sh /app/docker-entrypoint.sh
RUN chmod +x /app/docker-entrypoint.sh

# Create data folder for SQLite
RUN mkdir -p /app/data

# Expose port
EXPOSE 8080

# Environment variables
ENV DATABASE_URL=sqlite3:///app/data/data.db
ENV REDIS_ADDR=redis:6379

# Entrypoint
ENTRYPOINT ["/app/docker-entrypoint.sh"]

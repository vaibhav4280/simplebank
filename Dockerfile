
# =========================
# Build stage
# =========================
FROM golang:1.26.8-alpine AS builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache curl tar

# Copy source code
COPY . .

# Build Go application
RUN CGO_ENABLED=0 GOOS=linux go build -o main main.go

# Download and extract migration tool
RUN curl -fL https://github.com/golang-migrate/migrate/releases/download/v4.20.1/migrate.linux-amd64.tar.gz \
    -o migrate.tar.gz \
    && tar -xzf migrate.tar.gz \
    && chmod +x migrate


# =========================
# Run stage
# =========================
FROM alpine:3.22

WORKDIR /app

# Copy executables
COPY --from=builder /app/main .
COPY --from=builder /app/migrate .

# Copy configuration
COPY app.env .

# Copy scripts
COPY start.sh .
COPY wait-for.sh .
COPY frontend ./frontend

# Copy database migrations
COPY db/migration ./migration

# Permissions
RUN chmod +x main migrate start.sh wait-for.sh

EXPOSE 8080 9090

ENTRYPOINT ["/app/start.sh"]
CMD ["/app/main"]
# 1. Use official Go image
FROM golang:1.25.1-alpine AS builder

WORKDIR /app

# 2. Copy go files
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# 3. Build static binary
RUN go build -o auth-server ./cmd/server

# 4. Small runtime image
FROM alpine:3.20

WORKDIR /app
COPY --from=builder /app/auth-server /app/auth-server

EXPOSE 8080

CMD ["/app/auth-server"]
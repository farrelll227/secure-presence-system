# Stage 1: Build
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Copy file dependency Go
COPY go.mod go.sum ./
RUN go mod download

# Copy seluruh kode sumber
COPY . .

# Build binary yang statis
RUN CGO_ENABLED=0 GOOS=linux go build -o api-gateway main.go

# Stage 2: Final Image yang ringan
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/api-gateway .

EXPOSE 8080
CMD ["./api-gateway"]
# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /build

# Install build dependencies
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build binaries
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o probe cmd/probe/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o dns cmd/dns/main.go

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Copy binaries from builder
COPY --from=builder /build/probe .
COPY --from=builder /build/dns .

# Copy config
COPY config /app/config

EXPOSE 8080 53/udp

CMD ["/app/probe"]

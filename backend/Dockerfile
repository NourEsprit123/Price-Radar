# Stage 1: Build
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Copy all source code (needed before go mod tidy to resolve imports)
COPY go.mod ./
COPY . .

# Generate go.sum and download all dependencies
RUN go mod tidy

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/api ./cmd/api

# Stage 2: Run
FROM alpine:3.20

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/api .

EXPOSE 8080

CMD ["/app/api"]

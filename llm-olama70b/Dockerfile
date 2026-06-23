# ===== Stage 1: Build =====
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Salin file modul dan download dependencies
COPY go.mod ./
RUN go mod download

# Salin seluruh source code
COPY . .

# Build binary yang ringan (tanpa CGO)
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/api/main.go


# ===== Stage 2: Runtime =====
FROM alpine:3.20

WORKDIR /app

# Salin binary dan folder static dari stage builder
COPY --from=builder /app/server .
COPY --from=builder /app/static ./static

EXPOSE 8080

CMD ["./server"]

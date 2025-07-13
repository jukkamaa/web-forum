# Build stage (with cgo enabled)
FROM golang:1.24 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

# CGO_ENABLED=1 by default in Debian, so don't set CGO_ENABLED=0!
COPY . .
RUN go build -o app

# Runtime stage
FROM debian:bookworm-slim

WORKDIR /app

# Install sqlite3 dependencies
RUN apt-get update && apt-get install -y sqlite3 libsqlite3-0 && rm -rf /var/lib/apt/lists/*

# Copy compiled binary + frontend + db
COPY --from=builder /app/app .
COPY --from=builder /app/Frontend/html ./Frontend/html
COPY --from=builder /app/Frontend/css ./Frontend/css
COPY --from=builder /app/Frontend/assets ./Frontend/assets
COPY --from=builder /app/notes.db ./

EXPOSE 8080

CMD ["./app"]

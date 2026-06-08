# Multi-stage Build: App + Dependencies in einem Container
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Installiere yt-dlp und andere Abhängigkeiten
RUN apk add --no-cache \
    git \
    ffmpeg \
    wget \
    && go install github.com/yt-dlp/yt-dlp@latest

# Kopiere Go-Module herunter
COPY go.mod ./
COPY go.sum ./
RUN go mod download

# Kopiere Quellcode und baue das Programm
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o money-printer .

# Final Stage: Minimalistischer Runtime-Container
FROM alpine:latest

WORKDIR /app

# Installiere benötigte Laufzeitabhängigkeiten
RUN apk add --no-cache \
    ca-certificates \
    ffmpeg \
    && adduser -D -S app

# Kopiere das kompilierte Programm
COPY --from=builder /app/money-printer .
COPY --from=builder /usr/local/bin/yt-dlp /usr/local/bin/yt-dlp

# Setze Berechtigungen
RUN chown -R app:app /app

# Starte als nicht-root Benutzer
USER app

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD wget --quiet --tries=1 --spider http://localhost:8080/health || exit 1

CMD ["./money-printer"]


# Multi-Stage Dockerfile für PactPilot
# Stage 1: Frontend bauen (Node.js)
FROM node:20-alpine AS frontend

WORKDIR /build/web
COPY web/package*.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# Stage 2: Backend bauen (Go)
FROM golang:1.27-alpine AS backend

WORKDIR /build

# Deps cachen
COPY go.mod go.sum ./
RUN go mod download

# Code + Frontend-Dist kopieren
COPY . .
COPY --from=frontend /build/web/dist ./web/dist

# Statisch bauen (kein CGO, für Alpine)
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o pactpilot ./cmd/pactpilot

# Stage 3: Runtime (Alpine, schlank)
FROM alpine:3.19

RUN apk --no-cache add ca-certificates

WORKDIR /app

# Binary + Daten-Volume
COPY --from=backend /build/pactpilot .
RUN mkdir -p /data
VOLUME /data

# Default-Config (überschreibbar via ENV)
ENV PACTPILOT_DB=/data/pactpilot.db
ENV PORT=8080

EXPOSE 8080

# Non-root user für Security
RUN adduser -D -u 1000 pactpilot && chown -R pactpilot:pactpilot /app /data
USER pactpilot

CMD ["./pactpilot"]
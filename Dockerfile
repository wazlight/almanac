# Stage 1: Build Vue 3 SPA
FROM node:24-alpine AS frontend-builder
WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Stage 2: Build static Go single binary with embedded frontend
FROM golang:1.27-alpine AS backend-builder
WORKDIR /app
COPY backend/go.mod backend/go.sum ./backend/
RUN cd backend && go mod download
COPY backend/ ./backend/
COPY --from=frontend-builder /app/backend/internal/webui/dist ./backend/internal/webui/dist
RUN cd backend && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /almanac ./cmd/server

# Stage 3: Minimal runtime
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=backend-builder /almanac /app/almanac
RUN mkdir -p /app/data
ENV ALMANAC_PORT=8080
ENV ALMANAC_DB_PATH=/app/data/almanac.db
EXPOSE 8080
VOLUME ["/app/data"]
CMD ["/app/almanac"]

# Stage 1: Build
FROM golang:1.25-alpine AS builder

WORKDIR /build

COPY server/go.mod server/go.sum ./
RUN go mod download

COPY server/ .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/server ./cmd/server

# Stage 2: Runtime
FROM alpine:3.20

RUN apk --no-cache add ca-certificates tzdata \
    && adduser -D -u 10001 appuser

WORKDIR /app

COPY --from=builder /app/server .

RUN mkdir -p uploads && chown -R appuser:appuser /app

USER appuser

EXPOSE 8000

CMD ["./server"]

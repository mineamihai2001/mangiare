FROM golang:1.26.1-alpine AS builder

RUN apk add --no-cache ca-certificates

WORKDIR /app

# Some sandboxed environments block writing to the Go sumdb cache.
ENV GOSUMDB=off

# Download dependencies first (better Docker layer caching).
COPY server/go.mod ./
RUN go mod download

# Copy the full server source.
COPY server/ ./

# Build the server binary.
# Assumes `server/` itself is a Go module whose default package builds into a runnable `main`.
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/mangiare-server ./


FROM alpine:3.20

RUN addgroup -S app && adduser -S app -G app

WORKDIR /app
COPY --from=builder /out/mangiare-server /app/mangiare-server

USER app

EXPOSE 8080
ENTRYPOINT ["/app/mangiare-server"]


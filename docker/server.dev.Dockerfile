FROM golang:1.26.1-alpine

RUN apk add --no-cache ca-certificates git

# Work inside the server directory.
WORKDIR /app/server

# Some environments block or restrict the Go proxy / sumdb.
ENV GOPROXY=direct
ENV GOSUMDB=off

# Pre-download dependencies for faster startup.
COPY server/go.mod server/go.sum ./
RUN go mod download

# Install hot reloader (using direct proxy + disabled sumdb).
RUN GOPROXY=direct GOSUMDB=off go install github.com/air-verse/air@latest
# Use Go's default GOPATH bin location.
ENV PATH="/go/bin:${PATH}"

# Copy app files (will be overridden by volume mounts in compose).
COPY server/ ./

EXPOSE 8080

CMD ["air", "-c", ".air.toml"]


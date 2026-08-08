# -------------------------
# Stage 1: Builder
# -------------------------
FROM golang:1.24 AS builder

WORKDIR /app

# Copy dependency files first.
# Docker can cache the dependency-download layer.
COPY go.mod go.sum ./

RUN go mod download

# Now copy the actual source code.
COPY . .

# Build a static Go binary.
RUN CGO_ENABLED=0 go build -o app


# -------------------------
# Stage 2: Runtime
# -------------------------
FROM scratch

# Copy ONLY the compiled application
# from the builder stage.
COPY --from=builder /app/app /app

# Start the server when the container starts.
ENTRYPOINT ["/app"]
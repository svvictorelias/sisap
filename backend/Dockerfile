# syntax=docker/dockerfile:1.7

# -----------------------------------------------------------------------------
# deps: shared module cache + toolchain
# -----------------------------------------------------------------------------
FROM golang:1.25-alpine AS deps
WORKDIR /app
ENV CGO_ENABLED=0 GOOS=linux
RUN apk add --no-cache git
COPY go.mod go.sum ./
RUN go mod download

# -----------------------------------------------------------------------------
# dev: hot-reload target used by docker-compose.override.yml
# -----------------------------------------------------------------------------
FROM deps AS dev
RUN go install github.com/air-verse/air@v1.52.3
COPY . .
EXPOSE 8080
CMD ["air", "-c", ".air.toml"]

# -----------------------------------------------------------------------------
# build: produce a statically linked binary
# -----------------------------------------------------------------------------
FROM deps AS build
COPY . .
RUN go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# -----------------------------------------------------------------------------
# runtime: minimal distroless image
# -----------------------------------------------------------------------------
FROM gcr.io/distroless/static-debian12:nonroot AS runtime
WORKDIR /
COPY --from=build /out/server /server
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/server"]

# syntax=docker/dockerfile:1
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/kp-api ./cmd/api \
 && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/kpctl ./cmd/kpctl \
 && mkdir -p /out/data/storage

# distroless/static brings CA certificates and tzdata (Europe/Berlin), no shell.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/kp-api /out/kpctl /usr/local/bin/
COPY --from=build --chown=65532:65532 /out/data /data
USER nonroot:nonroot
ENV HTTP_ADDR=:8080 STORAGE_DIR=/data/storage
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/kp-api"]

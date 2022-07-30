FROM golang:1.19-alpine AS builder

RUN apk add --no-cache git gcc musl-dev

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=1 go build -ldflags="-s -w -X main.Version=$(git describe --tags --always)" \
    -o /build/terradiff ./cmd/terradiff

# ---

FROM alpine:3.17

RUN apk add --no-cache ca-certificates

COPY --from=builder /build/terradiff /usr/local/bin/terradiff

ENTRYPOINT ["terradiff"]

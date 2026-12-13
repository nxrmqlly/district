FROM golang:1.26.5-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/district .

# ---

FROM alpine:3.22 AS runner

RUN addgroup -S district && \
    adduser -S -G district district

COPY --from=builder /out/district /usr/local/bin/district

WORKDIR /data

USER district

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/district"]

FROM golang:1.25-bookworm AS builder

WORKDIR /build

COPY main.go .
COPY index.gohtml .

RUN CGO_ENABLED=0 GOOS=linux go build -o corporate-website main.go

FROM debian:stable-slim

WORKDIR /app

COPY --from=builder /build/corporate-website /app/corporate-website
COPY --from=builder /build/index.gohtml /app/index.gohtml

CMD ["/app/corporate-website"]

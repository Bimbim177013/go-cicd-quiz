# Tahap 1: compile aplikasi Go
FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod ./
COPY *.go ./
RUN CGO_ENABLED=0 go build -o server .

# Tahap 2: image akhir yang kecil, hanya berisi hasil compile
FROM alpine:3.23
RUN adduser -D appuser
USER appuser
COPY --from=builder /app/server /server
EXPOSE 8080
ENTRYPOINT ["/server"]

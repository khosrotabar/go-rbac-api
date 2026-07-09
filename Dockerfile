FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/httpserver ./cmd/httpserver

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /bin/httpserver /usr/local/bin/httpserver
COPY config ./config

EXPOSE 8080

CMD ["httpserver"]


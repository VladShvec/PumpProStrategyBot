# syntax=docker/dockerfile:1

FROM golang:1.25-alpine AS builder
WORKDIR /src


RUN apk add --no-cache git ca-certificates && \
   go get github.com/golang-migrate/migrate/v4 && \
   go get github.com/golang-migrate/migrate/v4/database/pgx && \
   go get github.com/golang-migrate/migrate/v4/source/file && \
   go get github.com/jackc/pgx/v5 && \ go mod tidy

# Копируем go.mod. go.sum может не существовать — это ок.
COPY go.mod ./

# Скачаем зависимости (появится кеш модулей в слое)
RUN go mod download

# Копируем весь проект
COPY . .

# Сгенерим go.sum внутри контейнера (и приведём зависимости в порядок)
RUN go mod tidy

# (необязательно) быстрый sanity-check: покажем, что cmd/bot реально существует
RUN ls -la cmd/bot && find cmd/bot -maxdepth 1 -name "*.go" -print

# Build
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /out/bot ./cmd/bot

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && update-ca-certificates

WORKDIR /app
COPY --from=builder /out/bot /app/bot

RUN addgroup -S app && adduser -S app -G app
USER app

ENV TZ=Asia/Yerevan
ENTRYPOINT ["/app/bot"]
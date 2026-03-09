FROM golang:1.25-alpine

WORKDIR /src
RUN apk add --no-cache git ca-certificates

RUN go install github.com/air-verse/air@latest

CMD ["air", "-c", "docker/dev/.air.toml"]
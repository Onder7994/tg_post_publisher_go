FROM golang:1.23.5-alpine3.21 AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/tg-publisher ./cmd/bot
RUN apk add --no-cache ca-certificates && update-ca-certificates

FROM scratch
WORKDIR /app

COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/tg-publisher ./tg-publisher
COPY --from=build /src/bot_config.ini ./bot_config.ini

ENTRYPOINT ["/app/tg-publisher"]
    
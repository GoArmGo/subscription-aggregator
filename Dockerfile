FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -ldflags "-s -w" -o /app/bin/server ./cmd/app/main.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/bin/server /app/bin/server

COPY config/config.yaml /app/config/config.yaml

RUN apk --no-cache add tzdata

EXPOSE 8080

CMD ["/app/bin/server"]
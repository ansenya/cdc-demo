FROM golang:1.24.1-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o /app/build .

FROM alpine:latest

RUN apk add --no-cache curl wget tzdata
ENV TZ=Europe/Moscow

WORKDIR /app
COPY --from=builder /app/build ./build

CMD ["/app/build"]

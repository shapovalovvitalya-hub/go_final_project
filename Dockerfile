FROM golang:1.25.6 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o scheduler .

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/scheduler .
COPY web ./web

RUN mkdir -p /app/data

ENV TODO_DBFILE=/app/data/scheduler.db

CMD ["./scheduler"]
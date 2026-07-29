FROM golang:1.25 AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go build -o scheduler .


FROM ubuntu:latest

WORKDIR /app

COPY --from=builder /app/scheduler .
COPY web ./web

RUN mkdir -p /app/data

ENV TODO_PORT=7540
ENV TODO_DBFILE=/app/data/scheduler.db

EXPOSE 7540

CMD ["./scheduler"]
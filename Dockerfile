FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o tasktracker .

FROM alpine:3.20

RUN apk --no-cache add tzdata
RUN adduser -D -s /bin/sh practicum

WORKDIR /app

COPY --from=builder /app/tasktracker .
COPY --from=builder /app/web ./web

RUN mkdir -p /app/data && chown -R practicum:practicum /app

USER practicum

ENV TODO_PORT=7540
ENV TODO_DBFILE=/app/data/scheduler.db

EXPOSE $TODO_PORT

VOLUME ["/app/data"]

CMD ["./tasktracker"]

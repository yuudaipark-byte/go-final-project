FROM golang:1.24-alpine AS builder

WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/todo .

FROM alpine:3.21

WORKDIR /app
COPY --from=builder /out/todo /app/todo
COPY web /app/web

ENV TODO_PORT=7540
ENV TODO_DBFILE=/data/scheduler.db

RUN mkdir -p /data
VOLUME ["/data"]
EXPOSE 7540

CMD ["/app/todo"]

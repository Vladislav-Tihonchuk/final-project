FROM golang:1.25.2 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download 
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server ./main.go
FROM ubuntu:latest
WORKDIR /app
COPY --from=builder /app/server .
COPY web ./web
EXPOSE 7540
ENV TODO_PORT=7540
ENV TODO_DB=/data/scheduler.db
ENV TODO_PASSWORD=secret
CMD ["./server"]
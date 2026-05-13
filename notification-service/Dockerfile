FROM golang:1.26.2 AS builder

WORKDIR /app

COPY go.mod go.sum .
COPY ./cmd ./cmd
COPY internal ./internal

RUN go mod tidy
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o notification ./cmd/main.go

FROM alpine:latest
WORKDIR /root/

COPY --from=builder /app/notification .

EXPOSE 8081

CMD ["./notification"]

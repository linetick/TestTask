FROM golang:1.24.5-alpine AS builder
WORKDIR /testtask
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o main .
FROM alpine:latest

WORKDIR /testtask
COPY --from=builder /testtask/main .
#COPY --from=builder /testtask/templates ./templates

EXPOSE 8080

CMD ["./main"]
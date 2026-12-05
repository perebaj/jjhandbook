FROM golang:1.27-alpine AS builder
WORKDIR /src
COPY main.go .
RUN go mod init demo-go-service && CGO_ENABLED=0 go build -o /demo-go-service .

FROM alpine:3.24.2
COPY --from=builder /demo-go-service /demo-go-service
EXPOSE 6060
ENTRYPOINT ["/demo-go-service"]

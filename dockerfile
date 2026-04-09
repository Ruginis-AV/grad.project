FROM golang:1.26.1 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o my_app ./main.go

FROM ubuntu:latest
WORKDIR /root/
COPY --from=builder /app/my_app .
COPY --from=builder /app/web ./web
RUN chmod -R 755 ./web
EXPOSE 7540
CMD ["./my_app"]
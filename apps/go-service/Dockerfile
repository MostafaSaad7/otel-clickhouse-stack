FROM golang:1.24-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /go-service .

FROM alpine:3.19
WORKDIR /app
COPY --from=builder /go-service .
EXPOSE 3000
CMD ["./go-service"]

FROM golang:alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /catalog-service ./cmd/app

FROM alpine:3.20

RUN apk --no-cache add ca-certificates

WORKDIR /app
COPY --from=builder /catalog-service /app/catalog-service

EXPOSE 8080 9090

ENTRYPOINT ["/app/catalog-service"]

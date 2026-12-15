FROM golang:1.25-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/fintu-api ./cmd/server

FROM alpine:3.21
RUN apk --no-cache add ca-certificates
WORKDIR /app

COPY --from=builder /bin/fintu-api /bin/fintu-api

EXPOSE 8080
ENTRYPOINT ["/bin/fintu-api"]

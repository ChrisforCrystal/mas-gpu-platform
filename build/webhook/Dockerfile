FROM golang:1.24 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o webhook-server ./cmd/webhook

FROM alpine:3.19
COPY --from=builder /app/webhook-server /usr/bin/webhook-server
CMD ["/usr/bin/webhook-server"]

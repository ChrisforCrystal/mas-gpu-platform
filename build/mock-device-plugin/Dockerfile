FROM golang:1.24 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o mock-device-plugin ./cmd/mock-device-plugin

FROM alpine:3.19
COPY --from=builder /app/mock-device-plugin /usr/bin/mock-device-plugin
CMD ["/usr/bin/mock-device-plugin"]

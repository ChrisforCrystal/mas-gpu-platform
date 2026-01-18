FROM golang:1.24 AS builder
WORKDIR /app

# Copy the standalone module definition first for caching
COPY cmd/scheduler-standalone/go.mod ./
RUN go mod download && go mod tidy

# Copy everything (source code)
COPY . .

# Build the scheduler
# We move to the directory where main.go is (which is now in /app since we copied . .)
# Wait, COPY . . copies root to /app. So cmd/scheduler-standalone is at /app/cmd/scheduler-standalone.
# But we copied go.mod to /app/go.mod above.
# So if we run go build in /app, it uses that go.mod.
# And main.go is NOT in /app, it is in /app/cmd/scheduler-standalone.
# So we need to point to it, OR move to that dir.
# But if we go build ./cmd/scheduler-standalone, it might work if we are in /app and go.mod is in /app and matches.

# Actually, cleaner approach:
WORKDIR /app/cmd/scheduler-standalone
RUN CGO_ENABLED=0 go build -o /custom-scheduler .

FROM alpine:3.19
COPY --from=builder /custom-scheduler /usr/bin/custom-scheduler
CMD ["/usr/bin/custom-scheduler"]

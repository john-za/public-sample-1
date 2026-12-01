FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY main.go ./
COPY cmd ./cmd

RUN CGO_ENABLED=0 GOOS=linux go build -o hello-world . && \
    CGO_ENABLED=0 GOOS=linux go build -o worker ./cmd/worker

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /app/hello-world /app/worker ./

EXPOSE 8080

# The web process; extra processes override this with their start command (e.g. /app/worker).
ENTRYPOINT ["./hello-world"]

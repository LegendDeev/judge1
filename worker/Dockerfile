FROM golang:1.21-alpine AS builder

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o worker .

FROM docker:29-cli

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=builder /build/worker .

RUN mkdir -p /tmp/codeexec

CMD ["./worker"]

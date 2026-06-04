FROM golang:1.26-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /out/as209131 \
    ./cmd/as209131

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app && adduser -S -G app app

WORKDIR /app

COPY --from=builder /out/as209131 /app/as209131
COPY --from=builder /src/templates /app/templates

USER app

ENV PORT=8080
EXPOSE 8080

ENTRYPOINT ["/app/as209131"]

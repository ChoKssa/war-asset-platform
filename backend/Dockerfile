# Builder stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/migrate ./cmd/migrate/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/indexer ./cmd/indexer/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/api ./cmd/api/main.go


FROM alpine:latest

WORKDIR /usr/src/app

RUN apk --no-cache add ca-certificates tzdata

COPY --from=builder /bin/migrate /usr/local/bin/migrate
COPY --from=builder /bin/indexer /usr/local/bin/indexer
COPY --from=builder /bin/api /usr/local/bin/api

RUN mkdir -p /usr/src/app/logs

CMD ["api"]

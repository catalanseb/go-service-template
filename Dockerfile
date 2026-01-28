FROM golang:1.23.1-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . ./
RUN go build -o /bin/{{SERVICE_NAME}} ./cmd/api

FROM alpine:3.19

RUN adduser -D -g '' appuser
USER appuser

COPY --from=builder /bin/{{SERVICE_NAME}} /usr/local/bin/{{SERVICE_NAME}}

EXPOSE {{SERVER_PORT}}

ENTRYPOINT ["/usr/local/bin/{{SERVICE_NAME}}"]

FROM golang:1.26-alpine AS builder
ARG SERVICE
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/app ./cmd/${SERVICE}

FROM alpine:3.20
RUN apk --no-cache add ca-certificates
WORKDIR /app
ENV HOME=/app
COPY --from=builder /out/app /usr/local/bin/app
USER 1000:1000
ENTRYPOINT ["app"]
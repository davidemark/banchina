FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o banchina .

FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata
ENV TZ=Europe/Rome
WORKDIR /app
COPY --from=builder /app/banchina .
COPY templates/ templates/
COPY static/ static/
EXPOSE 8080
CMD ["./banchina"]
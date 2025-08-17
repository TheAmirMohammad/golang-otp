# Build stage
FROM golang:1.25-alpine AS build
WORKDIR /app
COPY . .
RUN apk add --no-cache git ca-certificates && update-ca-certificates
ENV GOPROXY=https://proxy.golang.org,direct
RUN go install github.com/swaggo/swag/cmd/swag@latest && /go/bin/swag init -g cmd/server/main.go -o docs || true
RUN go mod tidy && go build -o server ./cmd/server

# Run stage
FROM alpine:3.20
WORKDIR /app
COPY --from=build /app/server .
COPY --from=build /app/docs ./docs
ENV HTTP_PORT=8080
EXPOSE 8080
CMD ["./server"]

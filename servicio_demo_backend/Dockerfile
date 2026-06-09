FROM golang:1.22-alpine AS build
WORKDIR /app
COPY . .
RUN go build -o order-service ./cmd/api

FROM alpine:3.20
WORKDIR /app
COPY --from=build /app/order-service .
EXPOSE 8080
CMD ["./order-service"]

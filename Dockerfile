FROM golang:1.21-alpine as builder

WORKDIR /app
COPY . .
RUN go mod tidy
RUN go build -o cms-api

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/cms-api .
COPY --from=builder /app/config ./config
COPY --from=builder /app/models ./models
COPY --from=builder /app/controllers ./controllers
COPY --from=builder /app/middleware ./middleware
COPY --from=builder /app/utils ./utils
COPY --from=builder /app/routes ./routes
COPY --from=builder /app/integration_test.go .
EXPOSE 8080
ENV DATABASE_DSN="host=localhost user=postgres password=123456 dbname=cms_api port=5432 sslmode=disable"
ENV JWT_SECRET="supersecret"
CMD ["./cms-api"]
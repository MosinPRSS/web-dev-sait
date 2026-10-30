# Стадия 1: Сборка приложения (Builder stage)
FROM golang:alpine AS builder

WORKDIR /app

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -ldflags="-s -w" -o /app/server .

# Стадия 2: Финальный легковесный образ (Runtime stage)
FROM alpine:3.21 AS runner

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt

RUN addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app

COPY --from=builder /app/server /app/server

# каталог для загруженных файлов и права на него для непривилегированного appuser
RUN mkdir -p /app/media && chown -R appuser:appgroup /app

USER appuser

EXPOSE 8000

ENTRYPOINT ["/app/server"]

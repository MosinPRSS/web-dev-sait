# Стадия 1: Сборка приложения (Builder stage)
FROM golang:alpine AS builder

WORKDIR /app

COPY . .

# Если каталог vendor/ присутствует — собираем офлайн с -mod=vendor, иначе стандартный go build
RUN if [ -d "vendor" ]; then \
        CGO_ENABLED=0 GOOS=linux go build -mod=vendor -ldflags="-s -w" -o /app/server . ; \
    else \
        CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/server . ; \
    fi

# Стадия 2: Финальный легковесный образ (Runtime stage)
FROM alpine:3.21 AS runner

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt

RUN addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app

COPY --from=builder /app/server /app/server

# Каталог для загруженных медиа-файлов и права для непривилегированного пользователя appuser
RUN mkdir -p /app/media && chown -R appuser:appgroup /app

USER appuser

EXPOSE 8000

ENTRYPOINT ["/app/server"]

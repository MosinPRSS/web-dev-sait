# Стадия 1: Сборка приложения (Builder stage)
FROM golang:alpine AS builder

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/server .

# Стадия 2: Финальный легковесный образ (Runtime stage)
FROM alpine:3.21 AS runner

RUN apk add --no-cache ca-certificates tzdata

RUN addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app

COPY --from=builder /app/server /app/server

# каталог для загруженных файлов и права на него для непривилегированного appuser;
# при первом монтировании пустого named volume Docker заберёт владельца из образа
RUN mkdir -p /app/media && chown -R appuser:appgroup /app

USER appuser

EXPOSE 8000

ENTRYPOINT ["/app/server"]

# Стадия 1: сборка статического бандла
FROM node:22-alpine AS builder

WORKDIR /app

# адрес API задаётся при сборке (docker compose передаёт его как build-arg);
# пустое значение -> клиент ходит по относительным путям /api, /media,
# которые проксирует nginx (см. nginx.conf)
ARG VITE_API_BASE_URL=""
ENV VITE_API_BASE_URL=$VITE_API_BASE_URL

COPY package.json package-lock.json ./
RUN npm ci

COPY . .
RUN npm run build

# Стадия 2: раздача статики через nginx
FROM nginx:1.27-alpine AS runner

# SPA-роутинг: все пути -> index.html
# /api и /media -> proxy к серверу (сервис "server" из docker-compose)
COPY nginx.conf /etc/nginx/conf.d/default.conf

COPY --from=builder /app/dist /usr/share/nginx/html

EXPOSE 80

ENTRYPOINT ["nginx", "-g", "daemon off;"]

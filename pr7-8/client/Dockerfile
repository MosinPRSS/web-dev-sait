# Стадия 1: сборка статического бандла
FROM node:22-alpine

WORKDIR /app

# адрес API задаётся при сборке (docker compose передаёт его как build-arg);
# пустое значение -> клиент ходит по относительным путям /api, /media,
# которые до сервера доносит proxy из vite.config.js
ARG VITE_API_BASE_URL=""
ENV VITE_API_BASE_URL=$VITE_API_BASE_URL

COPY package.json package-lock.json ./
RUN npm ci

COPY . .
RUN npm run build

EXPOSE 80

# vite preview раздаёт dist с SPA fallback (/product/... -> index.html);
# /api и /media проксируются на backend (BACKEND_URL из docker-compose)
CMD ["npm", "run", "preview", "--", "--host", "0.0.0.0", "--port", "80", "--strictPort"]

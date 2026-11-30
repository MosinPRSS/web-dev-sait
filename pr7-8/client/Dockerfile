FROM node:22-alpine

WORKDIR /app

# Копируем скомпилированный бандл dist и легковесный статический сервер со встроенным прокси
COPY dist ./dist
COPY server.js ./

EXPOSE 80

CMD ["node", "server.js"]

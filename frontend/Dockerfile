FROM node:22.21.1-alpine AS build
WORKDIR /src
COPY package*.json ./
RUN npm ci
COPY . .
RUN npm test && npm run build
FROM nginx:1.30.8-alpine3.24
RUN apk update && apk add --no-cache --upgrade 'libxml2' 'libxslt' 'nginx'
COPY --from=build /src/dist /usr/share/nginx/html
COPY nginx.conf /etc/nginx/templates/default.conf.template

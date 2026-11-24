FROM node:22.21.1-alpine AS build
WORKDIR /src
COPY package*.json ./
RUN npm ci
COPY . .
RUN npm test && npm run build
FROM nginx:1.30.6-alpine3.24
RUN apk add --no-cache 'libxslt=1.1.43-r4'
COPY --from=build /src/dist /usr/share/nginx/html
COPY nginx.conf /etc/nginx/templates/default.conf.template

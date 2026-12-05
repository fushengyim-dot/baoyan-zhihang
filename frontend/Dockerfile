FROM node:22.21.1-alpine AS build
WORKDIR /src
COPY package*.json ./
RUN npm ci
COPY . .
RUN npm test && npm run build
FROM nginx:1.30.8-alpine3.24
# busybox 1.37.0-r31 命中 CVE-2026-140044（HIGH，修复版 r32 已进 alpine 仓库），随基础镜像升级一并抬到 r32。
RUN apk update && apk upgrade --no-cache busybox busybox-binsh ssl_client && apk add --no-cache --upgrade 'libxml2' 'libxslt' 'nginx'
COPY --from=build /src/dist /usr/share/nginx/html
COPY nginx.conf /etc/nginx/templates/default.conf.template

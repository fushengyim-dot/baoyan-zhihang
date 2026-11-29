FROM golang:1.27.4-alpine AS go-base
FROM node:22.21.1-alpine
RUN apk add --no-cache python3 git
COPY --from=go-base /usr/local/go /usr/local/go
ENV PATH="/usr/local/go/bin:${PATH}"
WORKDIR /work
COPY compose.yaml ./.env.example ./
COPY .git ./.git
COPY backend ./backend
COPY mcp-server ./mcp-server
COPY frontend ./frontend
COPY scripts ./scripts
RUN cd backend && go mod download
RUN cd mcp-server && go mod download
RUN cd frontend && npm ci
CMD ["sh", "scripts/check_all.sh", "--inner"]

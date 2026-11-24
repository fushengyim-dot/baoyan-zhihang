FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY *.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/campus-tools .

FROM alpine:3.20
RUN adduser -D -u 10001 mcp
USER mcp
COPY --from=build /out/campus-tools /usr/local/bin/campus-tools
ENV MCP_ADDR=:8090
EXPOSE 8090
HEALTHCHECK --interval=15s --timeout=3s --start-period=5s --retries=3 CMD wget -qO- http://127.0.0.1:8090/health || exit 1
ENTRYPOINT ["/usr/local/bin/campus-tools"]

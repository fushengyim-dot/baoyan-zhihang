FROM qdrant/qdrant:v1.20.2 AS qdrant-upstream
RUN ldd /qdrant/qdrant

FROM golang:1.27.4-bookworm AS entrypoint-build
WORKDIR /src
COPY backend/go.mod ./go.mod
COPY backend/cmd/qdrant-entrypoint/ ./
RUN GOTOOLCHAIN=local CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/qdrant-entrypoint .

FROM gcr.io/distroless/cc-debian13:nonroot
WORKDIR /qdrant
COPY --from=qdrant-upstream --chown=0:0 /qdrant/qdrant /qdrant/qdrant
# 不带上游 dashboard 静态资源与 SBOM 附件：本项目只用 REST/gRPC，dashboard 是额外攻击面，
# 其内置前端依赖（react-router、node-tar 等）今天又披露 22 条 HIGH，而我们无法通过升级基础镜像消除。
COPY --from=qdrant-upstream --chown=0:0 /qdrant/config /qdrant/config
COPY --from=qdrant-upstream /lib/x86_64-linux-gnu/libunwind*.so* /lib/x86_64-linux-gnu/
COPY --from=qdrant-upstream /lib/x86_64-linux-gnu/liblzma.so.5* /lib/x86_64-linux-gnu/
COPY --from=qdrant-upstream /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=qdrant-upstream /usr/share/zoneinfo/Etc/UTC /usr/share/zoneinfo/Etc/UTC
COPY --from=entrypoint-build --chown=0:0 /out/qdrant-entrypoint /entrypoint
ENV TZ=Etc/UTC RUN_MODE=production
USER 0:0
EXPOSE 6333 6334
ENTRYPOINT ["/entrypoint"]

FROM golang:1.27.4-bookworm AS gosu-build
ARG GOSU_COMMIT=6456aaa0f3c854d199d0f037f068eb97515b7513
RUN apt-get update \
    && apt-get install --yes --no-install-recommends ca-certificates git \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /src
RUN git init \
    && git remote add origin https://github.com/tianon/gosu.git \
    && git fetch --depth=1 origin "$GOSU_COMMIT" \
    && git checkout --detach FETCH_HEAD
RUN mkdir -p /out \
    && GOTOOLCHAIN=local CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/gosu . \
    && /out/gosu --version \
    && /out/gosu nobody true

FROM mysql:8.4.13
RUN microdnf remove -y mysql-shell \
    && microdnf clean all
COPY --from=gosu-build /out/gosu /usr/local/bin/gosu
RUN gosu --version && gosu nobody true

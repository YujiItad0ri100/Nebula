FROM golang:1.23-bookworm AS go-build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/coordinator ./cmd/coordinator && CGO_ENABLED=0 go build -trimpath -o /out/worker ./cmd/worker

FROM debian:bookworm-slim AS cpp-build
RUN apt-get update && apt-get install -y --no-install-recommends cmake ninja-build g++ nlohmann-json3-dev && rm -rf /var/lib/apt/lists/*
WORKDIR /src
COPY compute/cpp ./compute/cpp
RUN cmake -G Ninja -S compute/cpp -B build -DCMAKE_BUILD_TYPE=Release && cmake --build build -j2

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/* && useradd --system --uid 10001 nebula && mkdir -p /data && chown nebula:nebula /data
COPY --from=go-build /out/coordinator /usr/local/bin/nebula-coordinator
COPY --from=go-build /out/worker /usr/local/bin/nebula-worker
COPY --from=cpp-build /src/build/nebula-compute /usr/local/bin/nebula-compute
USER nebula
ENV NEBULA_ADDR=:8080 NEBULA_DB=/data/nebula.db NEBULA_CPP_BIN=/usr/local/bin/nebula-compute
EXPOSE 8080
VOLUME ["/data"]
ENTRYPOINT ["/usr/local/bin/nebula-coordinator"]

FROM debian:trixie-slim AS rapfi
RUN apt-get update && apt-get install -y --no-install-recommends git ca-certificates cmake g++ make && rm -rf /var/lib/apt/lists/*
COPY tools/build-rapfi.sh /build-rapfi.sh
RUN /build-rapfi.sh /src /out

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/gomoku ./cmd/gomoku

FROM gcr.io/distroless/cc-debian13:nonroot
COPY --from=rapfi /out /opt/rapfi
COPY --from=build /out/gomoku /usr/local/bin/gomoku
COPY LICENSE THIRD_PARTY_NOTICES.md /usr/share/licenses/gomoku/
COPY licenses/ /usr/share/licenses/gomoku/licenses/
USER 10001:10001
ENV SERVICE_PORT=8080
EXPOSE 8080
HEALTHCHECK --interval=15s --timeout=3s --start-period=10s CMD ["/usr/local/bin/gomoku", "healthcheck"]
ENTRYPOINT ["/usr/local/bin/gomoku"]

# Tests run only on request: docker build --target test .
FROM golang:1.27 AS test
WORKDIR /src
COPY src/go.mod src/go.sum ./
RUN go mod download
COPY src/ ./
RUN test -z "$(gofmt -l . | tee /dev/stderr)"
RUN go vet ./...
RUN go test -race ./...
# The add-on also runs on Raspberry Pi and similar boards.
RUN CGO_ENABLED=0 GOARCH=arm64 go build -o /dev/null .

FROM golang:1.27-alpine AS builder
ARG BUILD_VERSION=dev
WORKDIR /src
COPY src/go.mod src/go.sum ./
RUN go mod download
COPY src/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${BUILD_VERSION}" -o /out/go2rtc-nvr .

FROM ghcr.io/home-assistant/base:3.24
# ffmpeg makes quick videos and GIFs of the recordings, and runs only then.
RUN apk add --no-cache ca-certificates tzdata cifs-utils jq ffmpeg
COPY --from=builder /out/go2rtc-nvr /usr/local/bin/go2rtc-nvr
COPY run.sh /run.sh
RUN chmod +x /run.sh

ENTRYPOINT ["/run.sh"]

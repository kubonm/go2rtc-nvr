# NVR (go2rtc) without Home Assistant, see docker-compose.yml. The add-on has
# its own Dockerfile in go2rtc_nvr/.
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS builder
ARG BUILD_VERSION=dev
ARG TARGETOS TARGETARCH
WORKDIR /src
COPY go2rtc_nvr/src/go.mod go2rtc_nvr/src/go.sum ./
RUN go mod download
COPY go2rtc_nvr/src/ ./
# timetzdata: the final image has no time zones for TZ.
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -tags timetzdata \
    -ldflags="-s -w -X main.version=${BUILD_VERSION}" -o /out/go2rtc-nvr .

FROM alpine:3.24
# ffmpeg makes videos and GIFs of the recordings, and runs only then.
RUN apk add --no-cache ca-certificates ffmpeg
COPY --from=builder /out/go2rtc-nvr /go2rtc-nvr
ENV NVR_DATA=/recordings
VOLUME ["/config", "/recordings"]
# 8443 is for https, see NVR_DOMAIN in the README.
EXPOSE 8090 8443
HEALTHCHECK --interval=30s --timeout=6s --start-period=10s CMD ["/go2rtc-nvr", "-config", "/config/config.json", "-health"]
ENTRYPOINT ["/go2rtc-nvr", "-config", "/config/config.json"]

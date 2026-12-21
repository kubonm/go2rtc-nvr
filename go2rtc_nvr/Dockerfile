ARG BUILD_FROM=ghcr.io/home-assistant/amd64-base:3.21
FROM golang:1.24-alpine AS builder

WORKDIR /src
COPY src/go.mod src/go.sum ./
RUN go mod download
COPY src/ ./
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/go2rtc-nvr .

FROM ${BUILD_FROM}
RUN apk add --no-cache ca-certificates tzdata cifs-utils jq
COPY --from=builder /out/go2rtc-nvr /usr/local/bin/go2rtc-nvr
COPY run.sh /run.sh
RUN sed -i 's/\r$//' /run.sh && chmod +x /run.sh

ENTRYPOINT ["/run.sh"]

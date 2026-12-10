FROM golang:1.26-alpine AS build
WORKDIR /src
ENV GOTOOLCHAIN=local
ENV GOPROXY=https://proxy.golang.org,direct
COPY go.mod go.sum ./
RUN set -eux; \
    for i in 1 2 3 4 5; do \
      go mod download && exit 0; \
      echo "go mod download failed, retry $$i"; \
      sleep 5; \
    done; \
    exit 1
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/collector ./services/collector/src

FROM alpine:3.20
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
WORKDIR /app
COPY --from=build /out/collector /app/collector
CMD ["/app/collector"]

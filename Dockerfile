# Build the Go app inside Docker so Go does not need to be installed on the host.
FROM golang:1.26-alpine AS build

WORKDIR /app
COPY src/go.mod ./go.mod

RUN go mod download

COPY src/ ./

RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -v -trimpath -ldflags="-s -w" -o /out/tsnet-app .

FROM node:24-alpine
RUN apk add --no-cache ca-certificates && addgroup -S app && adduser -S -G app app

WORKDIR /app

COPY --from=build /out/tsnet-app /usr/local/bin/tsnet-app
COPY runtime/package*.json ./runtime/

RUN npm ci --prefix runtime --omit=dev --no-audit --no-fund

COPY runtime/ ./runtime/
COPY apps/ ./apps/

ENV TS_STATE_DIR=/var/lib/tsnet
RUN mkdir -p /var/lib/tsnet && chown -R app:app /var/lib/tsnet

USER app
EXPOSE 8080
VOLUME ["/var/lib/tsnet"]

ENTRYPOINT ["/usr/local/bin/tsnet-app"]
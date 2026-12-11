FROM node:22-alpine AS web-build
WORKDIR /src/web
COPY web/package*.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.25-alpine AS api-build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/roadtrip ./cmd/roadtrip && \
    CGO_ENABLED=0 go build -o /out/migrate ./cmd/migrate

FROM caddy:2-alpine AS app
COPY --from=web-build /src/web/dist/roadtrip-web/browser /srv
COPY Caddyfile /etc/caddy/Caddyfile

FROM alpine:3.22 AS api
RUN apk add --no-cache ca-certificates && addgroup -S roadtrip && adduser -S roadtrip -G roadtrip
RUN mkdir -p /var/lib/roadtrip && chown roadtrip:roadtrip /var/lib/roadtrip
COPY --from=api-build /out/roadtrip /usr/local/bin/roadtrip
COPY --from=api-build /out/migrate /usr/local/bin/migrate
COPY db/migrations /app/db/migrations
WORKDIR /app
USER roadtrip
EXPOSE 8080
ENTRYPOINT ["roadtrip"]

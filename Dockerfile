# syntax=docker/dockerfile:1

# Frontend assets
FROM node:24-alpine AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci
COPY vite.config.ts tsconfig.json ./
COPY resources ./resources
COPY public ./public
RUN npm run build

# Go binary
FROM golang:1.27.4-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Packages that didn't change aren't compiled again. The modules stay in the layer above instead, which CI caches.
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

# Runtime
FROM alpine:3.23
# Chromium draws the PDFs of invoice exports in the background, the way the browser of the user draws one invoice.
RUN apk add --no-cache ca-certificates tzdata chromium font-noto font-liberation \
    && adduser -D -u 1000 laravel
ENV CHROME_PATH=/usr/bin/chromium-browser
WORKDIR /srv
COPY --from=build /out/app ./app
COPY --from=assets /src/public ./public
COPY --chown=laravel:laravel storage ./storage
USER laravel
ENV SERVER_HOST=0.0.0.0 SERVER_PORT=8000
EXPOSE 8000
HEALTHCHECK --interval=5s --timeout=3s --start-period=30s --retries=10 CMD wget -qO /dev/null http://127.0.0.1:8000/up
CMD ["sh", "-c", "./app migrate --force && exec ./app"]

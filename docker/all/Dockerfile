#
# BACKEND API LAYER
#

# Runs on the build machine's native architecture and cross-compiles for the
# target instead of running the Go toolchain under QEMU. Matters for arm64
# builds on an amd64 host (Raspberry Pi deployments) where emulating the
# compiler costs 10-20 minutes.
FROM --platform=$BUILDPLATFORM docker.io/golang:1.26.11-alpine AS api-builder

ARG TARGETARCH

WORKDIR /server

COPY go.mod go.sum ./

RUN --mount=type=cache,target=/go/pkg/mod/ \
    go mod download

COPY ./app ./app
COPY ./lib ./lib
COPY ./sdk ./sdk
COPY ./cmd ./cmd
COPY ./internal ./internal

RUN --mount=type=cache,target=/go/pkg/mod/ \
    --mount=type=cache,target="/root/.cache/go-build",id=go-build-$TARGETARCH \
    CGO_ENABLED=0 GOOS=linux GOARCH=$TARGETARCH go build -ldflags="-s -w" -o /server/storyden-api ./cmd/backend

# Dependency install and Next.js build also stay on the build machine's
# architecture. Their output is plain JS that any Node can serve, while
# Turbopack under QEMU dies on its internal IPC deadlines ("Failed to write app
# endpoint", "deadline has elapsed"). Only the runtime image below is built for
# the target platform.
FROM --platform=$BUILDPLATFORM docker.io/node:24.17.0-alpine3.24 AS build-base

FROM docker.io/node:24.17.0-alpine3.24 AS base

#
# DEPENDENCIES LAYER
#

FROM build-base AS deps

RUN apk add --no-cache libc6-compat
WORKDIR /storyden

COPY ./web/package.json ./web/pnpm-lock.yaml* ./web/pnpm-workspace.yaml ./
COPY ./web/patches ./patches
RUN --mount=type=cache,target=/root/.local/share/pnpm/store \
    corepack enable && \
    pnpm install --frozen-lockfile --ignore-scripts

#
# BUILDER LAYER
#

# Extends deps instead of copying node_modules out of it, which would duplicate
# more than 1 GB on every dependency change.
FROM deps AS builder
COPY ./web .

ENV NEXT_TELEMETRY_DISABLED=1
ENV NEXT_BUILD_STANDALONE=true

# NOTE: A regular Next.js build will attempt to do static generation for every
# page. But we don't want to constantly be adding force-dynamic to every page so
# this ensures no SSG runs during the Docker build.
RUN --mount=type=cache,target=/storyden/.next/cache \
    node_modules/.bin/next build --experimental-build-mode=compile

#
# RUNTIME IMAGE
#

FROM base AS runner
WORKDIR /storyden

ENV NODE_ENV=production

ENV NEXT_TELEMETRY_DISABLED=1

# OCR_PROVIDER=tesseract shells out to these binaries for image and scanned-PDF
# text extraction. Without them the API falls back to text-layer-only mode.
RUN apk add --no-cache \
    ca-certificates \
    tesseract-ocr \
    tesseract-ocr-data-deu \
    tesseract-ocr-data-eng \
    poppler-utils

# Word and PowerPoint previews are rendered to PDF by a headless LibreOffice.
# Carlito and Liberation are metric-compatible with Calibri, Arial and Times.
RUN apk add --no-cache \
    libreoffice-writer \
    libreoffice-impress \
    font-liberation \
    font-dejavu \
    font-carlito

RUN addgroup --system --gid 1001 storyden && \
    adduser --system --uid 1001 storyden && \
    chown storyden:storyden /storyden
USER storyden

COPY --from=builder /storyden/public ./public

RUN mkdir .next && mkdir data

COPY --from=api-builder --chown=storyden:storyden /server/storyden-api ./storyden-api
COPY --from=builder --chown=storyden:storyden /storyden/.next/standalone ./
COPY --from=builder --chown=storyden:storyden /storyden/.next/static ./.next/static

EXPOSE 8000

ENV PORT=3000
ENV HOSTNAME="0.0.0.0"

# Soft cap for the Go GC and a hard cap for the Next.js heap, so neither runtime
# grows unchecked inside the shared container memory limit.
ENV GOMEMLIMIT=700MiB
ENV NODE_OPTIONS="--max-old-space-size=768"

VOLUME [ "/storyden/data" ]

# Instruct the API process to run the Next.js server and proxy requests to it.
ENV RUN_FRONTEND="server.js"
ENV PROXY_FRONTEND_ADDRESS="http://localhost:3000"

# The fullstack image uses the backend as a proxy for the frontend, this means
# that the address for both are the same. Change via -e if deployed publicly.
ENV PUBLIC_API_ADDRESS="http://localhost:8000"
ENV PUBLIC_WEB_ADDRESS="http://localhost:8000"

# You won't need to change this ever, if you do then this image is not for you.
# This tells the Next.js server to make local HTTP requests directly to the API
# server instead of going via some external network and through the API proxy.
# This setting is pretty much only used when both services run side by side.
ENV SSR_API_ADDRESS="http://localhost:8000"

# Read at runtime by the API and the frontend. Declared last: these change with
# every commit, so setting them in the builder stage would force a full Next.js
# build each time.
ARG BUILD_NUMBER=""
ARG BUILD_COMMIT=""
ARG BUILD_DATE=""
ENV BUILD_NUMBER=$BUILD_NUMBER
ENV BUILD_COMMIT=$BUILD_COMMIT
ENV BUILD_DATE=$BUILD_DATE

ENTRYPOINT ["/storyden/storyden-api"]

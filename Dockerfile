FROM node:22-alpine AS web-builder

WORKDIR /src
COPY web/package*.json ./web/
RUN cd web && npm ci
COPY web/ ./web/
RUN cd web && npm run build


FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git ca-certificates

ARG PROJECT_NAME=lynway-wms
ARG APP_VERSION=dev
ARG BUILD_TAGS=""

WORKDIR /src
COPY . .
COPY --from=web-builder /src/internal/webui/dist ./internal/webui/dist
RUN CGO_ENABLED=0 GOOS=linux go build \
      -mod=vendor \
      -tags="${BUILD_TAGS}" \
      -o /app-bin \
      -ldflags "-X 'main.AppVersion=${APP_VERSION}'" ./cmd/${PROJECT_NAME}


FROM alpine:3.20
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app-bin ./app

EXPOSE 8080
CMD ["./app"]

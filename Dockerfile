# Builds Hermes into a small image (about 20 MB).
#
#   docker build -t hermes .
#   docker run -p 8080:8080 -v hermes-data:/data --env-file .env hermes
#
# Everything is set with the environment variables listed in .env.example. The
# database lives in /data, so mount a volume there or it is lost on redeploy.

FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build
WORKDIR /src

# Download the dependencies first so this layer is cached until go.mod changes.
COPY go.mod go.sum ./
RUN go mod download

# VERSION is part of the program (embedded), so it has to be in the build.
COPY . .
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w" -o /out/hermes ./cmd/hermes

FROM alpine:3
RUN apk add --no-cache ca-certificates tzdata \
 && adduser -D -u 10001 hermes \
 && mkdir /data && chown hermes /data
COPY --from=build /out/hermes /usr/local/bin/hermes

USER hermes
ENV HERMES_ADDR=:8080 \
    HERMES_DB=/data/hermes.db
VOLUME /data
EXPOSE 8080

# There is no HEALTHCHECK on purpose. Coolify copies the options of a Dockerfile
# HEALTHCHECK into its own settings and fails to save the application when one
# of them (health_check_retries) comes out empty. In Coolify, turn on the health
# check in the application's settings instead: GET /healthz on port 8080.

ENTRYPOINT ["hermes"]

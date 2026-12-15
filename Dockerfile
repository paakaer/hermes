# Builds Hermes into a small image (about 20 MB). The release publishes it as
# ghcr.io/paakaer/hermes, for ARM and x86, and Coolify pulls it from there.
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
# An empty folder for the database, copied below with its owner set.
RUN mkdir /out/data

# Nothing is run in this stage, so building for another architecture needs no
# emulation: the release builds the ARM and x86 images on one x86 machine.
# alpine brings the certificates for the Google sign-in and busybox's wget.
FROM alpine:3
COPY --from=build /out/hermes /usr/local/bin/hermes
COPY --from=build --chown=10001:10001 /out/data /data

USER 10001:10001
ENV HERMES_ADDR=:8080 \
    HERMES_DB=/data/hermes.db
VOLUME /data
EXPOSE 8080

# There is no HEALTHCHECK on purpose. Coolify copies the options of a Dockerfile
# HEALTHCHECK into its own settings and fails to save the application when one
# of them (health_check_retries) comes out empty. In Coolify, turn on the health
# check in the application's settings instead: GET /healthz on port 8080.

ENTRYPOINT ["hermes"]

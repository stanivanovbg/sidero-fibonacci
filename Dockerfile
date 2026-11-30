# syntax=docker/dockerfile:1

ARG GO_VERSION=1.27.4
ARG GOLANGCILINT_VERSION=v2.15.0

FROM docker.io/golangci/golangci-lint:${GOLANGCILINT_VERSION} AS golangci-lint

FROM docker.io/golang:${GO_VERSION}-alpine AS base
# The race detector needs cgo, and cgo needs a C compiler.
RUN apk --update --no-cache add build-base
ENV CGO_ENABLED=0
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg go mod download && go mod verify
COPY . .

FROM base AS lint
COPY --from=golangci-lint /usr/bin/golangci-lint /usr/bin/golangci-lint
RUN --mount=type=cache,target=/root/.cache --mount=type=cache,target=/go/pkg \
    golangci-lint run --config .golangci.yml

FROM base AS unit-tests
RUN --mount=type=cache,target=/root/.cache --mount=type=cache,target=/go/pkg \
    CGO_ENABLED=1 go test -count=1 -race ./...

FROM base AS integration-tests
RUN --mount=type=cache,target=/root/.cache --mount=type=cache,target=/go/pkg \
    CGO_ENABLED=1 go test -count=1 -race -tags integration ./...

FROM base AS govulncheck
ARG GOVULNCHECK_VERSION=v1.10.0
RUN --mount=type=cache,target=/root/.cache --mount=type=cache,target=/go/pkg \
    go run golang.org/x/vuln/cmd/govulncheck@${GOVULNCHECK_VERSION} ./...

FROM base AS build
ARG VERSION=dev
RUN --mount=type=cache,target=/root/.cache --mount=type=cache,target=/go/pkg \
    go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /fibonacci ./cmd/fibonacci

FROM scratch AS image
COPY --from=build /fibonacci /fibonacci
LABEL org.opencontainers.image.source=https://github.com/stanivanovbg/sidero-fibonacci
USER 65534:65534
EXPOSE 8080 9090
ENTRYPOINT ["/fibonacci"]

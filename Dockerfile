# syntax=docker/dockerfile:1

# ---- build stage ------------------------------------------------------------
FROM golang:1.25-alpine AS build
WORKDIR /src

# Cache module downloads separately from source for faster rebuilds.
COPY go.mod ./
RUN go mod download

COPY . .

ARG VERSION=dev
ARG COMMIT=none
# CGO_ENABLED=0 produces a static binary that runs on a scratch/distroless base.
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags "-s -w -X main.version=${VERSION} -X main.commit=${COMMIT}" \
    -o /out/server .

# ---- runtime stage ----------------------------------------------------------
# Distroless gives us a minimal, CVE-light image with no shell and a built-in
# non-root user (uid 65532), which satisfies common Pod Security Standards.
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /
COPY --from=build /out/server /server

EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/server"]

# The build stage compiles a static binary; the final image holds only that
# binary and the CA certificates.
ARG GO_VERSION=1.26

FROM golang:${GO_VERSION} AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" \
    -o /out/ocpi ./cmd/ocpi

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/ocpi /ocpi
USER nonroot:nonroot
# The image has no shell; the core checks itself through its API address.
HEALTHCHECK --interval=5s --timeout=4s --start-period=10s --retries=6 \
    CMD ["/ocpi", "healthcheck"]
ENTRYPOINT ["/ocpi"]

# DjongGO zero-dependency multi-stage production container
# Compiles a static single binary using only the Go standard library.

FROM golang:1.24-alpine AS build

WORKDIR /src

# Copy module manifest and source files (zero external modules)
COPY go.mod ./
COPY . ./

# Build a stripped, static binary from ./examples/hello
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/djong-app ./examples/hello

FROM alpine:3.21 AS runtime

ENV DJONG_ENV=production \
    PORT=8080

# Create a dedicated non-root system user
RUN adduser -S -D -H djong

WORKDIR /app

COPY --from=build /out/djong-app /usr/local/bin/djong-app

USER djong

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -q --spider http://127.0.0.1:8080/__djong/health || exit 1

ENTRYPOINT ["/usr/local/bin/djong-app"]

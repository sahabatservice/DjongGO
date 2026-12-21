**Languages:** **English** | [Bahasa Indonesia](./id/deployment.md)

# Deployment

DjongGO compiles to a single self-contained native binary with zero runtime dependencies.

## Building a Production Binary

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o djong-server .
```

## Graceful Shutdown

Hook OS signals (`SIGINT`, `SIGTERM`) to drain in-flight HTTP requests and stop scheduled jobs cleanly:

```go
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()

go func() {
	<-ctx.Done()
	shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = app.Shutdown(shutCtx)
}()

_ = app.Listen("0.0.0.0", djonggo.EnvInt("PORT", 8080))
```

## Container Deployment

Because the binary is statically linked (`CGO_ENABLED=0`), you can deploy directly onto a minimal `scratch` or `distroless` image:

```dockerfile
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

FROM gcr.io/distroless/static-debian12
COPY --from=build /out/app /app
EXPOSE 8080
ENTRYPOINT ["/app"]
```

## Portability via `http.Handler`

Because `*djonggo.App` implements `http.Handler`, it runs unchanged behind `net/http.Server`, TLS listeners, reverse proxies (Nginx, Caddy), or serverless Go adapters.

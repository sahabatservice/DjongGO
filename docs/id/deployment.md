**Bahasa:** [English](../deployment.md) | **Bahasa Indonesia**

# Deployment

DjongGO dikompilasi menjadi satu binary native mandiri tanpa dependensi runtime eksternal.

## Membangun Binary Produksi

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o djong-server .
```

## Graceful Shutdown

Tangkap sinyal OS (`SIGINT`, `SIGTERM`) agar request HTTP aktif selesai dengan rapi dan penjadwal job dihentikan:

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

## Deployment Container

Karena binary terhubung secara statis (`CGO_ENABLED=0`), aplikasi dapat dijalankan langsung di image `scratch` atau `distroless`:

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

## Portabilitas via `http.Handler`

Karena `*djonggo.App` mengimplementasikan `http.Handler`, aplikasi dapat berjalan langsung di balik `net/http.Server`, TLS listener, reverse proxy (Nginx, Caddy), maupun adapter serverless Go.

## Production Docker & Compose

Repositori ini menyertakan `Dockerfile` multi-stage dan `docker-compose.yml` zero-dependency:

- **Build multi-stage zero-dependency**: Mengompilasi binary statis `CGO_ENABLED=0` pada `golang:1.24-alpine` lalu menyalinnya ke image runtime minimal `alpine:3.21`.
- **Eksekusi non-root**: Membuat dan menjalankan proses sebagai pengguna `djong` tanpa hak root (`USER djong`).
- **Konfigurasi produksi**: Menetapkan `DJONG_ENV=production` dan `PORT=8080`.
- **Healthcheck bawaan**: Memeriksa `http://127.0.0.1:8080/__djong/health` setiap 30 detik.

Jalankan kontainer produksi dengan Docker Compose:

```bash
docker compose up --build -d
```

Periksa status kesehatan kontainer dan log:

```bash
docker compose ps
docker compose logs -f
```

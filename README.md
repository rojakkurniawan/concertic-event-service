# Concertic Event Service

REST API untuk katalog konser dan pengelolaan event oleh organizer Concertic menggunakan Go, Gin, PostgreSQL, Redis, dan JWT.

## Features

- Membuat event dengan status draft
- Melihat dan mengubah event milik organizer
- Mengarsipkan event milik organizer
- Publish dan unpublish event
- Cancel dan complete event
- Katalog publik dan detail event
- Pencarian, filter kota, dan pagination
- Membuat jenis tiket pada event milik organizer
- Melihat, mengubah, dan mengarsipkan jenis tiket
- Membuka, menjeda, dan mengakhiri penjualan tiket
- Katalog tiket publik per event
- Validasi JWT access token dari Auth Service
- Pengecekan blacklist sesi melalui Redis Auth Service
- Role-based authorization untuk organizer
- Request validation
- Health dan readiness probe
- Prometheus metrics
- OpenAPI documentation
- Docker support

## Tech Stack

- Go
- Gin
- PostgreSQL
- Redis
- pgx
- Squirrel
- JWT
- Goose
- Zerolog
- Prometheus
- Docker

## Requirements

Pastikan tools dan dependensi berikut sudah tersedia:

- Go sesuai versi pada `go.mod` untuk menjalankan aplikasi secara lokal
- Docker dan Docker Compose
- GNU Make
- Redis yang digunakan oleh Concertic Auth Service
- Concertic Auth Service untuk memperoleh access token organizer

## Environment Configuration

Salin `.env.example` menjadi `.env`:

```powershell
Copy-Item .env.example .env
```

Konfigurasi utama:

```env
APP_NAME=concertic-event-service
APP_VERSION=1.0.0

GIN_MODE=debug
HTTP_PORT=8081

LOG_LEVEL=debug

PG_URL=postgres://concertic:concertic@localhost:5433/concertic_event?sslmode=disable
PG_POOL_MAX=5
PG_TIMEZONE=UTC

REDIS_AUTH_URL=redis://localhost:6379/0
REDIS_POOL_MAX=10

JWT_SECRET=replace-with-random-secret-at-least-32-characters

METRICS_ENABLED=true
SWAGGER_ENABLED=true

GOOSE_DRIVER=postgres
GOOSE_DBSTRING=postgres://concertic:concertic@localhost:5433/concertic_event?sslmode=disable
GOOSE_MIGRATION_DIR=./migrations
GOOSE_TABLE=goose_db_version
```

Gunakan `JWT_SECRET` acak dengan panjang minimal 32 karakter dan samakan nilainya dengan Concertic Auth Service agar token dapat diverifikasi. Jangan commit file `.env`.

`REDIS_AUTH_URL` harus mengarah ke instance dan database Redis yang sama dengan Auth Service agar pengecekan blacklist sesi konsisten. Event Service tidak menerbitkan access token atau menyediakan endpoint login.

## Running with Docker

Pastikan Redis Auth Service sudah berjalan dan dapat diakses melalui port `6379` pada host.

Jalankan stack Event Service:

```powershell
make compose-up
```

Perintah ini membangun aplikasi, menjalankan PostgreSQL, menerapkan migrasi, lalu menjalankan Event Service. Redis tidak disediakan dalam Docker Compose proyek ini.

Pada konfigurasi Docker Compose saat ini, aplikasi menggunakan:

- PostgreSQL melalui `db:5432` di jaringan Docker.
- Redis Auth Service melalui `host.docker.internal:6379/0`.

Nilai `PG_URL` dan `REDIS_AUTH_URL` untuk container ditetapkan di `docker-compose.yml` dan menimpa nilai pada `.env`. Jika lokasi Redis berbeda, sesuaikan konfigurasi tersebut. Pastikan hostname `host.docker.internal` dapat diakses dari container; pada Docker Engine Linux, konfigurasi host gateway tambahan mungkin diperlukan.

Lihat status container:

```powershell
make compose-ps
```

Lihat log:

```powershell
make compose-logs
```

Hentikan stack Event Service:

```powershell
make compose-down
```

Aplikasi tersedia di [http://localhost:8081](http://localhost:8081).

## Running Locally

Pastikan Redis Auth Service sudah berjalan dan `REDIS_AUTH_URL` pada `.env` mengarah ke Redis tersebut.

Jalankan PostgreSQL:

```powershell
make compose-up-deps
```

Jalankan migration:

```powershell
make migrate-up
```

Jalankan aplikasi:

```powershell
make run
```

Perintah `make run` juga merapikan dan memverifikasi dependencies serta menghasilkan ulang dokumentasi OpenAPI sebelum menjalankan aplikasi.

## Development Commands

Lihat daftar perintah:

```powershell
make help
```

Format source code:

```powershell
make format
```

Rapikan dan verifikasi dependencies:

```powershell
make deps
```

Build aplikasi:

```powershell
make build
```

Generate OpenAPI:

```powershell
make openapi
```

Lihat status migration:

```powershell
make migrate-status
```

## API Endpoints

Endpoint publik:

```text
GET /v1/events
GET /v1/events/:eventID
GET /v1/events/:eventID/tickets
GET /v1/events/:eventID/tickets/:ticketID
```

Endpoint organizer:

```text
POST   /v1/organizer/events
GET    /v1/organizer/events
GET    /v1/organizer/events/:eventID
PATCH  /v1/organizer/events/:eventID
DELETE /v1/organizer/events/:eventID
POST   /v1/organizer/events/:eventID/publish
POST   /v1/organizer/events/:eventID/unpublish
POST   /v1/organizer/events/:eventID/cancel
POST   /v1/organizer/events/:eventID/complete
POST   /v1/organizer/events/:eventID/tickets
GET    /v1/organizer/events/:eventID/tickets
GET    /v1/organizer/events/:eventID/tickets/:ticketID
PATCH  /v1/organizer/events/:eventID/tickets/:ticketID
DELETE /v1/organizer/events/:eventID/tickets/:ticketID
POST   /v1/organizer/events/:eventID/tickets/:ticketID/open
POST   /v1/organizer/events/:eventID/tickets/:ticketID/pause
POST   /v1/organizer/events/:eventID/tickets/:ticketID/end
```

Endpoint organizer memerlukan access token dari Auth Service dengan role `organizer`, dikirim melalui header berikut:

```http
Authorization: Bearer <access_token>
```

Organizer hanya dapat mengelola event miliknya. Endpoint `DELETE` digunakan untuk mengarsipkan event atau jenis tiket.

Harga tiket wajib berupa bilangan bulat non-negatif dan dikirim sebagai string, misalnya `"250000"`, dengan nilai maksimal `"999999999999"`. Input bernilai pecahan seperti `"250000.50"` ditolak, bukan dibulatkan. Input `"250000.00"` tetap diterima karena nilainya bulat dan ditampilkan sebagai `"250000"`. Setiap jenis tiket memiliki `valid_on` dengan format waktu yang sama seperti `sale_starts_at`, misalnya `"2026-11-20T00:00:00Z"`. Tanggal UTC dari waktu itu harus berada di antara tanggal mulai dan tanggal selesai event, dan tiket hanya berlaku pada tanggal tersebut. `sale_starts_at` dan `sale_ends_at` mengatur kapan tiket dijual, terpisah dari tanggal pemakaian. Status tiket adalah `not_started`, `on_sale`, `paused`, `sold_out`, dan `ended`. Tiket baru selalu `not_started`. `sold_out` terjadi saat stok penjualan yang sudah berjalan menjadi 0. Menambah stok pada tiket `sold_out` mengembalikannya ke `paused`. Unpublish event menjeda tiket yang sedang `on_sale`. Cancel dan complete event mengakhiri penjualan tiket. Mengubah rentang tanggal event ditolak jika ada tiket yang `valid_on`-nya jatuh di luar rentang baru.

## Health Check

```text
GET /healthz
GET /readyz
```

`/healthz` memeriksa status aplikasi, sedangkan `/readyz` memeriksa koneksi PostgreSQL dan Redis Auth Service. Redis harus tersedia agar readiness berhasil.

## Metrics

Jika `METRICS_ENABLED=true`, endpoint Prometheus tersedia di:

```text
GET /metrics
```

## OpenAPI Documentation

Jika `SWAGGER_ENABLED=true`, spesifikasi OpenAPI tersedia di:

- [OpenAPI JSON](http://localhost:8081/openapi.json)
- [OpenAPI YAML](http://localhost:8081/openapi.yaml)

Endpoint tersebut menyajikan file spesifikasi, bukan halaman Swagger UI. File hasil generate disimpan di `docs/swagger.json` dan `docs/swagger.yaml`.

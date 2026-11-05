# Concertic Event Service

REST API untuk katalog konser dan pengelolaan event oleh organizer Concertic menggunakan Go, Gin, PostgreSQL, Redis, RabbitMQ, dan JWT.

## Features

- Event organizer: draft, ubah, publish, unpublish, cancel, complete, dan arsip
- Jenis tiket: buat, ubah, arsip, buka, jeda, dan akhiri penjualan
- Katalog publik event dan tiket, dengan pencarian, filter kota, dan pagination
- Validasi JWT Auth Service dan blacklist sesi lewat Redis Auth Service
- Reservasi stok tiket lewat RabbitMQ
- Health probe, Prometheus metrics, dan dokumentasi OpenAPI

## Tech Stack

Go, Gin, PostgreSQL, Redis, RabbitMQ, pgx, Squirrel, JWT, Goose, Zerolog, Prometheus, Docker.

## Requirements

- Go
- Docker dan Docker Compose
- GNU Make

## Environment Configuration

```powershell
Copy-Item .env.example .env
```

Isi environment mengikuti `.env.example`.
Ganti `JWT_SECRET` dengan string acak minimal 32 karakter.

## Running with Docker

```powershell
make compose-up
make compose-ps
make compose-logs
make compose-down
```

Aplikasi tersedia di [http://localhost:8081](http://localhost:8081).

## Running Locally

```powershell
make compose-up-deps
make migrate-up
make run
```

## Development Commands

```powershell
make format
make deps
make build
make openapi
```

## API Endpoints

Publik:

| Method | Path | Keterangan |
| --- | --- | --- |
| GET | `/v1/events` | Katalog event, dengan pencarian, filter kota, dan pagination |
| GET | `/v1/events/:eventID` | Detail satu event |
| GET | `/v1/events/:eventID/tickets` | Katalog tiket pada event |
| GET | `/v1/events/:eventID/tickets/:ticketID` | Detail satu jenis tiket |

Role `organizer`:

| Method | Path | Keterangan |
| --- | --- | --- |
| POST | `/v1/organizer/events` | Membuat event berstatus draft |
| GET | `/v1/organizer/events` | Daftar event milik organizer |
| GET | `/v1/organizer/events/:eventID` | Detail event milik organizer |
| PATCH | `/v1/organizer/events/:eventID` | Mengubah event |
| DELETE | `/v1/organizer/events/:eventID` | Mengarsipkan event |
| POST | `/v1/organizer/events/:eventID/publish` | Mempublikasikan event |
| POST | `/v1/organizer/events/:eventID/unpublish` | Menarik event dari katalog |
| POST | `/v1/organizer/events/:eventID/cancel` | Membatalkan event |
| POST | `/v1/organizer/events/:eventID/complete` | Menandai event selesai |
| POST | `/v1/organizer/events/:eventID/tickets` | Membuat jenis tiket |
| GET | `/v1/organizer/events/:eventID/tickets` | Daftar jenis tiket pada event |
| GET | `/v1/organizer/events/:eventID/tickets/:ticketID` | Detail jenis tiket |
| PATCH | `/v1/organizer/events/:eventID/tickets/:ticketID` | Mengubah jenis tiket |
| DELETE | `/v1/organizer/events/:eventID/tickets/:ticketID` | Mengarsipkan jenis tiket |
| POST | `/v1/organizer/events/:eventID/tickets/:ticketID/open` | Membuka lagi tiket yang dijeda |
| POST | `/v1/organizer/events/:eventID/tickets/:ticketID/pause` | Menjeda penjualan tiket |
| POST | `/v1/organizer/events/:eventID/tickets/:ticketID/end` | Menutup penjualan lebih awal |

Database tiket menyimpan `null`, `paused`, atau `ended`. Response menghitung `not_started`, `on_sale`, `sold_out`, dan `ended` dari jadwal dan stok. `paused` dan `ended` di database tidak ditimpa jadwal.

## RabbitMQ

Exchange direct: `concertic.stock`.

| Perintah | Balasan | Keterangan |
| --- | --- | --- |
| `stock.reserve` | `stock.reserved`, atau `stock.rejected` | Menahan stok untuk pesanan |
| `stock.release` | `stock.released` | Mengembalikan stok yang ditahan |
| `stock.consume` | `stock.consumed` | Mengurangi stok setelah pembayaran |

## Health Check

| Method | Path       | Keterangan                           |
| ------ | ---------- | ------------------------------------ |
| GET    | `/healthz` | Proses aplikasi hidup                |
| GET    | `/readyz`  | PostgreSQL, Redis, dan RabbitMQ dapat dihubungi |
| GET    | `/metrics` | Metrik Prometheus, jika `METRICS_ENABLED=true` |
| GET    | `/openapi.json` | Spesifikasi OpenAPI, jika `SWAGGER_ENABLED=true` |

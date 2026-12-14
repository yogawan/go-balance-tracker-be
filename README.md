# Go Balance Tracker API

REST API CRUD transaksi keuangan dengan Go, Chi router, GORM, dan PostgreSQL.

## Stack

- **Go 1.25+** — Backend language
- **Chi v5** — HTTP router modern & composable
- **GORM** — ORM untuk database dengan query builder
- **PostgreSQL** (Neon serverless) — Database
- **RFC 9457** (`application/problem+json`) — Error response format

## Menjalankan

1. Siapkan environment:

   ```bash
   cp .env.example .env
   ```

   Isi `DATABASE_URL` di `.env`. Aplikasi Go membaca `.env` secara otomatis dengan godotenv.

2. Jalankan database migrations:

   ```bash
   psql $DATABASE_URL -f migrations/001_create_transactions_table.sql
   ```

   Atau gunakan GORM AutoMigrate (lihat `cmd/server/main.go`).

3. Download dependencies dan jalankan server:

   ```bash
   go mod download
   go run ./cmd/server
   ```

Server berjalan di `http://localhost:8080` secara default. 

**Lihat juga:**
- `STRUCTURE.md` — Penjelasan arsitektur dan struktur project
- `MIGRATION_GUIDE.md` — Panduan migrasi dari struktur lama
- `migrations/README.md` — Dokumentasi database migrations

## Endpoint

| Method | Path | Keterangan |
|---|---|---|
| `POST` | `/v1/transactions` | Membuat transaksi |
| `GET` | `/v1/transactions` | List transaksi dengan filter dan cursor pagination |
| `GET` | `/v1/transactions/{id}` | Detail transaksi |
| `PUT` | `/v1/transactions/{id}` | Mengganti seluruh field yang mutable |
| `DELETE` | `/v1/transactions/{id}` | Menghapus transaksi |
| `GET` | `/healthz` | Liveness check |
| `GET` | `/readyz` | Readiness check termasuk koneksi database |
| `GET` | `/docs` | Scalar API Reference interaktif |
| `GET` | `/docs/openapi.yaml` | Spesifikasi OpenAPI 3.1 |

## API Docs

Dokumentasi interaktif memakai Scalar dan disajikan oleh server Go yang sama:

```text
http://localhost:8080/docs
```

Tidak ada port atau proses tambahan. UI Scalar dimuat dari jsDelivr CDN, sedangkan OpenAPI spec di-embed ke binary Go dari `docs/openapi.yaml`. Konfigurasi Scalar Docs ada di `scalar.config.json` dan dapat divalidasi dengan:

```bash
npm run docs:check
```

### Create

```bash
curl -i -X POST http://localhost:8080/v1/transactions \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json' \
  -d '{
    "user_id": "user_123",
    "type": "EXPENSE",
    "amount": "125000.50",
    "category": "Food",
    "description": "Lunch",
    "date": "2026-12-14T08:30:00Z"
  }'
```

`amount` wajib berupa **string** desimal agar presisi `DECIMAL(15,2)` tidak berubah menjadi floating point. Nilainya harus lebih besar dari nol, maksimal 13 digit integer dan 2 digit desimal.

`description` dan `date` opsional saat create. Jika `date` dihilangkan, server memakai waktu sekarang. Respons sukses memakai status `201 Created` dan header `Location`.

### List

```bash
curl 'http://localhost:8080/v1/transactions?user_id=user_123&type=EXPENSE&limit=20'
```

Query parameter yang didukung:

- `user_id`: filter berdasarkan user
- `type`: `INCOME` atau `EXPENSE`
- `limit`: jumlah item per halaman, `1` sampai `100`, default `20`
- `cursor`: nilai `next_cursor` dari halaman sebelumnya

Urutan selalu `date DESC, id DESC`. Respons:

```json
{
  "items": [],
  "next_cursor": "eyJkYXRlIjoiMjAyNi0xMi0xNFQwODozMDowMFoiLCJpZCI6ImNseC4uLiJ9",
  "has_more": false
}
```

Untuk halaman berikutnya, kirim `next_cursor` sebagai query `cursor`. Halaman terakhir tidak memiliki `next_cursor`.

### Update

`PUT` adalah full replacement untuk field mutable:

```bash
curl -i -X PUT http://localhost:8080/v1/transactions/TX_ID \
  -H 'Content-Type: application/json' \
  -d '{
    "type": "INCOME",
    "amount": "150000.00",
    "category": "Salary",
    "description": null,
    "date": "2026-12-14T09:00:00Z"
  }'
```

`type`, `amount`, `category`, dan `date` wajib. `description` boleh `null`. `user_id` tidak dapat diubah lewat update. Transaksi yang tidak ada menghasilkan `404 Not Found`.

### Delete

```bash
curl -i -X DELETE http://localhost:8080/v1/transactions/TX_ID
```

Delete bersifat idempotent: transaksi yang sudah tidak ada tetap menghasilkan `204 No Content`.

## Format error

Semua error non-2xx memakai format problem details:

```json
{
  "type": "about:blank",
  "title": "Validation Failed",
  "status": 422,
  "detail": "One or more fields are invalid.",
  "code": "validation_error",
  "errors": [
    {
      "field": "amount",
      "reason": "must be greater than zero and match DECIMAL(15,2), for example 125000.50"
    }
  ]
}
```

Status yang digunakan: `400` JSON malformed, `404` resource tidak ada, `405` method salah, `406` client tidak menerima JSON, `413` body terlalu besar, `415` content type salah, `422` validasi field gagal, dan `500` error internal.

## Test

```bash
go test ./...
```

Test handler memakai repository in-memory, termasuk pengujian lewat `httptest.NewServer`.

## Catatan keamanan

API ini belum memiliki autentikasi/otorisasi. `user_id` diperlakukan sebagai input biasa, sehingga semua data transaksi dapat diakses oleh siapa pun yang bisa menjangkau API. Sebelum production, tambahkan middleware autentikasi, ambil `user_id` dari identity token (bukan body), dan scope semua query berdasarkan user tersebut.

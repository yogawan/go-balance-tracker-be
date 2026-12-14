# Go Balance Tracker API

Dokumentasi interaktif tersedia di [http://localhost:8080/docs](http://localhost:8080/docs) dan dimuat langsung oleh server Go yang sama dengan API.

## Base URL

Semua endpoint memakai origin yang sama dengan dokumentasi:

```text
http://localhost:8080
```

## Format nominal

`amount` adalah string desimal, bukan number JSON. Contoh:

```json
{
  "amount": "125000.50"
}
```

Nilai harus lebih besar dari nol, maksimal 13 digit integer, dan maksimal 2 digit pecahan agar cocok dengan PostgreSQL `DECIMAL(15,2)`.

## Endpoint utama

| Method | Path | Keterangan |
| --- | --- | --- |
| `POST` | `/v1/transactions` | Membuat transaksi |
| `GET` | `/v1/transactions` | List dan cursor pagination |
| `GET` | `/v1/transactions/{id}` | Detail transaksi |
| `PUT` | `/v1/transactions/{id}` | Mengganti field mutable |
| `DELETE` | `/v1/transactions/{id}` | Menghapus transaksi |

Spesifikasi OpenAPI tersedia di `/docs/openapi.yaml`.

## Autentikasi

API ini belum memiliki autentikasi. `user_id` masih diperlakukan sebagai input biasa. Sebelum production, ambil identitas user dari token dan scope semua query berdasarkan user tersebut.

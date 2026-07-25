# HaloGold Backend API

## Overview

HaloGold Backend API adalah REST API untuk aplikasi investasi emas digital. API ini menangani pembelian, penjualan, dan pencatatan transaksi emas.

## Business Requirement

Berdasarkan BRD HaloGold, aplikasi ini memungkinkan pengguna untuk:
- Melihat harga emas terkini
- Membeli emas dalam jumlah rupiah
- Menjual emas dalam jumlah gram
- Melihat riwayat seluruh transaksi

## Architecture

Project ini menggunakan **Clean Architecture** sederhana dengan layer:

```
handler → usecase → repository → database
```

- **handler**: Menerima HTTP request, validasi, dan mengembalikan response
- **usecase**: Business logic, kalkulasi, dan orchestrasi
- **repository**: Akses database melalui GORM
- **entity**: Representasi tabel database

### Dependency Rule

Dependency hanya berjalan satu arah. Handler tidak pernah mengakses repository secara langsung.

## Folder Structure

```
halogold-backend-api/
├── cmd/                  # Entry point
├── config/               # Environment configuration
├── constants/            # Nilai tetap (harga emas)
├── database/             # Koneksi dan migrasi
├── entity/               # Model database (GORM)
├── dto/                  # Request/Response struct
├── repository/           # Akses database
├── usecase/              # Business logic
├── delivery/http/
│   ├── handler/          # HTTP handler
│   └── router.go         # Route definitions
├── pkg/response/         # Response helper
└── docs/                 # Swagger documentation (generated)
```

## Tech Stack

- **Bahasa**: Go 1.21+
- **Framework**: Gin
- **ORM**: GORM
- **Database**: PostgreSQL
- **Validasi**: go-playground/validator.v10
- **Dokumentasi**: Swaggo (Swagger)
- **Environment**: godotenv

## Installation

1. Clone repository
2. Pastikan Go 1.21+ sudah terinstall
3. Install dependencies:

```bash
go mod tidy
```

4. Install Swag CLI (untuk generate documentation):

```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

## Environment Variables

Copy `.env.example` menjadi `.env` dan sesuaikan:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=halogold
APP_PORT=8080
```

## Migration

Migration berjalan otomatis saat aplikasi dimulai. Tabel `users` dan `transactions` akan dibuat jika belum ada.

Saat pertama kali dijalankan, aplikasi akan membuat user default:
- **Nama**: John Doe
- **Email**: john@example.com

User ini akan digunakan untuk melakukan transaksi buy/sell.

## Running Application

```bash
make run
```

Atau:

```bash
go run cmd/main.go
```

Server akan berjalan di `http://localhost:8080`.

## Swagger

Generate dokumentasi Swagger:

```bash
make swagger
```

Akses Swagger UI di `http://localhost:8080/swagger/index.html`.

## API Endpoints

| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| GET | /price | Mendapatkan harga emas per gram |
| GET | /transactions | Mendapatkan seluruh transaksi |
| POST | /buy | Membeli emas |
| POST | /sell | Menjual emas |

### GET /price

Mengembalikan harga emas per gram dalam Rupiah.

**Response:**

```json
{
    "price": 1945200
}
```

### GET /transactions

Mengembalikan seluruh riwayat transaksi.

**Response:**

```json
{
    "transactions": [
        {
            "id": 1,
            "user_id": 1,
            "type": "buy",
            "amount": 500000,
            "gram": 0.2571,
            "created_at": "2026-07-25T10:00:00Z"
        }
    ]
}
```

### POST /buy

Membeli emas dengan nominal Rupiah.

**Request:**

```json
{
    "user_id": 1,
    "amount": 500000
}
```

**Response:**

```json
{
    "gram": 0.2571,
    "price": 1945200
}
```

### POST /sell

Menjual emas dengan jumlah gram.

**Request:**

```json
{
    "user_id": 1,
    "gram": 1
}
```

**Response:**

```json
{
    "amount": 1945200
}
```

## Example Request

```bash
# Get price
curl http://localhost:8080/price

# Get transactions
curl http://localhost:8080/transactions

# Buy gold
curl -X POST http://localhost:8080/buy \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1, "amount": 500000}'

# Sell gold
curl -X POST http://localhost:8080/sell \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1, "gram": 1}'
```

## Example Response

**Error Response:**

```json
{
    "success": false,
    "message": "validation failed",
    "errors": {
        "user_id": "this field is required",
        "amount": "value is too low"
    }
}
```

## Project Decisions

- **Clean Architecture**: Dipilih agar kode terstruktur, testable, dan mudah dikembangkan.
- **GORM**: ORM mempermudah CRUD standar tanpa boilerplate SQL.
- **Manual DI**: Lebih eksplisit tanpa kompleksitas DI container.
- **Interface di Usecase**: Usecase mendefinisikan interface repository (consumer-defined) untuk testability.
- **Response Sukses tanpa Wrapper**: Mengikuti format eksak BRD.
- **Response Error dengan Wrapper**: Konsisten untuk client-side error handling.

## Future Improvements

- Autentikasi JWT
- Dashboard dengan saldo user
- Riwayat transaksi per user
- Pagination dan filtering
- Unit test
- Docker containerization
- Integrasi harga emas real-time
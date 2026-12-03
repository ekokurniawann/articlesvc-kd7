Build ID: kd7

Source brief: PDF parsed directly

# Article Service

Article Service adalah REST API berbasis Go untuk mengelola data artikel. Layanan ini menyediakan operasi pembuatan, pengambilan, dan pencarian artikel dengan PostgreSQL sebagai penyimpanan data.

Proyek ini dikembangkan sebagai bagian dari Backend Engineer Assessment.

## Fitur

- Membuat artikel melalui `POST /articles`.
- Mengambil daftar artikel melalui `GET /articles`.
- Mencari artikel berdasarkan kata kunci pada judul dan isi.
- Memfilter artikel berdasarkan nama penulis.
- Melakukan pagination menggunakan cursor (keyset pagination).

## Teknologi

- **Bahasa pemrograman:** Go
- **Database:** PostgreSQL
- **Database driver:** pgx
- **Migration tool:** Goose

## Persyaratan

- [Go](https://go.dev/dl/)
- [PostgreSQL](https://www.postgresql.org/download/)
- [Goose CLI](https://pressly.github.io/goose/installation/) — untuk menjalankan migrasi database.

## Migrasi Database

Pastikan `DATABASE_DSN` sudah diarahkan ke database target sebelum menjalankan migrasi.

Validasi file migrasi:

```fish
goose -dir migrations validate
```

Terapkan migrasi yang belum dijalankan:

```fish
goose -dir migrations postgres "$DATABASE_DSN" up
```

Periksa status migrasi:

```fish
goose -dir migrations postgres "$DATABASE_DSN" status
```

Perintah `up` hanya menerapkan migrasi yang belum pernah dijalankan.

## Menjalankan Aplikasi

Atur environment variables yang dibutuhkan:

```bash
export APP_ENV=development
export DATABASE_DSN="postgres://articlesvc_kd7:<password>@localhost:5432/articlesvc_kd7?sslmode=disable"
```

Ganti `<password>` dengan password pengguna PostgreSQL.

Jalankan aplikasi secara langsung:

```bash
go run ./cmd/api
```

Build aplikasi:

```bash
go build -o bin/api ./cmd/api
```

Jalankan binary hasil build:

```bash
./bin/api
```

## Pengujian

Jalankan seluruh pengujian:

```bash
go test ./...
```
# Sharing Vision — Article API

Backend Go dan MySQL untuk use case Post Article. Memerlukan Go 1.26.5 dan MySQL 8.0.16+ (atau Docker Compose).

## Menjalankan

Jalankan dari direktori `backend`:

```sh
cp .env.example .env
set -a
. ./.env
set +a
docker compose up -d --wait
go run . migrate
go run .
```

Aplikasi membaca environment shell, bukan otomatis membaca `.env`. Compose menggunakan kredensial lokal pada `.env.example`; ganti untuk penggunaan selain pengembangan. Jika sudah memiliki MySQL, lewati perintah Docker dan atur `DB_ADDR`, `DB_USER`, `DB_PASSWORD` sesuai server Anda. Database selalu bernama `article`.

`go run . migrate` membuat database `article` dan tabel `posts` melalui migrasi SQL tertanam di program Go. Perintah ini aman diulang (CREATE IF NOT EXISTS), tetapi tidak mengubah tabel lama yang skemanya berbeda dan tidak menyediakan rollback. Akun migrasi memerlukan izin CREATE database/table. Akun runtime hanya memerlukan SELECT, INSERT, UPDATE, DELETE pada `article.posts`.

Alternatif pembuatan manual sesuai soal:

```sh
mysql -h 127.0.0.1 -u root -p < manual_setup.sql
```

Pilih SQL manual atau migrasi Go; tidak harus menjalankan keduanya. Volume Compose menyimpan data MySQL.

## Endpoint

| Method | URL | Respons sukses |
| --- | --- | --- |
| POST | `/article/` | 201 `{}` dan header `Location: /article/<id>` |
| GET | `/article/<limit>/<offset>` | 200 array artikel |
| GET | `/article/<id>` | 200 objek artikel |
| PUT | `/article/<id>` | 200 `{}` |
| DELETE | `/article/<id>` | 200 `{}` |

POST dan PUT menerima JSON dengan `Content-Type: application/json`:

```json
{
  "title": "Panduan Membuat Artikel dengan Golang",
  "content": "Artikel ini menjelaskan cara membuat layanan artikel menggunakan Golang dan MySQL. Setiap permintaan diperiksa sebelum disimpan agar judul, isi, kategori, dan status sesuai ketentuan. Pengujian API dilakukan melalui Postman untuk memastikan semua endpoint berjalan dengan baik.",
  "category": "Teknologi",
  "status": "publish"
}
```

Semua field wajib. Title minimal 20 dan maksimal 200 karakter; content minimal 200 karakter; category minimal 3 dan maksimal 100 karakter. Validasi panjang minimum mengabaikan spasi awal/akhir dan menghitung karakter Unicode. Content dibatasi 65535 byte sesuai kapasitas MySQL TEXT. Status hanya `publish`, `draft`, atau `thrash` (ejaan mengikuti soal, huruf kecil).

PUT mengganti seluruh field; mengirim nilai yang sama tetap sukses. DELETE menghapus permanen. Status `thrash` hanya nilai status dan tetap ditampilkan pada GET. Pagination memakai offset jumlah baris (mulai 0), limit positif, dan urutan ID naik. Hasil kosong adalah `[]`. Detail memuat title, content, category, dan status. Daftar juga memuat id dan date (waktu pembuatan UTC). ID artikel baru tersedia di header Location.

Kesalahan: 400 untuk JSON/validasi/parameter salah, 404 untuk artikel tidak ditemukan, 405 untuk method tidak didukung, 413 jika body melebihi 1 MiB, 415 jika Content-Type tidak sesuai, 500 untuk kegagalan database. Pesan internal database hanya dicatat di log.

## Postman

Import `postman/article.postman_collection.json`. Atur variabel `base_url` bila diperlukan, lalu jalankan collection secara berurutan. Request Create menyimpan ID otomatis dari header Location; Get, Update, dan Delete memakai ID tersebut. Setiap request memiliki assertion respons. Request terakhir menghapus artikel yang baru dibuat.

## Pengujian

```sh
go test -race ./...
go vet ./...
```

Pengujian mencakup validasi Unicode dan batas panjang, seluruh endpoint, pagination kosong, artikel tidak ditemukan, update tanpa perubahan, JSON tidak valid, body terlalu besar, serta Content-Type. Query database diuji memakai sqlmock; jalankan collection terhadap MySQL untuk pengujian integrasi sesungguhnya.

## Struktur clean architecture

```text
main.go                         # startup, shutdown, dan perintah migrate
internal/
  application/http.go           # menyusun dependency repository → service → handler
  configuration/config.go       # membaca konfigurasi environment
  domain/article.go             # model artikel dan error domain
  service/article.go            # use case, validasi, dan interface repository
  repository/mysql/
    database.go                 # koneksi serta connection pool MySQL
    article.go                  # query CRUD dan transaksi
  handler/article.go            # decode request dan pemetaan respons HTTP
  route/routes.go               # daftar seluruh endpoint
migrations/
  migrate.go                    # menjalankan migrasi database
  001_create_posts.sql           # skema tabel
```

Alur request: **route → handler → service → repository MySQL**. Service bergantung pada interface `ArticleRepository`; model domain dan service tidak mengimpor HTTP, SQL, atau driver MySQL. Handler menerima interface `ArticleUseCases`. Implementasi konkret dirangkai di `application.NewHTTPHandler`.

Validasi artikel berada di service sehingga tetap berlaku jika use case dipanggil di luar HTTP. Repository menerjemahkan baris yang tidak ditemukan menjadi error domain; handler memetakan error domain ke status HTTP. Konfigurasi tetap dibaca dari environment shell sesuai langkah menjalankan di atas.

Test service berjalan tanpa database. Test di `internal/application` memeriksa endpoint beserta rangkaian layer menggunakan sqlmock, termasuk transaksi update tanpa perubahan data. URL, format respons, dan perintah `go run .` / `go run . migrate` tetap sama.

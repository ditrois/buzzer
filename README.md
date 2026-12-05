# Buzzer

Percobaan Laravel Go untuk katalog pembanding jasa posting TikTok Indonesia.

## Yang sudah tersedia

- Katalog lima penyedia dengan harga paket, jumlah posting, biaya per posting, dan tautan sumber.
- Pencarian nama, filter anggaran **total paket**, dan urutan harga atau nama.
- Tampilan responsif berbahasa Indonesia dan pesan saat hasil kosong.
- SQLite lokal, migrasi, dan seeder yang aman dijalankan berulang kali.
- Tes HTTP untuk pencarian, kombinasi filter, urutan, input tidak didukung, dan seeding.
- GitHub Actions untuk tes, pemeriksaan frontend, dan build.

Ini adalah katalog awal; pemesanan dan pembayaran belum dibuat. Harga dicatat dari penawaran publik pada 6 Desember 2026, dapat berubah, dan bukan hasil verifikasi kualitas penyedia. Tidak ada klaim jaminan tayangan atau penjualan. Masing-masing penyedia tetap perlu dikonfirmasi langsung. Konten berbayar harus mengikuti ketentuan pengungkapan iklan platform.

## Stack

- Laravel Go `go.laravel.com v0.2.0`, dibuat dengan CLI resmi `0.5.1`.
- Go 1.27, toolchain dipatok ke 1.27.4.
- React 19, Inertia 3, TypeScript, Tailwind 4, Vite Plus.
- SQLite melalui driver Go murni, tanpa server database atau compiler C.

Laravel Go masih beta. Versi dependensi dikunci agar percobaan dapat diulang.

## Menjalankan lokal

Gunakan Go 1.27.4 dan Node 24.11+ (CI memakai Node 24).

```sh
cp .env.example .env
go run . key:generate
npm ci
go run . migrate
go run . db:seed
npm run build
go build -o app .
./app
```

Buka **http://127.0.0.1:8093**. Ubah `SERVER_PORT` dan `APP_URL` di `.env` jika port itu sudah dipakai. Dengan Go yang lebih lama, `GOTOOLCHAIN=go1.27.4` dapat ditambahkan sebelum perintah Go tanpa mengubah instalasi global.

Untuk pengembangan dengan hot reload, gunakan `npm run dev` setelah langkah migrasi dan seeding. Direktori `node_modules` dan cache kompilasi hanya diperlukan untuk pengembangan/build. Demo biasa cukup menjalankan `./app`; tidak memerlukan Redis, Postgres, Vite, atau worker antrean.

## Database dan konfigurasi

`.env.example` memakai `DATABASE_URL=sqlite:storage/database.sqlite`. File dibuat otomatis ketika database pertama kali diakses. Data katalog berada pada tabel `providers`, dan data awal ada di `database/seeders/seeders.go`.

`.env`, binary, database SQLite beserta file WAL/SHM, dan aset hasil build tidak masuk Git. Simpan `APP_KEY` dan cadangan database dengan aman. Gunakan key baru untuk setiap lingkungan.

Percobaan ini belum dideploy. Untuk VPS, gunakan volume disk persisten, backup SQLite yang konsisten, HTTPS/reverse proxy, dan `APP_DEBUG=false`. Jangan menaruh database SQLite pada filesystem sementara Laravel Cloud.

## Verifikasi

```sh
go test -race ./...
go vet ./...
npm run types:check
npm run check
npm run build
go build -o app .
```

Tes memakai database SQLite in-memory terisolasi, tidak mengubah data lokal. `/up` adalah endpoint liveness aplikasi, bukan pemeriksaan mendalam terhadap database.

Lokasi manifest frontend ditetapkan ke `public/build/.vite/manifest.json` agar cocok dengan Laravel Go 0.2.0.

## Sumber data awal

- [IndoBuzzer.net](https://www.indobuzzer.net/service/jasa-posting-tiktok)
- [BuzzerIndo](https://buzzerindo.com/jasa-posting-tiktok/)
- [Jasamarketplace](https://jasamarketplace.id/jasa-posting-tiktok)
- [IGTrend](https://igtrend.id/jasa-posting-tiktok)
- [BuzzerBaik](https://buzzerbaik.com/service/post-content-tiktok)

## Referensi framework

- [Laravel Go](https://laravel.com/go/docs/installation)
- Dokumentasi yang sesuai versi tersedia di modul `go.laravel.com`, ditemukan melalui `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh`.

# Buzzer

Platform kampanye konten untuk brand dan kreator Indonesia, terinspirasi model produk [TryBuzzer](https://www.trybuzzer.com/). Menggunakan Laravel Go, Inertia, React, dan SQLite, dengan desain dan implementasi sendiri.

**Versi ini memakai transfer, verifikasi akun sosial, dan review views secara manual**, sesuai keputusan produk. Periksa status CI di GitHub terhadap commit yang sedang ditinjau.

## Alur aplikasi

| Peran | Kemampuan |
| --- | --- |
| Pengunjung | Landing page, jelajah/filter kampanye, baca brief, daftar sebagai brand atau kreator |
| Brand | Login, buat/edit draft, top up dengan bukti transfer, ajukan anggaran, jeda/lanjut/tutup kampanye, lihat konten dan pengeluaran, unduh CSV |
| Kreator | Ajukan kepemilikan akun TikTok/Instagram/Threads, bergabung, kirim tautan konten dan bukti analitik, klaim pertambahan views, pantau pendapatan, ajukan penarikan |
| Admin | Review kampanye, kepemilikan akun dan klaim, konfirmasi transfer masuk/keluar, tolak dengan alasan, atur rekening penerima, lihat audit |

Akun yang ditolak dapat mengirim bukti kepemilikan baru. Konten duplikat dikenali dari URL yang dinormalisasi; parameter tracking dibuang. Tautan TikTok/Threads harus cocok dengan username akun terverifikasi. Kepemilikan konten Instagram diperiksa admin dari bukti analitik.

## Menjalankan lokal

Prasyarat: Go 1.27.4 dan Node 24.11+. Laravel Go yang dipakai adalah `go.laravel.com v0.2.0` (beta). Dependensi dikunci.

```sh
cp .env.example .env
go run . key:generate
npm ci
go run . migrate
npm run build
go build -o app .
./app
```

Buka **http://127.0.0.1:8093**. `SERVER_HOST` default adalah loopback; port diatur dengan `SERVER_PORT`. Jika Go lokal lebih lama, gunakan `GOTOOLCHAIN=go1.27.4` sebelum perintah Go.

Tidak perlu server Postgres atau Redis. SQLite disimpan di `storage/database.sqlite`. Pengaturan `DB_MAX_CONNECTIONS=1` membantu menserialisasi transaksi SQLite pada satu proses aplikasi.

Untuk hot reload: `npm run dev`. Untuk pengiriman email antrean: `go run . queue:work`. Mailer default `log`; sebelum mengirim email sungguhan, konfigurasi penyedia email dan jalankan worker. Link reset kata sandi berlaku melalui email dan menggunakan cache database.

### Mencoba tiga peran dengan data simulasi

Hanya pada mesin lokal, set `BUZZER_DEMO=true` dalam `.env`, dengan `APP_ENV=local` dan `SERVER_HOST=127.0.0.1`, lalu:

```sh
go run . db:seed
```

Mode ini membuat empat kampanye contoh, saldo simulasi brand, dan akun:

| Peran | Email | Password demo |
| --- | --- | --- |
| Kreator | `creator@buzzer.test` | `DemoBuzzer12345!` |
| Brand | `brand@buzzer.test` | `DemoBuzzer12345!` |
| Admin | `admin@buzzer.test` | `DemoBuzzer12345!` |

Di halaman login, pilih tombol peran lalu klik **Masuk**. Banner selalu menandai mode demo. **Jangan melakukan transfer uang nyata.** Data seed tidak ditimpa atau dikreditkan ulang ketika seeder diulang. Tanpa mode demo, seeder tidak membuat data contoh. Login dan sesi akun bertanda demo ditolak di luar environment `local`.

### Membuat admin asli

Gunakan database produksi baru tanpa data simulasi. Set `BUZZER_ADMIN_EMAIL` dan `BUZZER_ADMIN_PASSWORD` (minimal 16 karakter) hanya selama menjalankan:

```sh
go run . app:admin
```

Hapus dua variabel bootstrap sesudahnya. Perintah menolak mengganti akun yang sudah ada. Pendaftaran publik hanya menerima peran brand/kreator dan tidak dapat mengatur saldo.

## Panduan operasional manual

### 1. Dana masuk dan kampanye

1. Admin memasukkan rekening bisnis penerima di **Pusat admin → Pengaturan**.
2. Brand mentransfer secara terpisah, lalu memasukkan nominal dan bukti di **Dompet**. Minimal top up Rp50.000. Form diblokir sebelum rekening penerima diatur.
3. Admin mencocokkan uang yang benar-benar diterima dengan mutasi rekening. Masukkan referensi bank yang unik, centang konfirmasi, lalu setujui. Screenshot saja tidak cukup. Pengajuan ditolak harus memiliki alasan.
4. Brand membuat draft berisi brief, disclosure konten berbayar, materi, platform, CPM, anggaran, minimum views, batas pendapatan per video, dan tanggal akhir.
5. Saat draft diajukan, seluruh anggaran ditahan dari saldo. Admin memeriksa brief sebelum mengaktifkan. Kampanye ditolak atau ditutup mengembalikan sisa anggaran satu kali. Tarif/anggaran tidak dapat diedit setelah pengajuan.

### 2. Akun sosial, konten, dan views

1. Kreator mengirim username dan bukti akses profil/edit profil/analitik, tanpa password atau OTP. Admin memverifikasi kepemilikan sebelum akun dipakai untuk submission.
2. Kreator bergabung ke kampanye, mengikuti brief, memublikasikan konten di platformnya, lalu mengirim URL langsung serta bukti analitik privat.
3. Admin memeriksa username, kesesuaian konten, hak materi, disclosure, periode kampanye, dan keaslian analitik. Masukkan **total views yang terverifikasi**, tidak boleh melebihi klaim pengguna.
4. Views bot, views yang dibeli, bukti tidak sesuai, atau konten yang tidak memenuhi brief ditolak dengan catatan. Sistem tidak mendeteksi fraud secara otomatis; ketepatan review tetap tanggung jawab admin.
5. Klaim lanjutan untuk video yang sama memakai total views terbaru. Hanya selisih pendapatan yang dibayar; satu video hanya boleh memiliki satu klaim pending.
6. Tanggal akhir memakai **WITA (UTC+8)**. Kampanye yang dijeda tidak menerima klaim baru, tetapi klaim pending dapat direview. Penutupan kampanye diblokir selama masih ada klaim pending; jeda kampanye, tuntaskan review, lalu tutup untuk mengembalikan sisa anggaran.

### 3. Penarikan

1. Kreator mengajukan minimal Rp50.000 ke bank/e-wallet Indonesia. Saldo langsung ditahan untuk mencegah penarikan melebihi dana tersedia.
2. Admin melihat tujuan rekening hanya di halaman admin, melakukan transfer di aplikasi bank secara terpisah, lalu memasukkan referensi unik dan mengonfirmasi dana sudah terkirim.
3. Penolakan harus memiliki alasan; dana ditahan dikembalikan satu kali. Status “Ditransfer” adalah konfirmasi operator, bukan hasil webhook bank.

### Perhitungan dan pencatatan

Semua uang berupa integer rupiah. Untuk satu video:

```text
total pendapatan = min(floor(total views terverifikasi × CPM / 1000), batas per video)
pembayaran klaim = total pendapatan − seluruh pembayaran terdahulu untuk video itu
```

Jika anggaran kampanye tidak mencukupi, persetujuan klaim gagal seluruhnya; status, saldo, dan pendapatan video tidak berubah. Pembaruan saldo, ledger, dan status diproses dalam transaksi. Referensi mutasi top up/penarikan harus unik. Review ulang atas transaksi yang sudah diproses tidak menambah saldo lagi. Statistik views menghitung total setiap video, bukan menjumlahkan ulang klaim kumulatif.

## Data dan keamanan

- `.env`, key aplikasi, binary, database, WAL/SHM, dan hasil build tidak masuk Git.
- Bukti analitik/transfer disimpan di disk `local` privat. Download wajib melalui pemeriksaan pemilik/admin; tidak ada URL publik ke folder evidence.
- Nomor rekening penarikan dienkripsi menggunakan `APP_KEY`. Riwayat kreator hanya menampilkan bank dan empat digit terakhir. Admin berwenang dapat membaca tujuan penuh untuk melakukan transfer.
- Password disimpan sebagai bcrypt. Hash, token remember, path file privat, dan data rekening terenkripsi tidak dimasukkan ke payload halaman.
- Login, registrasi, reset password, dan pengajuan penarikan memiliki pembatasan request. Form menggunakan proteksi CSRF bawaan framework.
- Tindakan finansial dan keputusan admin dicatat dalam audit. Laporan CSV memproteksi awalan formula pada kolom teks.
- Tabel katalog `providers` dari starter sebelumnya dipertahankan oleh riwayat migrasi agar data lokal tidak dihapus. UI dan kode katalog tidak lagi digunakan.

## Verifikasi

```sh
go test -race ./...
go vet ./...
npm run types:check
npm run check
npm run build
go build -o app .
```

Tes menggunakan SQLite in-memory terisolasi dan disk privat palsu, tidak mengubah database demo. Cakupan meliputi siklus kampanye lengkap, reservasi/refund saldo, review ganda, penarikan bersamaan, referensi bank duplikat, klaim incremental, anggaran habis, akses antar pengguna/brand, password, upload, dan pembatasan akun demo.

## Sebelum operasi publik

Aplikasi ini belum dideploy. Tentukan host/domain, gunakan database produksi baru, `APP_ENV=production`, `APP_DEBUG=false`, `BUZZER_DEMO=false`, HTTPS, cookie secure, backup SQLite yang konsisten dan backup file privat, serta penyedia email/worker. Gunakan disk persisten; filesystem sementara Laravel Cloud tidak sesuai untuk SQLite lokal.

Operasi manual dapat berjalan tanpa API sosial atau gateway pembayaran. Pembacaan otomatis konten/views, OAuth TikTok/Meta, transfer otomatis/webhook bank, dan aplikasi native iOS/Android belum diimplementasikan. Fitur-fitur tersebut membutuhkan pekerjaan dan konfigurasi tersendiri; tidak disimulasikan sebagai koneksi live.

Manifest frontend disetel ke `public/build/.vite/manifest.json` sesuai Laravel Go 0.2.0. Dokumentasi framework versi terpasang dapat ditemukan melalui `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh`.

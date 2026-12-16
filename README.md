# SIPACAR

**Sistem Informasi Pengelolaan Inventaris Carangrejo**

SIPACAR merupakan aplikasi pengelolaan inventaris berbasis Go yang dikembangkan untuk membantu Pemerintah Desa Carangrejo dalam mengelola inventaris operasional desa secara lebih tertata, terdokumentasi, dan mudah dipantau.

Aplikasi ini digunakan untuk mencatat berbagai barang inventaris seperti Alat Tulis Kantor (ATK), laptop, printer, meja, kursi, lemari, serta peralatan operasional lainnya yang digunakan dalam aktivitas pemerintahan desa.

> **Catatan**
>
> SIPACAR **bukan pengganti SIPADES**. SIPACAR berfungsi sebagai sistem pendukung yang berfokus pada pengelolaan inventaris internal desa, sedangkan SIPADES tetap digunakan sebagai sistem administrasi aset pemerintah desa.

---

# Philosophy

SIPACAR dikembangkan dengan beberapa prinsip utama:

- Sederhana dan mudah digunakan.
- Ringan serta tidak memerlukan server database terpisah.
- Mudah dipelihara dan dikembangkan.
- Mengutamakan keterbacaan kode (*readability*).
- Menggunakan komponen yang reusable.
- Memisahkan business logic dan presentation layer.
- Cocok digunakan sebagai aplikasi inventaris internal desa.
- Dapat dijalankan secara lokal melalui browser maupun aplikasi desktop Windows.

---

# Features

## Dashboard

- Menampilkan Total Barang.
- Menampilkan Total Stok.
- Menampilkan Total Barang Masuk.
- Menampilkan Total Barang Keluar.
- Dapat diakses tanpa login.

## Autentikasi dan Hak Akses

- Login dan Logout.
- Dua role pengguna: Administrator dan Super Administrator.
- Pembatasan akses berdasarkan role.
- Session login dengan masa berlaku 8 jam.
- Profil pengguna.
- Fitur ubah password.
- Pengelolaan pengguna oleh Super Administrator.
- Reset password Administrator oleh Super Administrator.

## Data Barang

- CRUD Barang.
- Kode barang otomatis berdasarkan kategori dan nomor urut.
- Informasi stok awal.
- Informasi stok akhir.
- Detail barang.
- Riwayat transaksi barang.

## Kategori

- CRUD Kategori.
- Kode kategori unik.
- Sinkronisasi otomatis kode barang ketika kode kategori berubah.
- Validasi agar kategori yang masih digunakan tidak dapat dihapus.

## Barang Masuk

- Pencatatan transaksi barang masuk.
- Riwayat transaksi.
- Penambahan stok otomatis.

## Barang Keluar

- Pencatatan transaksi barang keluar.
- Riwayat transaksi.
- Pengurangan stok otomatis.
- Validasi stok agar tidak menjadi negatif.

## Laporan

- Export data inventaris ke Microsoft Excel (.xlsx).

## Log Kegiatan

- Pencatatan aktivitas pengguna.
- Riwayat login dan logout.
- Pencatatan aktivitas pengelolaan data dan pengguna.
- Akses log kegiatan khusus Super Administrator.

## Keluar Aplikasi

- Tombol khusus untuk menghentikan aplikasi.
- Menghapus seluruh sesi login ketika aplikasi dihentikan.
- Menghentikan server lokal dan menutup koneksi database secara teratur.

## User Interface

- Responsive Navbar.
- Bootstrap Modal.
- Flash Message.
- Bootstrap 5.
- CSS Global.
- Reusable Template.

---

# Technology Stack

- Go (Golang)
- SQLite
- HTML Template
- Bootstrap 5.3.7
- Bootstrap Icons 1.11.3
- Excelize
- Air (development live reload)

---

# Project Structure

```text
belajar-go/
│
├── main.go
├── handlers.go
├── database.go
├── models.go
├── template.go
├── flash.go
├── app_paths.go
│
├── templates/
│   ├── home.html
│   ├── barang.html
│   ├── detail_barang.html
│   ├── tambah_barang.html
│   ├── edit_barang.html
│   ├── kategori.html
│   ├── tambah_kategori.html
│   ├── edit_kategori.html
│   ├── barang_masuk.html
│   ├── barang_keluar.html
│   └── partials/
│
├── static/
│   └── css/
│       └── style.css
│
├── inventaris.db
├── go.mod
└── go.sum
```

---

# Database Schema

SIPACAR menggunakan SQLite sebagai database lokal.

## Tabel barang

| Field | Keterangan |
|---|---|
| id | ID barang |
| kode_barang | Kode inventaris |
| kategori_id | Relasi kategori |
| nama | Nama barang |
| stok_awal | Stok awal |
| jumlah | Stok saat ini |
| tempat | Lokasi barang |
| kondisi | Kondisi barang |

## Tabel kategori

| Field | Keterangan |
|---|---|
| id | ID kategori |
| kode | Kode kategori |
| nama | Nama kategori |

## Tabel barang_masuk

| Field | Keterangan |
|---|---|
| id | ID transaksi |
| barang_id | Relasi barang |
| jumlah | Jumlah barang masuk |
| tanggal | Tanggal transaksi |
| keterangan | Keterangan transaksi |

## Tabel barang_keluar

| Field | Keterangan |
|---|---|
| id | ID transaksi |
| barang_id | Relasi barang |
| jumlah | Jumlah barang keluar |
| tanggal | Tanggal transaksi |
| diambil_oleh | Pihak yang mengambil |
| keperluan | Keperluan pengambilan |
| keterangan | Keterangan transaksi |

## Tabel users

Menyimpan informasi akun pengguna, password yang telah di-hash, role, dan status akun.

## Tabel sessions

Menyimpan token dan informasi masa berlaku sesi login pengguna.

## Tabel log_kegiatan

Menyimpan riwayat aktivitas pengguna, termasuk jenis aktivitas, keterangan, dan waktu aktivitas.

---

# Application Architecture

```text
User
 │
 ▼
Browser
 │
 ▼
HTTP Handler
 │
 ▼
Business Logic
 │
 ▼
SQLite Database

HTML Template
 │
 ▼
Browser
```

Aplikasi berjalan sebagai server lokal pada alamat:

```text
http://127.0.0.1:8080
```

---

# How to Run

## Development Mode

Clone repository:

```bash
git clone https://github.com/roroayu16/inventaris-desa-go.git
```

Masuk ke folder proyek:

```bash
cd inventaris-desa-go
```

Install dependency:

```bash
go mod tidy
```

Jalankan aplikasi:

```bash
go run .
```

Atau gunakan Air untuk live reload:

```bash
air
```

Buka browser:

```text
http://127.0.0.1:8080
```

## Desktop Application (Windows)

SIPACAR juga dapat dijalankan sebagai aplikasi desktop Windows menggunakan file executable.

Build aplikasi:

```bash
go build -ldflags="-H windowsgui" -o SIPACAR.exe .
```

Siapkan file dan folder berikut dalam satu direktori:

```text
SIPACAR/
│
├── SIPACAR.exe
├── inventaris.db
├── templates/
└── static/
```

Jalankan aplikasi dengan klik dua kali pada:

```text
SIPACAR.exe
```

Browser akan terbuka secara otomatis dan menampilkan halaman SIPACAR.

Untuk menghentikan aplikasi, gunakan tombol **Keluar Aplikasi** pada dashboard.

> **Penting:** File `inventaris.db` menyimpan seluruh data inventaris dan pengguna. Pastikan database tetap berada di lokasi yang sama dengan aplikasi dan lakukan backup secara berkala.

---

# Design System

## Background

```text
#eef6ef
```

## Framework

- Bootstrap 5.3.7

## Notification

- Flash Message berbasis Cookie.
- Auto Close.
- Manual Close.

---

# Current Version

**Version 1.0 – Desktop Application**

Fitur yang telah selesai dikembangkan:

- Dashboard.
- CRUD Barang.
- CRUD Kategori.
- Kode barang otomatis.
- Barang Masuk.
- Barang Keluar.
- Detail dan Riwayat Transaksi.
- Export Excel.
- Login dan Logout.
- Hak Akses Administrator dan Super Administrator.
- Profil dan Ubah Password.
- Kelola User.
- Log Kegiatan.
- Session Management.
- Keluar Aplikasi.
- Desktop Executable (.exe).
- Pengujian fitur dan alur aplikasi.

---

# Roadmap

Rencana pengembangan berikutnya:

- Export laporan PDF.
- Satuan barang.
- Pengaturan stok minimum.
- Notifikasi stok minimum.
- Pengembangan dashboard statistik.
- Penyempurnaan dokumentasi dan pengujian.

---

# Development Notes

Beberapa prinsip yang diterapkan selama pengembangan:

- Business Logic dipisahkan dari HTTP Handler.
- Query database ditempatkan pada layer database.
- Template menggunakan reusable partial.
- CSS menggunakan global stylesheet.
- Database menggunakan SQLite lokal.
- Lokasi database, template, dan static assets ditentukan berdasarkan direktori aplikasi.
- Aplikasi desktop dapat dijalankan tanpa membuka terminal.
- Kode dibuat dengan mempertimbangkan maintainability dan readability.

---

# Author

**Fasha**

Dikembangkan sebagai proyek Sistem Informasi Pengelolaan Inventaris Desa Carangrejo menggunakan Go (Golang), SQLite, dan Bootstrap.

---

# License

Project ini dikembangkan untuk tujuan akademik dan implementasi sistem inventaris internal Pemerintah Desa Carangrejo.
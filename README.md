
# RESTful API Rental Kendaraan

## Identitas

| Keterangan | Data |
|---|---|
| Nama | Ahmadin Irfan Fauzi |
| NIM | H1H024060 |
| Mata Kuliah | Pemrograman Web II |
| Ujian | CPMK 4 |
| Nomor Paket | 10 |

## Deskripsi Proyek

Aplikasi RESTful API Rental Kendaraan merupakan aplikasi backend berbasis Golang yang digunakan untuk mengelola data kendaraan, pelanggan, transaksi penyewaan, pengembalian kendaraan, serta laporan pendapatan.

Aplikasi menggunakan Fiber sebagai framework HTTP, GORM sebagai ORM, dan MySQL sebagai database.

## Teknologi

- Golang
- Fiber
- GORM
- MySQL
- Postman
- Git dan GitHub

## Fitur Utama

1. CRUD kendaraan.
2. CRUD pelanggan.
3. Pembuatan transaksi rental.
4. Validasi format nomor polisi.
5. Perhitungan biaya rental berdasarkan jumlah hari dan tarif harian.
6. Pencegahan bentrok jadwal penyewaan.
7. Validasi status kendaraan.
8. Pengembalian kendaraan.
9. Perhitungan denda keterlambatan sebesar 150% dari tarif harian.
10. Laporan pendapatan berdasarkan jenis kendaraan.

## Struktur Proyek

```text
.
├── app/
│   ├── controllers/
│   └── models/
├── bootstrap/
├── config/
├── database/
├── docs/
├── routes/
├── screenshots/
├── tests/
├── .env.example
├── .gitignore
├── go.mod
├── go.sum
└── main.go
```

## Instalasi dan Menjalankan Aplikasi

### 1. Clone Repository

```bash
git clone https://github.com/Hemeledi/pweb2-cpmk4-H1H024060-paket10.git
cd pweb2-cpmk4-H1H024060-paket10
```

### 2. Membuat Database

Buat database MySQL dengan perintah:

```sql
CREATE DATABASE rental_kendaraan;
```

### 3. Konfigurasi Environment

Salin file `.env.example` menjadi `.env`.

```bash
copy .env.example .env
```

Sesuaikan konfigurasi database:

```env
APP_NAME=RentalKendaraan
APP_PORT=3000

DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=
DB_NAME=rental_kendaraan
```

Sesuaikan `DB_USER` dan `DB_PASSWORD` dengan konfigurasi MySQL masing-masing.

### 4. Instalasi Dependency

```bash
go mod tidy
```

### 5. Menjalankan Aplikasi

```bash
go run .
```

Aplikasi berjalan pada:

```text
http://localhost:3000
```

Migrasi tabel dilakukan otomatis menggunakan GORM ketika aplikasi dijalankan.

## Daftar Endpoint API

### Kendaraan

| Method | Endpoint | Fungsi |
|---|---|---|
| GET | `/api/vehicles` | Menampilkan semua kendaraan |
| GET | `/api/vehicles/:id` | Detail kendaraan |
| POST | `/api/vehicles` | Menambahkan kendaraan |
| PUT | `/api/vehicles/:id` | Mengubah kendaraan |
| DELETE | `/api/vehicles/:id` | Menghapus kendaraan |

### Pelanggan

| Method | Endpoint | Fungsi |
|---|---|---|
| GET | `/api/customers` | Menampilkan semua pelanggan |
| GET | `/api/customers/:id` | Detail pelanggan |
| POST | `/api/customers` | Menambahkan pelanggan |
| PUT | `/api/customers/:id` | Mengubah pelanggan |
| DELETE | `/api/customers/:id` | Menghapus pelanggan |

### Rental

| Method | Endpoint | Fungsi |
|---|---|---|
| GET | `/api/rentals` | Menampilkan semua rental |
| POST | `/api/rentals` | Membuat transaksi rental |
| POST | `/api/rentals/:id/return` | Mengembalikan kendaraan |

### Laporan

| Method | Endpoint | Fungsi |
|---|---|---|
| GET | `/api/reports/revenue` | Laporan pendapatan berdasarkan jenis kendaraan |

## Contoh Data Pengujian

### Kendaraan

```json
{
  "name": "Toyota Avanza",
  "type": "MPV",
  "plate_number": "R 1234 AB",
  "daily_rate": 350000,
  "status": "available"
}
```

### Pelanggan

```json
{
  "name": "Ahmad Fauzi",
  "email": "ahmad@example.com",
  "phone": "081234567890",
  "license_number": "SIM12345678"
}
```

### Rental

```json
{
  "vehicle_id": 1,
  "customer_id": 1,
  "start_date": "2026-12-20",
  "end_date": "2026-12-22"
}
```

## Status Pengerjaan Tantangan

| Tantangan | Deskripsi | Status |
|---|---|---|
| T1 | Perhitungan biaya rental, validasi tanggal, dan format nomor polisi | Selesai |
| T2 | Pencegahan bentrok jadwal dan validasi status kendaraan | Selesai |
| T3 | Pengembalian kendaraan, denda keterlambatan 150%, dan laporan pendapatan | Selesai |

### Hasil Pengujian

- Biaya rental Toyota Avanza: Rp700.000.
- Denda keterlambatan selama 3 hari: Rp1.575.000.
- Total pendapatan dua transaksi MPV: Rp2.975.000.
- Seluruh pengujian utama T1, T2, dan T3 berhasil.

## Screenshot Pengujian Postman

Screenshot pengujian akan disimpan pada folder `screenshots/`.

1. Pengujian CRUD kendaraan.
   <img width="1087" height="982" alt="image" src="https://github.com/user-attachments/assets/c8f625ce-a9d7-4b46-86ef-71e79d7c209a" />
   <img width="1078" height="916" alt="image" src="https://github.com/user-attachments/assets/1e279c5c-8ed4-4231-b785-0e175225445b" />

2. Pengujian CRUD pelanggan.
 <img width="1073" height="875" alt="image" src="https://github.com/user-attachments/assets/5bcfeefe-0715-4793-80fd-73a22a752197" />
 <img width="1045" height="955" alt="image" src="https://github.com/user-attachments/assets/4b2254d0-dfa5-40e3-958e-9d398fe046fc" />


4. Pengujian transaksi rental dan validasi bentrok jadwal.
 <img width="1086" height="1006" alt="image" src="https://github.com/user-attachments/assets/830de16d-90e1-4ab0-a57c-cd755fd2e8b7" />
 <img width="1069" height="966" alt="image" src="https://github.com/user-attachments/assets/6c9ad082-b445-44f4-b97b-cbdfac8106ae" />


6. Pengujian pengembalian kendaraan dan laporan pendapatan.
   <img width="1070" height="638" alt="image" src="https://github.com/user-attachments/assets/a397f185-8a83-43d5-9cc8-9b86abc36417" />
   <img width="1096" height="851" alt="image" src="https://github.com/user-attachments/assets/2763392b-d043-4c56-ad49-35e94e430b8c" />



## Video Demonstrasi

Link video: (https://youtu.be/i2299GiGJwE?si=iaOgRi3lLsM9umJM)

## Repository

https://github.com/Hemeledi/pweb2-cpmk4-H1H024060-paket10


# Jawaban Ujian CPMK 4 Pemrograman Web II

**Nama:** Ahmadin Irfan Fauzi  
**NIM:** H1H024060  
**Paket:** 10 – Rental Kendaraan  
**Repository:** https://github.com/Hemeledi/pweb2-cpmk4-H1H024060-paket10  
**Video:** BELUM DIISI

---

## Pertanyaan 1

**Mengapa logika bisnis (hitung biaya, cek ketersediaan) sebaiknya diletakkan di lapisan service terpisah dari handler? Tunjukkan bagian kode yang tepat.**

Logika bisnis sebaiknya dipisahkan dari handler agar kode program lebih terstruktur, mudah dipelihara, dan dapat digunakan kembali.

Handler bertugas menerima request HTTP, membaca parameter atau body, memanggil proses bisnis, kemudian mengembalikan response JSON dengan status HTTP yang sesuai.

Sementara itu, service bertugas menjalankan aturan bisnis aplikasi, seperti menghitung total biaya sewa, memeriksa ketersediaan kendaraan, memeriksa bentrok jadwal rental, dan menghitung denda keterlambatan.

Pemisahan tersebut memberikan beberapa keuntungan:
1. Memudahkan pengujian logika bisnis tanpa harus mengirim request HTTP.
2. Menghindari pengulangan kode pada beberapa handler.
3. Mempermudah pemeliharaan dan pengembangan aplikasi.
4. Membuat tanggung jawab setiap bagian program lebih jelas.

Pada proyek Rental Kendaraan, proses pembuatan rental dan pengembalian kendaraan berada pada:

- `app/controllers/rental_controller.go`
  - Fungsi `CreateRental`: memeriksa kendaraan, pelanggan, tanggal, bentrok jadwal, dan menghitung biaya rental.
  - Fungsi `ReturnRental`: memeriksa pengembalian dan menghitung denda keterlambatan.

**Catatan implementasi:** Pada versi proyek saat ini, logika bisnis masih berada di controller/handler dan belum dipisahkan menjadi package service tersendiri. Pemisahan ke `app/services/` merupakan perbaikan arsitektur yang dapat dilakukan agar sesuai prinsip separation of concerns.

**Rujukan kode:** `app/controllers/rental_controller.go`, fungsi `CreateRental` dan `ReturnRental`. Nomor baris: isi setelah diperiksa di VS Code.

---

## Pertanyaan 2

**Jelaskan bagaimana error dari GORM (`gorm.ErrRecordNotFound`, duplicate key MySQL 1062) dipetakan menjadi status HTTP yang tepat.**

Error dari GORM perlu diterjemahkan menjadi status HTTP agar client API dapat memahami penyebab kegagalan request tanpa menerima detail internal database.

Beberapa contoh pemetaan error:

1. `gorm.ErrRecordNotFound` dipetakan menjadi HTTP 404 Not Found karena data yang dicari tidak ditemukan.
2. Duplicate key MySQL error 1062 dipetakan menjadi HTTP 409 Conflict karena data yang dimasukkan melanggar nilai unik, misalnya nomor polisi atau email yang sudah digunakan.
3. Kesalahan validasi input dipetakan menjadi HTTP 422 Unprocessable Entity atau 400 Bad Request sesuai standar API yang diterapkan.
4. Kesalahan database yang tidak terduga dipetakan menjadi HTTP 500 Internal Server Error.

Contoh penerapan pada API Rental Kendaraan:

- Ketika mencari kendaraan berdasarkan ID yang tidak tersedia, API seharusnya mengembalikan 404.
- Ketika menambahkan kendaraan dengan nomor polisi yang sudah digunakan, API seharusnya mengembalikan 409.
- Ketika format nomor polisi tidak valid, API mengembalikan 400 atau 422 sesuai implementasi validasi.

Pemetaan error yang tepat membuat response API lebih konsisten dan tidak membocorkan informasi internal database kepada client.

**Rujukan kode:**
- `app/controllers/vehicle_controller.go` — fungsi `CreateVehicle`, `GetVehicle`, dan validasi nomor polisi.
- `app/controllers/customer_controller.go` — fungsi `CreateCustomer` dan `GetCustomer`.
- `app/controllers/rental_controller.go` — fungsi `CreateRental` dan `ReturnRental`.

Nomor baris: isi setelah diperiksa di VS Code.

---

## Pertanyaan 3

**Apa itu CORS dan kapan browser memblokir request ke API? Tunjukkan konfigurasi CORS.**

CORS (Cross-Origin Resource Sharing) adalah mekanisme keamanan browser yang mengatur apakah suatu halaman web dari origin tertentu diperbolehkan mengakses resource dari server dengan origin berbeda.

Origin terdiri dari kombinasi protokol, domain, dan port.

Contohnya:
- Frontend: `http://localhost:5173`
- Backend API: `http://localhost:3000`

Keduanya memiliki port berbeda sehingga termasuk origin berbeda.

Browser dapat membatasi request cross-origin apabila server tidak memberikan header CORS yang sesuai. Untuk request tertentu, browser terlebih dahulu mengirim preflight request menggunakan metode OPTIONS untuk memeriksa izin dari server.

CORS bukan mekanisme autentikasi. CORS mengatur akses lintas origin melalui browser, sedangkan autentikasi digunakan untuk memastikan identitas pengguna.

Pada Fiber, CORS dapat dikonfigurasi menggunakan middleware `cors` dari Fiber:

```go
import (
    "github.com/gofiber/fiber/v3"
    "github.com/gofiber/fiber/v3/middleware/cors"
)

func main() {
    app := fiber.New()

    app.Use(cors.New(cors.Config{
        AllowOrigins: []string{
            "http://localhost:5173",
        },
        AllowMethods: []string{
            "GET",
            "POST",
            "PUT",
            "PATCH",
            "DELETE",
            "OPTIONS",
        },
        AllowHeaders: []string{
            "Origin",
            "Content-Type",
            "Accept",
            "Authorization",
        },
    }))

    // Registrasi route API
}
```

Konfigurasi tersebut mengizinkan frontend pada `http://localhost:5173` mengakses API melalui metode HTTP yang ditentukan.

Untuk deployment, origin harus disesuaikan dengan alamat frontend sebenarnya. Sebaiknya tidak menggunakan wildcard `*` apabila API menggunakan kredensial atau cookie.

**Rujukan kode:** `main.go` atau file bootstrap tempat middleware Fiber didaftarkan. Nomor baris: isi setelah konfigurasi CORS diperiksa.

---

## Status Tantangan

- **T1 – Selesai:** Perhitungan biaya rental berdasarkan jumlah hari dan tarif harian, validasi tanggal, serta format nomor polisi.
- **T2 – Selesai:** Pencegahan bentrok jadwal dan validasi status kendaraan.
- **T3 – Selesai:** Pengembalian kendaraan, perhitungan denda keterlambatan 150% tarif harian, dan laporan pendapatan berdasarkan jenis kendaraan.

## Hasil Pengujian

- Total biaya rental: Rp700.000.
- Denda keterlambatan tiga hari: Rp1.575.000.
- Total pendapatan laporan MPV: Rp2.975.000.
- Pemeriksaan package dengan `go test ./...` berhasil dikompilasi, tetapi belum memiliki file pengujian otomatis.

## Video Demonstrasi

Link YouTube: BELUM DIISI


# Indorea: Indonesia Administrative Area API

[![Status](https://img.shields.io/badge/Status-Active-brightgreen.svg)](https://github.com/Rettorio/indorea)

Sebuah **RESTful API** yang menyediakan data lengkap mengenai struktur administratif wilayah Indonesia (Provinsi, Kota/Kabupaten, Distrik, dan Desa).

> **API Wilayah Indonesia**

---

## Essential Features

*   **Data Lengkap:** Akses terstruktur ke data Provinsi, Kota/Kabupaten, Distrik, dan Desa di Indonesia.
*   **Pencarian Fleksibel:** Mendukung pencarian berdasarkan **Kode** atau **Nama**.
*   **Pagination:** Kontrol ukuran *output* melalui parameter `size`.
*   **Containerization:** Dukungan **Docker Container** sedang dalam pengembangan untuk *deployment* yang mudah.

---

## Installation & Usage

Ikuti langkah-langkah berikut untuk menjalankan API secara lokal:

1.  **Klon Repositori:**
    ```bash
    git clone https://github.com/Rettorio/indorea.git
    cd indorea
    ```

2.  **Konfigurasi Lingkungan:**
    Salin *file* contoh dan buat `.env` Anda:
    ```bash
    cp .env.example .env
    ```
    *(Edit `.env` sesuai kebutuhan Anda.)*

3.  **Build & Database:**
    ```bash
    go build .
    ./indorea migrate
    ./indorea seeding
    ```

4.  **Jalankan Server:**
    ```bash
    ./indorea serve
    # Gunakan ./indorea help untuk melihat semua perintah.
    ```

---

## Endpoints API

Semua *endpoint* dapat diakses melalui *base path* `/api/`.

| Endpoint | Deskripsi |
| :--- | :--- |
| `/api/province` | Daftar semua Provinsi. |
| `/api/city` | Daftar semua Kota/Kabupaten. |
| `/api/district` | Daftar semua Distrik/Kecamatan. |
| `/api/village` | Daftar semua Desa/Kelurahan. |

### Parameter Kueri (Query Parameters)

| Parameter | Contoh Penggunaan | Deskripsi |
| :--- | :--- | :--- |
| `?code=XXX` | `/api/province?code=32` | Pencarian berdasarkan **Kode** administratif. |
| `?name=XXX` | `/api/city?name=Bandung` | Pencarian berdasarkan **Nama** (pencocokan parsial). |
| `?size=N` | `/api/province?size=10` | Mengatur jumlah maksimum hasil per halaman. |

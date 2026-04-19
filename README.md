# 🚀 Secure Mobile Presence System (Distributed Task Queue)

Sistem presensi mobile berbasis lokasi (Geofencing) yang menggunakan arsitektur **Distributed Task Queue**. Proyek ini mendemonstrasikan bagaimana memisahkan beban kerja antara proses utama (absen) dan proses latar belakang (notifikasi/laporan) untuk mencapai skalabilitas tinggi.

## 🌟 Fitur Utama
- **Geofencing (Haversine Formula):** Validasi lokasi presensi secara real-time dengan akurasi meter.
- **Asynchronous Processing:** Menggunakan Redis sebagai Message Broker untuk menangani tugas berat di background.
- **Horizontal Scaling:** Mendukung penggunaan banyak worker (hingga 10+ worker) untuk memproses antrean tugas secara paralel.
- **Persistence Storage:** Data presensi dan status tugas disimpan dengan aman di PostgreSQL.
- **Containerized Architecture:** Seluruh layanan (API, Redis, Worker, DB) terisolasi menggunakan Docker.

## 🛠️ Tech Stack
- **Backend API:** Go (Golang) dengan Gin Framework.
- **Background Worker:** Python dengan Psycopg2 & Redis-py.
- **Message Broker:** Redis.
- **Database:** PostgreSQL.
- **Orchestration:** Docker & Docker Compose.

## 🏗️ Arsitektur Sistem

Sistem ini membagi tanggung jawab menjadi beberapa komponen:
1. **API Gateway (Go):** Menerima request dari aplikasi mobile, menghitung jarak Haversine, menyimpan data ke DB, dan mengirimkan instruksi ke Redis.
2. **Redis:** Bertindak sebagai jalur pengiriman pesan (Queue) antara Go dan Python.
3. **Python Workers:** Mengambil tugas dari Redis dan menjalankan tugas asinkron (seperti simulasi kirim notifikasi).



## 🚀 Cara Menjalankan

### Prerequisites
- Docker & Docker Compose terinstal di mesin Anda.

### Langkah Instalasi
1. Clone repositori ini:
   ```bash
   git clone [https://github.com/username/mini-celery.git](https://github.com/username/mini-celery.git)
   cd mini-celery

📊 Monitoring
Anda dapat melihat status sinkronisasi antara data presensi dan hasil kerja worker melalui query SQL berikut:

SQL
SELECT p.user_id, p.status, p.distance, t.status as task_stat, t.result
FROM presences p
LEFT JOIN tasks t ON t.payload LIKE '%' || p.id::text || '%'
ORDER BY p.check_in DESC;
📝 Detail Akademik
Proyek ini dikembangkan sebagai bagian dari pembelajaran mandiri mengenai Sistem Terdistribusi dan Backend Development pada Semester 4, Jurusan Teknik Informatika.

Developed with ❤️ by Farrell
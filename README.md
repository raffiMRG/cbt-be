# cbt-be

Backend awal untuk aplikasi CBT Android Proctoring. Implementasi saat ini memakai Go standard library dan store in-memory agar endpoint MVP bisa dicoba sebelum integrasi MySQL.

## Menjalankan

```bash
go run ./cmd/server
```

Server berjalan di `http://localhost:8080`.

Backend membaca konfigurasi dari `.env`. Untuk memakai MySQL:

```env
CBT_DATABASE_DRIVER=mysql
CBT_DATABASE_DSN=cbt_user:cbt_password@tcp(localhost:3307)/cbt?parseTime=true
```

Untuk mode dev tanpa database, set:

```env
CBT_DATABASE_DRIVER=memory
```

## Akun Seed

- Admin: `admin` / `admin123`
- Guru: `guru` / `guru123`
- Siswa: `siswa` / `siswa123`
- Kepala sekolah: `kepsek` / `kepsek123`

## Endpoint Awal

- `GET /api/health`
- `POST /api/auth/login`
- `GET /api/auth/me`
- `GET /api/roles`
- `GET /api/subjects`
- `GET /api/teachers`
- `GET /api/classes`
- `GET /api/students`
- `GET /api/questions`
- `POST /api/questions`
- `PUT /api/questions/{id}`
- `DELETE /api/questions/{id}`
- `POST /api/questions/import`
- `GET /api/exams`
- `POST /api/exams`
- `PUT /api/exams/{id}`
- `DELETE /api/exams/{id}`
- `GET /api/monitoring/sessions`
- `GET /api/monitoring/violations`

Selain `health`, `roles`, dan `login`, endpoint membutuhkan header:

```http
Authorization: Bearer <token>
```

## Catatan

- Role hanya `admin`, `guru`, `siswa`, dan `kepala_sekolah`.
- Password seed sudah disimpan sebagai hash. Ganti credential seed sebelum production.
- Repository backend memakai interface, dengan implementasi `memory` dan `mysql` berbasis `database/sql` driver.
- Bank soal dan jadwal ujian sudah tersimpan ke MySQL. Endpoint import MVP menerima payload JSON berisi daftar soal; parser file `.xlsx` binary belum ditambahkan.
- Fungsi pengawas dilakukan oleh guru yang ditugaskan pada ujian melalui relasi `exam_proctors`.
- Android belum dibuat sesuai arahan saat ini.

## Proctoring Dasar

Endpoint siswa (sesi harus aktif dan milik token siswa):

- `POST /api/sessions/{id}/violations` dengan JSON `{"type":"focus_lost","message":"Fokus aplikasi hilang"}`.
- `POST /api/sessions/{id}/snapshots` sebagai `multipart/form-data` dengan field file `snapshot`.

Tipe event yang diterima: `app_background`, `app_minimized`, `screen_off`, `focus_lost`, `network_lost`, dan `network_restored`. Snapshot dibatasi oleh `CBT_SNAPSHOT_MAX_MB` (default 5 MB) dan hanya menerima JPEG, PNG, atau WebP.

Endpoint guru pengawas:

- `GET /api/sessions/{id}/violations`
- `GET /api/sessions/{id}/snapshots`
- `GET /api/sessions/{id}/snapshots/{snapshotID}/file`

File disimpan di `CBT_SNAPSHOT_DIR`; database hanya menyimpan metadata. Setiap ujian memiliki `violation_limit` (default 3). Ketika jumlah pelanggaran mencapai batas, sesi dikunci otomatis dan aksi dicatat ke `exam_logs` serta `audit_logs`.

Untuk database yang sudah memiliki volume, jalankan migrasi `migrations/007_proctoring_logs_snapshots.sql` secara manual karena init script Docker hanya berjalan saat volume MySQL pertama kali dibuat.

## Export Nilai

Role `admin`, `guru`, dan `kepala_sekolah` dapat mengunduh laporan melalui:

- `GET /api/reports/exams/{id}/scores.xlsx`
- `GET /api/reports/exams/{id}/scores.pdf`
- `GET /api/reports/classes/{id}/scores.xlsx`
- `GET /api/reports/subjects/{id}/scores.xlsx`
- `GET /api/reports/exports` untuk riwayat export

Workbook berisi sheet `Rekap Nilai`, `Detail Pelanggaran` bila ada, dan `Detail Jawaban` bila ada. Laporan memuat nilai PG, essay, nilai akhir, status KKM, pelanggaran, warning, dan durasi pengerjaan. Guru hanya dapat mengekspor ujian yang dibuat atau diawasi; admin dan kepala sekolah dapat membaca seluruh rekap.

Untuk database dengan volume lama, jalankan `migrations/008_score_exports.sql` secara manual sebelum memakai fitur ini.

## Live Monitoring Layar

Fondasi live monitoring menggunakan MediaProjection Android, WebRTC peer-to-peer, WebSocket signaling, dan Coturn.

Endpoint utama:

- `POST /api/sessions/{id}/stream/token`
- `POST /api/monitoring/sessions/{id}/stream/request`
- `POST /api/monitoring/sessions/{id}/stream/stop`
- `POST /api/monitoring/sessions/{id}/stream/quality`
- `GET /api/monitoring/sessions/{id}/stream`
- `GET /api/monitoring/sessions/{id}/stream/events`
- `GET /api/monitoring/exams/{id}/streams`
- `GET /api/ws?token=<short-lived-token>`

Jalankan migrasi `migrations/009_live_screen_streams.sql` pada database lama. WebSocket menggunakan token scoped berumur lima menit. Media dikirim langsung melalui WebRTC; backend hanya merutekan signaling dan menyimpan metadata/audit.

Profil capture Android:

- `gallery-low`: 320×180, 5 FPS, maksimum 200 Kbps.
- `gallery-alert`: 640×360, 8 FPS, maksimum 450 Kbps.
- `focus`: 1280×720, 15 FPS, maksimum 1 Mbps.
- `degraded`: 320×180, 2 FPS, maksimum 120 Kbps.
- `paused`: capture dihentikan.

Untuk development LAN, sesuaikan `CBT_WS_PUBLIC_URL`, `CBT_TURN_URL`, dan `CBT_API_BASE_URL` dengan IP mesin server. Produksi wajib menggunakan HTTPS/WSS dan secret TURN yang kuat.

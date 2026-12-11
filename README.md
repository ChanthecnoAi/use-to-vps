# use-to-vps

Dashboard untuk memantau VPS dan men-deploy repository GitHub ke server sendiri
(mirip Vercel versi sederhana): hubungkan GitHub, pilih repo, klik Deploy.

Cara kerja deploy: server mengambil kode repo dengan token GitHub App (hanya
izin baca), membangun image dari `Dockerfile` di root repo, lalu menjalankannya
sebagai container Docker di `127.0.0.1:<port-host>`. Push ke branch yang
terhubung bisa men-deploy otomatis lewat webhook.

## Prasyarat

- Go (versi sesuai `go.mod`) dan Node.js + npm
- Git
- Docker (hanya jika fitur deploy diaktifkan)
- Sebuah GitHub App (lihat bagian bawah)

## Instalasi

```bash
git clone https://github.com/ChanthecnoAi/use-to-vps.git
cd use-to-vps

# 1. Build frontend (wajib; hasilnya ditanam ke binary Go)
cd public && npm ci && npm run build && cd ..

# 2. Konfigurasi
cp .env.example .env
chmod 600 .env
# isi .env, terutama ADMIN_TOKEN (openssl rand -hex 32) dan data GitHub App

# 3. Jalankan
go run main.go
```

Buka `http://127.0.0.1:8080`, masuk dengan `ADMIN_TOKEN`, lalu klik **Connect GitHub**.

Untuk build binary: `go build -o use-to-vps .` lalu jalankan dari folder yang berisi `.env`.

## Mengakses dari internet

Server hanya mendengarkan di `127.0.0.1`. Untuk akses dari luar, pasang
reverse proxy dengan HTTPS, misalnya Caddy (sertifikat otomatis):

```
dashboard.contoh.com {
    reverse_proxy 127.0.0.1:8080
}

app.contoh.com {
    reverse_proxy 127.0.0.1:20000   # port host project, tampil di dashboard
}
```

Gunakan `https://` di `APP_BASE_URL` agar cookie login ditandai `Secure`.
Jangan ubah `LISTEN_ADDR` ke `0.0.0.0` tanpa HTTPS di depannya.

## Membuat GitHub App

Di GitHub: Settings → Developer settings → GitHub Apps → New GitHub App.

- **Setup URL**: `<APP_BASE_URL>/api/github/callback`, centang *Redirect on update*
- **Permissions → Repository**: `Contents: Read-only` dan `Metadata: Read-only`
- **Webhook** (opsional, untuk auto-deploy): aktifkan, URL
  `<APP_BASE_URL>/api/github/webhook`, isi *Webhook secret* (sama dengan
  `GITHUB_WEBHOOK_SECRET`), lalu di *Subscribe to events* centang **Push**
- Buat private key (.pem), simpan di luar repo, `chmod 600`, isi `GITHUB_PRIVATE_KEY_PATH`
- Install App ke akun/organisasi Anda dari dashboard (**Connect GitHub**)

## Cara deploy

1. **Create Project** → beri nama.
2. Klik ikon link → pilih repository dan isi **port aplikasi di container**
   (port yang didengarkan aplikasi Anda, default 3000).
3. Klik ikon roket. Status: Queued → Building → Running. Ikon dokumen menampilkan log.

Syarat repo: ada `Dockerfile` di root. Aplikasi harus mendengarkan di
`0.0.0.0:<port container>` (bukan `127.0.0.1` di dalam container).
Satu deploy aktif per project. Jika container baru gagal jalan, versi
sebelumnya dijalankan kembali (rollback). Docker membatasi RAM/CPU container
(`DEPLOY_MEMORY`, `DEPLOY_CPUS`).

## Keamanan deploy

Deploy menjalankan **kode dari repo Anda dengan Docker di server ini**.

- Fitur ini nonaktif secara default. Aktifkan dengan `DEPLOY_ENABLED=true`
  hanya untuk repo yang Anda percaya.
- User yang menjalankan aplikasi perlu akses ke Docker. Anggota grup `docker`
  setara root di server; jalankan aplikasi dengan user khusus, bukan root.
- Lindungi `ADMIN_TOKEN`, file `.pem`, dan folder `data/` (berisi state).
- Batas percobaan login dihitung per alamat koneksi; di belakang reverse proxy
  semua klien terlihat sebagai satu alamat.
- Container belum diberi environment variable/secret per project; fitur itu belum ada.

## Data

Folder `DATA_DIR` (default `data/`) menyimpan `state.json` (project dan
koneksi GitHub), log deploy terakhir tiap project, dan folder build
sementara. Cadangkan `state.json` untuk memindahkan dashboard ke server lain.

## Jalankan sebagai service (systemd)

Contoh `/etc/systemd/system/use-to-vps.service` (sesuaikan path dan user):

```ini
[Unit]
Description=use-to-vps
After=network-online.target docker.service

[Service]
User=usetovps
WorkingDirectory=/opt/use-to-vps
EnvironmentFile=/opt/use-to-vps/.env
ExecStart=/opt/use-to-vps/use-to-vps
Restart=on-failure

[Install]
WantedBy=multi-user.target
```

Atur `OPEN_BROWSER=false` di `.env`. Perintah: `systemctl status|restart use-to-vps`,
`journalctl -u use-to-vps -f`.

## Pengembangan

```bash
cd public && npm run lint && npm run build   # frontend
go vet ./... && go test ./...                # backend
```

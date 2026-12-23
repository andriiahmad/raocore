# Rao Core

Dashboard server rumahan (Debian 13) dengan maskot piksel bernama Rao yang berkeliaran di atas kartu.

- Status server: CPU, RAM, disk dan SMART, jaringan, proses, service.
- Terminal web lewat SSH lokal.
- File: jelajah, unggah, unduh, pratinjau, dan mode admin (`sudo`, 10 menit).

## Susunan

```
app/       tampilan (React + Vite)
backend/   satu daemon Go `raocore`: pengumpul (root) dan terminal (tanpa hak) sebagai proses anak
skrip/     pembuat sprite maskot dari gambar pixel art
```

## Pasang

Butuh Go 1.24, Node 20+, Caddy, `smartmontools`, dan `openssh-server`.

```sh
# 1. Salin ke /opt/rao-core, lalu siapkan user layanan dan konfigurasi
useradd --system --home-dir /var/lib/shirao-terminal --no-create-home --shell /usr/sbin/nologin shirao-term
install -d -m 750 -o root -g shirao-term /etc/shirao-terminal
echo NAMA_AKUN > /etc/shirao-terminal/pengguna          # akun yang boleh masuk; root selalu ditolak
awk '{print "127.0.0.1", $1, $2}' /etc/ssh/ssh_host_ed25519_key.pub > /etc/shirao-terminal/known_hosts
chgrp shirao-term /etc/shirao-terminal/*; chmod 640 /etc/shirao-terminal/*
mkdir -p /opt/rao-core/{web,data}

# 2. Backend dan tampilan (lalu: systemctl status raocore)
make -C backend pasang
cd app && npm ci && npm run build

# 3. Caddy: sesuaikan backend/deploy/Caddyfile.contoh
```

## Gambar maskot

Sprite Rao ada di `app/public/rao/`. Karakternya OC milik pemilik repo ini,
**bukan untuk dipakai ulang atau disebarkan tanpa izin**. Untuk karakter lain, ganti isi folder itu
(skrip di `skrip/` membuat sprite dari pixel art berlatar polos, 1 piksel seni = 8x8).

## Keamanan

- Terminal dan File wajib login dengan akun Linux, hanya lewat HTTPS, dengan batas percobaan dan catatan audit.
- Halaman status di port 8765 **tanpa login**. Buka hanya untuk jaringan lokal.
- Jangan diekspos ke internet.

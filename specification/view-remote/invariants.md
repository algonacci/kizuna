# Invariants: Kizuna buka halaman remote

Status: **dikonfirmasi owner** (1 Des 2026). Aturan bertanda (R*n*)
mengikuti keputusan nomor *n* di `requirements.md`.

| ID | Aturan | Cek |
|---|---|---|
| KIZ-VR-001 | Yang dibuka hanya alamat `http` atau `https` dengan host dan path repo yang sesuai dengan aturan URL di `requirements.md`. Input lain tidak membuka apa pun. | unit: tabel URL, termasuk subgroup, port, alias SSH, path lokal, path Windows, dan protokol lain |
| KIZ-VR-002 | Username, password, token, query, dan fragment dari URL remote tidak pernah ikut ke browser, tooltip, atau pesan error. | unit: URL berisi semuanya, termasuk saat browser gagal dibuka |
| KIZ-VR-003 | Alamat selalu berasal dari repo dan remote yang dipilih saat diklik, tanpa beralih ke remote lain. Setelah repo atau remote diganti, nama dan tooltip ikut berubah. (R2, R3) | unit: beberapa remote, lalu ganti remote dan repo |
| KIZ-VR-004 | Satu aktivasi membuka browser paling banyak sekali, tanpa menjalankan Git atau mengubah status busy. Kegagalan tampil sebagai error. Menu tidak berjalan saat dialog terbuka. | unit: tombol, menu, dan palette saat idle, busy, dialog terbuka, dan gagal |
| KIZ-VR-005 | Kedua tombol dan aksi palette hanya ada kalau alamat web ada. Di 760×520, teks tombol dan Copy path terlihat tanpa bertumpuk atau keluar dari jendela. (R1) | `ui.Tester` di 1280×800 dan 760×520; snapshot terang/gelap |

Test otomatis tidak membuka browser. Membuka browser sungguhan dicek lewat smoke
test native di tiap OS; OS yang belum diuji ditulis `NOT VERIFIED`.

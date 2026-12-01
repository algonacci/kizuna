# Invariants: Kizuna aksi cepat dan micro-interaction

Status: **dikonfirmasi owner** (1 Des 2026). Aturan bertanda (K*n*) mengikuti
keputusan nomor *n* di `requirements.md`.

| ID | Aturan | Cek |
|---|---|---|
| KIZ-QA-001 | Saat repo terbuka, Add dan Clone terlihat dengan teks tanpa membuka menu, dan masing-masing membuka dialognya dengan satu klik. Keduanya memakai guard yang sama dengan dropdown, menu, dan palette. (K1) | `ui.Tester` di 1280×800 dan 760×520; unit saat busy dan saat dialog terbuka |
| KIZ-QA-002 | Di 760×520, Add, Clone, Copy path, dan kartu sesudah commit tidak bertumpuk atau keluar dari jendela. Lebar sidebar sama seperti sebelum perubahan ini. | `ui.Tester` (posisi elemen) dan snapshot terang/gelap; smoke test native untuk area tombol jendela tiap OS |
| KIZ-QA-003 | "Copied" hanya tampil setelah clipboard berhasil ditulis, dan hanya untuk path yang benar-benar disalin. | unit: copy berhasil, copy gagal, dan pindah worktree |
| KIZ-QA-004 | Tombol, Primary+Enter, menu, dan palette memakai satu pemeriksaan commit: form commit terlihat, tidak ada dialog atau dropdown, tidak busy, worktree bisa di-commit, pesan tidak kosong, dan minimal satu file terpilih. Palette ditutup sebelum pemeriksaan ini. (K3) | unit: tabel semua syarat untuk setiap jalur |
| KIZ-QA-005 | Satu kali tekan menghasilkan paling banyak satu commit, termasuk saat tombol ditahan, ditekan berulang, atau terdaftar di menu native dan view. Primary+Enter tidak menambah baris di Description. | unit dengan Git yang ditahan; `ui.Tester`; smoke test native |
| KIZ-QA-006 | Commit memakai worktree, pesan, dan file terpilih pada saat aksi dimulai. Kalau commit gagal, pesan tidak dihapus. | integration dengan Git sungguhan, termasuk hook yang menolak |
| KIZ-QA-007 | Commit tidak pernah menjalankan fetch, pull, atau push. Push hanya berjalan setelah owner memilih aksi Push atau Publish. (K4) | integration: ref di remote lokal tidak berubah sesudah commit |
| KIZ-QA-008 | Kartu hanya muncul setelah commit dan muat ulang sama-sama berhasil. Aksinya selalu sama dengan `remoteState` terbaru, sehingga kartu dan toolbar tidak pernah berbeda. (K4) | unit: tabel ahead, behind, tanpa upstream, tanpa remote, detached, dan refresh gagal |
| KIZ-QA-009 | Kartu terikat ke satu repo dan worktree. Setelah salah satunya diganti, kartu hilang dan hasil yang terlambat tidak memunculkannya lagi. | unit: hasil tertunda, lalu ganti worktree dan repo |
| KIZ-QA-010 | Tanda sukses hanya tampil setelah aksinya berhasil. Error, pembatalan, dan timeout tidak pernah menampilkan "Copied", "Committed", "Fetched", "Pulled", atau "Pushed". | unit dan integration: setiap aksi dalam kondisi gagal |
| KIZ-QA-011 | Animasi tidak menunda aksi atau input. Dengan *reduce motion*, tidak ada gerakan posisi, ukuran, skala, atau putaran, dan teks status tetap tampil. | `ui.Tester` dengan `ReduceMotion`: tidak ada elemen `Spinner` dan tidak ada `Loop` (keduanya tetap berputar di v0.10.0); unit: aksi dimulai tanpa memajukan waktu |
| KIZ-QA-012 | Setelah transisi selesai dan tidak ada aksi berjalan, Kizuna tidak terus meminta frame baru. Tanda sukses sementara hilang tepat waktu tanpa perlu menggerakkan mouse. | `ui.Tester`: majukan waktu lalu cek frame; smoke test native |

Semua test dijalankan di macOS, Linux, dan Windows sungguhan. OS yang belum
diuji ditulis `NOT VERIFIED`; kompilasi silang bukan bukti. Test commit dan push
hanya memakai repo dan remote lokal sementara.

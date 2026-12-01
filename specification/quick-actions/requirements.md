# Kizuna: aksi cepat dan micro-interaction

Status: **dikonfirmasi owner** (1 Des 2026, "gassss lanjut" atas rekomendasi
K1–K5).

Spec ini menambah `specification/requirements.md` (tahap 1), yang tetap
berlaku. Bagian yang bergantung pada keputusan K*n* ditandai (K*n*).

## Tujuan
Permintaan owner:

- "bagian add dan clone nya lebih keliatan dari awal jangan masuk dulu"
- "copy path nya juga mau button"
- "micro interaction nya dibanyakin"
- "abis nulis commit message itu bisa command enter buat commit, ekuivalen di
  windows nya juga, terus muncul push origin nya"

Alur tulis pesan, commit, lalu push bisa selesai tanpa mencari tombol. Setiap
aksi langsung memberi tanda bahwa aksinya diterima, sedang jalan, berhasil,
atau gagal.

## Di luar scope
- Push otomatis, force push, dan pull otomatis sebelum push.
- Amend, Undo commit, Discard, dan hal lain di tahap 2.
- Mengubah cara Git memilih file, commit, atau push.
- Library UI baru, warna merek, dan logo. MyGo sudah v0.10.0 (`f9948b4`);
  spec ini hanya memakai API v0.10.0.
- Header/title bar dan posisi tombol jendela. Itu diatur spec bersama
  `go-mygo-starter/specification/title-bar-*.md`, yang berlaku untuk semua app.
- Suara, confetti, serta animasi hiasan yang tidak menunjukkan status.
- Mengubah shortcut yang sudah ada, dan mengubah app lain.

## Kondisi sekarang
Dari source `f9948b4` (MyGo v0.10.0) dan render headless, bukan dari jendela
asli.

| Bagian | Sekarang |
|---|---|
| Add dan Clone | Di dropdown repo, menu native, dan palette. Halaman awal punya tombolnya, tapi Kizuna membuka repo terakhir saat start |
| Copy path | Di status bar hanya ikon 20 px tanpa teks. Juga ada di dropdown worktree, detail Worktrees, menu, dan palette |
| Commit | Tidak punya shortcut. `commitSelected` tidak mengecek apa pun selain busy, tetapi `commitFiles` (`changes.go`) menolak summary kosong ("Enter a commit summary") dan pilihan file kosong ("Select at least one changed file"). Fokus tidak berpindah dan tombol hanya dinonaktifkan; belum ada satu pemeriksaan yang dipakai bersama oleh UI, menu, dan palette |
| Push | Di toolbar atas. Kalau branch tertinggal, toolbar menampilkan Pull |
| Animasi | Beberapa tombol punya fade warna 120 ms saat hover |

## Aktor dan alur
Owner memakai Kizuna di macOS, Linux, dan Windows. Primary = Cmd di macOS,
Ctrl di Linux/Windows.

1. **Add dan Clone di toolbar (K1).** Saat repo terbuka, tombol **Add** dan
   **Clone** (ikon dan teks) selalu tampil di kanan toolbar, di sebelah tombol
   tema. Sekali klik langsung membuka dialognya. Di jendela 760×520 keduanya
   tetap tampil dengan teks. Tab sidebar tidak menyempit, dan tulisan lain di
   toolbar boleh dipotong dengan elipsis. Di halaman awal, dua tombol besarnya
   tetap ada dan tombol di toolbar tidak ditampilkan. Dropdown, menu, dan
   palette tetap punya kedua aksi ini.
2. **Tombol Copy path (K2).** Ikon di status bar diganti tombol dengan ikon dan
   teks **Copy path**. Halaman "No local changes" juga punya tombol ini di
   baris path. Yang disalin adalah path worktree aktif.
3. **Primary+Enter untuk commit (K3).** Berlaku saat tab Changes dan sidebar
   terlihat tanpa dialog atau dropdown terbuka, termasuk ketika kursor ada di
   Summary atau Description. Tombol Commit menampilkan petunjuk `⌘↵` atau
   `Ctrl+Enter`. Aksi ini juga ada di palette dan daftar shortcut. Enter biasa
   di Summary dan Description tidak berubah.
   - Kalau pesan kosong: tampil "Write a summary first" dan fokus pindah ke
     Summary.
   - Kalau tidak ada file terpilih: tampil "Check at least one file".
4. **Kartu sesudah commit (K4).** Setelah commit dari Kizuna berhasil dan repo
   selesai dimuat ulang, kartu muncul di atas form commit. Isinya "Committed",
   judul commit, dan satu tombol dengan aksi yang sama seperti toolbar:

   | Kondisi | Tombol di kartu |
   |---|---|
   | Ada commit yang belum di-push | **Push origin**, dengan petunjuk shortcut Push |
   | Branch belum punya upstream | **Publish branch**, dengan petunjuk shortcut Push |
   | Branch tertinggal dari remote | **Pull origin**, dengan jumlah commit yang tertinggal. Setelah Pull, tombol mengikuti kondisi terbaru |
   | Tidak ada remote, atau detached HEAD | Tanpa tombol |

   Nama "origin" mengikuti remote yang dipilih. Kartu tidak mengambil fokus dan
   tidak menjalankan push sendiri. Kartu hilang kalau ditutup, kalau tidak ada
   lagi commit yang perlu di-push, atau kalau repo/worktree diganti. Commit
   berikutnya mengganti isinya. Kalau Push gagal, kartu tetap ada. Kartu tanpa
   tombol hilang kalau ditutup, kalau repo/worktree diganti, atau saat pesan
   commit berikutnya mulai ditulis.

## Micro-interaction (K5)
Setiap gerakan punya arti dan tidak menunda aksinya. Durasinya 100–200 ms,
kecuali spinner dan waktu tampil tanda sukses.

| Saat | Yang terlihat |
|---|---|
| Tombol buatan Kizuna ditekan | Mengecil sedikit (sekitar 0,97) selama ditekan, lalu kembali |
| Hover dan pilihan di baris, tab, dan menu | Warna berubah halus, tidak mendadak |
| Copy path, Copy SHA, atau copy lain berhasil | Tombol Copy path yang diklik berubah jadi centang dan "Copied" selama 1,5 detik, dengan lebar tetap. Copy dari menu atau palette memakai pesan di status bar |
| Commit berjalan | Tombol berisi spinner dan "Committing…" |
| Commit berhasil | File yang sudah di-commit keluar dari daftar secara halus, lalu kartu muncul dengan fade dan geser pendek |
| Fetch, Pull, atau Push berjalan | Ikon toolbar jadi spinner dengan teks "Fetching…", "Pulling…", atau "Pushing…". Tombol di kartu juga, kalau aksinya sama |
| Fetch, Pull, atau Push berhasil | Toolbar menampilkan centang dan "Fetched", "Pulled", atau "Pushed" selama 1,5 detik, lalu kembali ke kondisi terbaru |
| Ada commit yang siap di-push | Ikon Push di toolbar memakai warna aksen, tanpa berkedip |
| Jumlah di tab Changes/Worktrees berubah | Angkanya berganti halus |
| Commit tidak bisa dijalankan atau aksi gagal | Pesan error langsung tampil, tanpa tanda sukses dan tanpa efek goyang |

Kalau OS meminta *reduce motion*, semua gerakan posisi, ukuran, dan skala mati.
Spinner diganti ikon diam, dan teks statusnya tetap tampil. Di MyGo v0.10.0,
`Animate`/`Transition`/`Timeline` langsung ke target saat `ReduceMotion`,
tetapi `ui.Spinner` (digambar ulang tiap 75 ms) dan `Loop` tetap berputar. Jadi
Kizuna sendiri membaca `c.Preferences().ReduceMotion` dan tidak membuat
`Spinner` atau memanggil `Loop` selama preferensi itu aktif. Saat tidak ada aksi
atau transisi, tidak ada animasi yang terus berjalan.

## Contoh konkret
| Situasi | Hasil yang diharapkan |
|---|---|
| Kizuna dibuka dan memuat repo terakhir | Add dan Clone langsung terlihat tanpa membuka dropdown |
| Jendela 760×520 | Add, Clone, dan Copy path terlihat dengan teks; tidak ada elemen bertumpuk |
| Pesan terisi, 2 file dicentang, kursor di Description, tekan Cmd+Enter | Satu commit berisi 2 file itu; tidak ada baris baru di Description |
| Hal yang sama di Windows atau Linux | Ctrl+Enter memberi hasil yang sama |
| Primary+Enter ditekan berulang atau ditahan | Tetap satu commit |
| Primary+Enter saat dialog Clone, palette, atau dropdown terbuka | Tidak ada commit |
| Primary+Enter saat tab History aktif atau sidebar disembunyikan | Tidak ada commit |
| Pesan hanya berisi spasi | Tidak ada commit; fokus pindah ke Summary |
| Commit ditolak hook | Error tampil, pesan commit tetap ada, dan kartu tidak muncul |
| Commit berhasil, 1 commit di depan `origin` | Kartu menampilkan "Push origin"; belum ada yang di-push |
| Commit berhasil, 1 di depan dan 2 di belakang | Kartu menampilkan "Pull origin" dengan "2 commits behind" |
| Commit berhasil, branch sudah 1 di depan dan 2 di belakang, Pull gagal karena histori bercabang | Error Git tampil dan kartu tetap ada; tidak ada merge atau force |
| Push berhasil | Toolbar menampilkan "Pushed", lalu kartu hilang |
| Push gagal karena jaringan | Error tampil, "Pushed" tidak muncul, dan kartu tetap ada |
| Commit berhasil, tetapi repo gagal dimuat ulang | Status menjelaskan bahwa commit berhasil dan refresh gagal; kartu tidak muncul dan daftar file tidak dianimasikan |
| Pindah worktree sesudah commit | Kartu worktree lama hilang dan tidak bisa mendorong worktree baru |
| Clipboard gagal ditulis | Error tampil; "Copied" tidak muncul |
| Klik Copy path, lalu pindah worktree dalam 1,5 detik | Tanda "Copied" hilang, karena path worktree baru belum disalin |

## Aturan
KIZ-QA-001 sampai KIZ-QA-012 di `invariants.md`. KIZ-GHD-001 sampai
KIZ-GHD-006, NAV-001 sampai NAV-007, dan (setelah dikonfirmasi) aturan
title bar di `go-mygo-starter/specification/` tetap berlaku.

## Keputusan
Diputuskan owner 1 Des 2026: semua rekomendasi di bawah dipakai.

1. **Apa arti "dari awal, jangan masuk dulu"?** *Rekomendasi:* Add dan Clone
   selalu ada di toolbar, dan Kizuna tetap membuka repo terakhir. Pilihan
   lain: setiap start berhenti dulu di halaman awal berisi Add, Clone, dan repo
   terakhir. Kekurangannya, ada satu klik tambahan setiap kali app dibuka.
2. **Di mana tombol Copy path?** *Rekomendasi:* di status bar dekat path-nya dan
   di halaman "No local changes". Toolbar tidak ditambah lagi supaya tetap muat
   di jendela kecil.
3. **Kapan Primary+Enter berlaku?** *Rekomendasi:* di mana pun fokusnya selama
   form commit terlihat. Pilihan lain: hanya saat kursor ada di Summary atau
   Description, jadi tidak bisa dipakai setelah mencentang file.
4. **Push langsung jalan atau cuma muncul tombolnya?** *Rekomendasi:* tombol
   muncul dan owner yang menekannya. Commit masih bisa diperbaiki secara lokal,
   sedangkan push langsung terlihat oleh orang lain. Kalau branch tertinggal,
   kartu menampilkan Pull dulu, sama seperti toolbar.
5. **Seramai apa micro-interaction-nya?** *Rekomendasi:* semua yang ada di tabel,
   tanpa suara atau confetti. Banyak umpan balik, tapi tetap nyaman untuk app
   yang dipakai berkali-kali sehari.

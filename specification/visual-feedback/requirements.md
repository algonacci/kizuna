# Kizuna: warna, hierarki, dan feedback

Status: **dikonfirmasi owner** (1 Des 2026, "Gas, kerjain semua").

Spec ini menambah `specification/requirements.md` dan
`specification/quick-actions/`. Keduanya tetap berlaku, kecuali bagian yang
tertulis di "Perubahan terhadap spec lama". Bagian yang bergantung pada
keputusan V*n* ditandai (V*n*).

## Tujuan
Permintaan owner:

- "pengen lebih banyakin lagi sih micro interaction nya"
- "kek auto fetch after clone"
- "dynamic test" (dibaca sebagai **dynamic text**: teks mengikuti kondisi, V4)
- "push origin, yg beda warna gitu"
- "UI/UX nya, coloring, hierarki nya, dimantepin lagi"

Sekali lihat, owner tahu apa langkah berikutnya: commit, push, pull, atau tidak
ada. Warna selalu punya arti, dan teks menyebut kondisi yang sebenarnya.

## Di luar scope
- Push atau pull otomatis, fetch berkala di background, force push, dan semua
  hal di tahap 2 (Discard, Undo commit, dan lainnya).
- Mengubah logo, gradient merek, font, tata letak tiga bagian toolbar, lebar
  sidebar, tinggi header, shortcut, dan posisi tombol jendela.
- Library UI, font, atau set ikon baru. Pilihan tema atau warna oleh user.
- Suara, confetti, glow, kedipan, dan animasi hiasan.
- Membatalkan clone yang sedang jalan.
- "Open in Tomori" sebagai tab baru. Itu diatur di
  `tomori/specification/single-window/`.

## Kondisi sekarang
Dari source `e921922`, render headless 1280×800 dan 760×520 (terang dan gelap),
dan hitungan kontras WCAG. Belum dilihat di jendela asli.

| Bagian | Sekarang |
|---|---|
| Push, Pull, Fetch | Bentuknya sama. Push hanya beda warna ikon 16 px; Pull sama dengan Fetch |
| Tombol Commit yang nonaktif | Biru pudar, masih tampak seperti aksi utama walaupun tidak ada perubahan |
| Teks jumlah | "1 commits to push" dan "1 commits behind" |
| Sesudah clone | "Never fetched", karena `git clone` tidak membuat `FETCH_HEAD` |
| Clone berjalan | Tombol di dialog nonaktif dan tulisannya tetap "Clone and open"; tanpa progress |
| Kontras teks kecil (minimal 4,5) | `faint` 3,56 (terang) dan 3,82 (gelap); hijau 3,75, amber 4,03, dan merah di baris diff 4,43 (terang) |

## Arah visual
```text
Produk: Git client harian; harus cepat terbaca dan aman dipakai berulang
Kesan: tenang, tegas, presisi
Kepadatan: aplikasi (padat), sama seperti sekarang
Warna: palet Kizuna yang ada, dengan satu arti per warna aksi
Gerak: hanya untuk perubahan status, 100–200 ms
Dihindari: glow, semua hal jadi kartu, banyak tombol solid bersaing
Dipertahankan: "push origin, yg beda warna gitu"
```

### Arti warna (V1)
| Warna | Arti sebagai aksi |
|---|---|
| Biru (accent) | Commit, aksi utama di dialog dan halaman awal, pilihan, dan fokus |
| **Hijau** | Push dan Publish: commit siap dikirim |
| **Amber** | Pull: ada commit yang perlu diambil dulu |
| Netral | Fetch, tanpa remote, dan aksi nonaktif |
| Merah | Error dan Remove |

Status file dan diff tetap memakai warna yang sekarang. Setiap warna aksi selalu
disertai ikon dan teks, jadi artinya tidak bergantung pada warna saja.

### Hierarki (V2)
1. **Bagian remote di toolbar.** Push dan Publish hijau solid; Pull amber solid;
   Fetch netral. Hover dan tekan memakai turunan warna yang sama.
2. **Saat kartu "Committed" punya tombol aksi,** tombol di kartu memakai warna
   solid, dan toolbar berubah jadi tint warna yang sama. Di antara keduanya
   hanya ada satu yang solid.
3. **Selama aksi berjalan,** tombolnya tetap memakai warna aksi dan menampilkan
   spinner. **Sesudah berhasil,** latarnya netral dengan centang hijau selama
   1,5 detik, lalu mengikuti kondisi terbaru. **Kalau gagal,** latarnya kembali
   ke kondisi terbaru.
4. **Tombol Commit** biru hanya kalau commit bisa dijalankan. Selain itu
   latarnya netral dan teksnya tetap terbaca.
5. **Label kecil** lebih redup daripada nilainya, dan path paling redup. Semua
   tetap lolos kontras. Nilai dan judul memakai teks utama.
6. **Status bar** merah untuk error. Saat proses berjalan, titiknya biru dan
   teksnya memakai warna sekunder, supaya tidak bersaing dengan tombol.

### Nilai warna
| Peran | Gelap | Terang |
|---|---|---|
| Latar Push / teksnya | `#94d4ac` / `#0b2417` | `#146c43` / `#ffffff` |
| Latar Pull / teksnya | `#e9bd7c` / `#2b1c05` | `#8a5200` / `#ffffff` |
| `faint` | `#8590a6` | `#5f687a` |
| `green`, `amber`, `red` untuk teks | tetap | `#146c43`, `#8a5200`, `#b8263b` |

Pasangan di tabel ini sudah dihitung minimal 4,8 di latar utamanya (`panel` dan
`surface`). Di latar hover terang (`raised`), `faint` hanya 4,43, jadi teks
redup di baris yang di-hover memakai `muted`. Nilai hover, tekan, dan tint
dihitung saat implementasi dan harus lolos KIZ-VF-002.

## Fetch otomatis (V3)
1. Sesudah clone berhasil dan repo terbuka, Kizuna menjalankan **satu** fetch ke
   remote yang dipilih. Toolbar berubah dari "Fetching…" jadi "Fetched", lalu
   menampilkan waktu fetch.
2. Hal yang sama terjadi saat repo **dibuka atau diganti**, kalau fetch terakhir
   belum ada atau sudah lebih dari 5 menit. Refresh, pindah worktree, dan
   jendela yang kembali fokus tidak memicu fetch.
3. Fetch otomatis tidak mengunci form, daftar file, atau dialog. Kalau owner
   menekan Push, Pull, atau Fetch, fetch otomatis dibatalkan dan ditunggu sampai
   berhenti, baru aksi owner dijalankan. Commit dan perubahan worktree
   juga boleh berjalan tanpa menunggu fetch selesai. Kalau dua proses Git
   berebut lock, error Git tampil seperti biasa; Kizuna tidak menghapus lock.
4. Kalau gagal, toolbar menampilkan "Couldn't fetch · click to retry" di baris
   kecil. Pesan error lengkap ada di tooltip. Kegagalan ini tidak mengganti
   pesan status bar, tidak membuka dialog, dan tidak diulang otomatis. Baris
   gagal hanya tampil kalau aksi toolbar adalah Fetch; untuk Push dan Pull,
   jumlah commit lebih penting, dan error hanya ada di tooltip.
5. Fetch memakai aturan yang sama dengan Fetch manual: kredensial yang sudah
   ada, tanpa prompt di terminal, batas 2 menit. Credential helper atau agent
   SSH milik OS masih bisa menampilkan jendelanya sendiri.
6. Ganti repo, ganti remote, atau keluar dari Kizuna membatalkan fetch otomatis.
   Dialog Quit tidak muncul hanya karena fetch otomatis sedang jalan.

## Teks dinamis (V4)
| Tempat | Teks |
|---|---|
| Tombol Commit, 1 / 3 file terpilih | "Commit 1 file to main" / "Commit 3 files to main". Nama branch dipotong lebih dulu; jumlah file selalu terlihat |
| Tombol Commit, pesan kosong | "Write a summary to commit" |
| Tombol Commit, pesan terisi tetapi tidak ada file terpilih | "Check a file to commit" |
| Tombol Commit, tidak ada perubahan | "Nothing to commit" |
| Baris kecil toolbar | "1 commit to push", "2 commits to push", "1 commit behind", "3 commits behind · 1 ahead" |
| Kartu, 1 / 3 commit belum di-push | "1 commit ready to push" / "3 commits ready to push" di bawah judul commit |
| Pull berhasil | "Pulled 3 commits", memakai jumlah behind yang tampil saat tombol ditekan. Kalau jumlahnya 0: "Pulled" |
| Push berhasil | "Pushed 2 commits", memakai jumlah ahead yang tampil saat tombol ditekan. Publish: "Published" |
| Clone berjalan (V5) | "Connecting…", "Receiving objects 42%", "Resolving deltas 80%", lalu "Opening…" |

Nama tombol toolbar tetap "Push origin", "Pull origin", "Publish branch", dan
"Fetch origin". Nama accessibility (`Label`) dan shortcut tidak berubah.

Tombol Commit yang belum bisa dijalankan **tetap bisa diklik** kalau pesan atau
file belum lengkap. Klik menampilkan alasannya dan memindahkan fokus ke Summary
kalau pesannya kosong, sama seperti Primary+Enter. Tombol benar-benar nonaktif
saat tidak ada perubahan, busy, atau worktree tidak bisa di-commit.

## Micro-interaction tambahan
| Saat | Yang terlihat |
|---|---|
| Bagian remote berganti aksi (misalnya Fetch → Push) | Warna latar berpindah halus; ikon dan teks baru masuk dengan fade pendek |
| Centang jumlah file berubah | Angka di tombol Commit berganti halus, lebar tombol tetap |
| Commit menjadi bisa dijalankan | Tombol berubah halus dari netral ke biru |
| Clone berjalan (V5) | Progress bar tipis dan teks tahap di dialog. Sebelum ada persen, bar tetap kosong |
| Clone berhasil | Dialog menutup seperti biasa, repo terbuka, dan fetch otomatis mulai |
| Clone gagal | Alasan tampil di dialog, URL dan path tetap ada, tombol kembali "Clone and open" |
| Membuka dropdown | Panel masuk dengan fade dan geser pendek; pilihan bisa langsung diklik |
| Tab aktif berganti | Garis bawah dan warna teks berubah halus |
| File atau commit lain dipilih | Judul diff masuk dengan fade pendek; isi diff tampil langsung |
| Semua commit sudah di-push | "Pushed …" tampil dan kartu keluar dengan animasi yang sudah ada |

KIZ-QA-011 dan KIZ-QA-012 berlaku untuk semua baris di atas: tidak ada gerakan
dengan *reduce motion*, dan tidak ada frame terus-menerus saat Kizuna diam.

## Contoh konkret
| Situasi | Hasil yang diharapkan |
|---|---|
| 2 commit di depan `origin` | Bagian remote hijau solid: "Push origin", "2 commits to push" |
| 1 di depan, 3 di belakang | Amber: "Pull origin", "3 commits behind · 1 ahead" |
| Tidak ada commit yang perlu di-push atau di-pull | Netral: "Fetch origin" |
| Commit berhasil, 1 di depan | Tombol di kartu hijau solid, toolbar tint hijau; belum ada yang di-push |
| Kartu itu ditutup | Toolbar kembali hijau solid |
| Push gagal | Error tampil, warna kembali hijau, "Pushed" tidak muncul |
| Clone berhasil | Repo terbuka, "Fetching…", "Fetched", lalu waktu fetch; bukan "Never fetched" |
| Clone berhasil, tetapi internet mati sebelum fetch | Repo tetap bisa dipakai; "Couldn't fetch · click to retry" |
| Clone repo kosong | Repo terbuka tanpa error; fetch boleh berhasil tanpa commit |
| Klik Push selagi fetch otomatis jalan | Fetch berhenti, lalu Push jalan sekali |
| Mengetik pesan atau mencentang file saat fetch otomatis | Teks, kursor, pilihan file, dan diff tidak berubah |
| Pindah ke repo B saat fetch repo A jalan | Hasil A tidak mengubah tampilan B; fetch A dibatalkan |
| Buka repo yang baru di-fetch 2 menit lalu | Tidak ada fetch otomatis |
| Git clone tidak melaporkan persen | Teks tahap tetap tampil, tanpa persen karangan |
| Jendela 760×520 dengan nama branch panjang | Jumlah file tetap terlihat; tidak ada teks bertumpuk |
| Buta warna atau mode abu-abu | Aksi tetap terbaca dari ikon dan teks |

## Perubahan terhadap spec lama
Bagian quick-actions berikut berubah:

1. Ikon Push beraksen menjadi latar penuh hijau.
2. Tanda sukses "Pulled" dan "Pushed" boleh menyebut jumlah commit, dan Publish
   menjadi "Published".
3. Tombol Commit yang pesan atau filenya belum lengkap bisa diklik untuk
   menampilkan alasannya. KIZ-QA-004 tetap menjadi satu-satunya pemeriksaan.

KIZ-QA-007 tidak berubah: commit tidak pernah memicu fetch, pull, atau push.

## Aturan
KIZ-VF-001 sampai KIZ-VF-010 di `invariants.md`.

## Keputusan
Diputuskan owner 1 Des 2026: semua rekomendasi di bawah dipakai.

1. **V1. Warna Push?** *Rekomendasi:* hijau, dengan Pull amber dan Commit tetap
   biru. Ungu dari logo terlalu dekat dengan biru Kizuna di mode gelap.
2. **V2. Seberapa menonjol?** *Rekomendasi:* seluruh bagian toolbar solid,
   supaya langsung terlihat. Saat kartu muncul, toolbar jadi tint. Pilihan lain:
   toolbar selalu tint.
3. **V3. Kapan fetch otomatis?** *Rekomendasi:* sesudah clone dan saat repo
   dibuka kalau fetch terakhir lebih dari 5 menit. Pilihan lain: hanya sesudah
   clone. Membuka repo tanpa fetch lebih hemat jaringan, tetapi jumlah behind
   bisa sudah lama.
4. **V4. Apakah "dynamic test" berarti teks dinamis?** *Rekomendasi:* ya, sesuai
   tabel di atas.
5. **V5. Progress clone?** *Rekomendasi:* ya, memakai persen asli dari
   `git clone --progress`, tanpa angka perkiraan.

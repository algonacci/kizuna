# Kizuna: buka halaman remote di browser

Status: **dikonfirmasi owner** (1 Des 2026, "Setuju, langsung bikin" atas
rekomendasi R1–R3).

Spec ini menambah spec Kizuna yang sudah ada. Bagian yang bergantung pada
keputusan R*n* ditandai (R*n*).

## Tujuan
Permintaan owner: "butuh button untuk view on github/remote nya".

Dari repo yang sedang terbuka, satu klik membuka halaman repo itu di browser.

## Di luar scope
- Login, API GitHub, pull request, dan issue.
- Membuka halaman branch, commit, atau file.
- Logo atau ikon merek. Tombolnya memakai ikon umum.
- Shortcut keyboard baru, menu klik kanan, dan tombol di halaman awal.
- Membaca `~/.ssh/config` atau menjalankan `ssh -G` untuk menerjemahkan alias.
- Mengecek login, akses, atau apakah halamannya ada. Itu urusan browser.
- Mengubah remote, config Git, atau alur Fetch, Pull, dan Push.

## Aktor dan alur
1. **Tombol (R1).** Tombol dengan ikon dan teks ada di dua tempat:
   - status bar, di sebelah Copy path, di semua tab;
   - halaman "No local changes", sebagai baris sendiri.

   Aksi yang sama ada di menu Repository dan palette.
2. **Tujuan (R2).** Yang dibuka adalah halaman utama repo dari remote yang
   sedang dipilih untuk Fetch, Pull, dan Push. Tidak pindah diam-diam ke remote
   lain kalau URL-nya tidak bisa dibuka.
3. **Nama (R3).** "View on GitHub" untuk `github.com`, "View on GitLab" untuk
   `gitlab.com`, "View on Bitbucket" untuk `bitbucket.org`, dan "View on remote"
   untuk host lain. Tooltip menampilkan alamat yang akan dibuka. Menu Repository
   dan palette memakai "View on remote".
4. **Tanpa halaman web.** Kalau tidak ada remote atau URL-nya tidak bisa diubah
   jadi alamat web, kedua tombol tidak tampil, aksinya tidak ada di palette, dan
   menu Repository tidak melakukan apa-apa.
5. Tombol tetap bisa dipakai saat Git berjalan karena tidak menjalankan Git.
   Seperti aksi lain, menu tidak berjalan saat dialog terbuka. Kalau browser
   gagal dibuka, error tampil di status bar.

## Mengubah URL remote jadi alamat web
- HTTPS dan HTTP: protokol, host, dan port tetap. Username, password, query,
  fragment, dan akhiran `.git` dibuang.
- `ssh://` dan format `git@host:owner/repo`: jadi `https://host/owner/repo`.
  Username dan port SSH dibuang. `ssh.github.com` jadi `github.com`.
- Host SSH tanpa titik, misalnya `github-work`, dianggap alias, jadi tombol
  tidak tampil. Alias yang memakai titik tidak bisa dibedakan dari host biasa.
- Path lokal, `file://`, dan protokol lain tidak punya alamat web.
- Host sendiri dianggap memakai host dan path yang sama untuk web dan SSH.
  Kalau berbeda, browser bisa menampilkan halaman tidak ditemukan.

## Contoh konkret
| Situasi | Hasil yang diharapkan |
|---|---|
| `git@github.com:owner/repo.git` | "View on GitHub" membuka `https://github.com/owner/repo` |
| `https://user:token@github.com/owner/repo.git` | Alamat yang sama; user dan token tidak ikut ke browser atau tooltip |
| `ssh://git@ssh.github.com:443/owner/repo.git` | `https://github.com/owner/repo` |
| `git@gitlab.com:group/sub/repo.git` | "View on GitLab" membuka `https://gitlab.com/group/sub/repo` |
| `ssh://git@git.example.com:2222/owner/repo.git` | "View on remote" membuka `https://git.example.com/owner/repo` |
| `http://localhost:3000/owner/repo.git` | `http://localhost:3000/owner/repo` |
| `git@github-work:owner/repo.git`, `/srv/repo.git`, `C:\repo.git`, atau tanpa remote | Tombol tidak tampil |
| Remote diganti dari `origin` ke `upstream` | Tombol membuka repo `upstream` |
| Remote terpilih lokal, remote lain di GitHub | Tombol tidak tampil |
| Branch belum di-publish, detached HEAD, atau repo bare | Tetap membuka halaman utama repo |
| Push sedang berjalan | Tombol tetap membuka browser; Push tidak terganggu |
| Browser gagal dibuka | Error tampil, tanpa tanda sukses |
| Jendela 760×520 | Teks tombol dan Copy path terlihat; path dan pesan status boleh dipotong |

## Aturan
KIZ-VR-001 sampai KIZ-VR-005 di `invariants.md`. Semua aturan Kizuna yang
sudah ada tetap berlaku, kecuali yang diubah R3.

## Keputusan
Diputuskan owner 1 Des 2026: semua rekomendasi di bawah dipakai.

1. **R1: di mana tombolnya?** *Rekomendasi:* status bar dan halaman "No local
   changes". Status bar selalu terlihat dan sudah punya Copy path. Pilihan lain:
   toolbar, di sebelah Clone. Lebih menonjol, tapi di jendela 760 px bagian
   worktree dan Push/Pull ikut menyempit.
2. **R2: halaman apa yang dibuka?** *Rekomendasi:* halaman utama repo. Pilihan
   lain: branch aktif. Halamannya belum ada kalau branch belum di-push, dan
   format alamatnya berbeda di tiap layanan.
3. **R3: bolehkah nama layanan tampil di tombol?** Spec tahap 1 melarang "logo,
   ikon, atau nama GitHub". *Rekomendasi:* boleh, hanya sebagai nama tujuan di
   tombol dan tooltip. Logo dan ikon merek tetap dilarang. Pilihan lain: selalu
   "View on remote".

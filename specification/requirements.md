# Kizuna makin mirip GitHub Desktop: tahap 1

Status: **dikonfirmasi owner** (30 Nov 2026).

## Tujuan
"Miripin lagi sama GitHub Desktop." Alur harian yang biasa dilakukan di GitHub
Desktop terasa sama di Kizuna, tanpa kehilangan worktree yang jadi ciri Kizuna.

Sudah ada: tiga bagian toolbar, tab Changes, commit per file, satu tombol
Fetch/Pull/Push, dan halaman "No local changes". Copy path worktree dan
Tomori/Recode sebagai pilihan pertama ada sejak `ce5cc02`.

## Di luar scope
- Yang mengubah atau membuang pekerjaan: Discard, Undo commit, Amend, Revert,
  Stash, Reset, Merge, Rebase. Ini tahap 2 dengan spec sendiri.
- Ganti branch di worktree yang sama (diputuskan: tetap worktree), commit per baris/hunk.
- Login GitHub, pull request, issue, dan apa pun yang memakai API GitHub.
- Logo, ikon, atau nama GitHub. Yang ditiru alurnya, bukan mereknya.
- Pengaturan untuk memilih editor/terminal.

## Aktor dan alur
Owner memakai Kizuna di macOS, Linux, dan Windows.

1. **History.** Tab History menampilkan commit branch worktree aktif: judul,
   pembuat, waktu relatif, dan penanda commit yang belum di-push. Memilih commit
   menampilkan pesan lengkap, hash, daftar file, dan diff file terpilih. 50
   commit pertama dimuat, sisanya lewat "Load more".
2. **Klik kanan.**
   - File di Changes: Copy file path, Copy relative path, Open in Recode, Show
     in file manager.
   - Commit di History: Copy SHA.
   - Worktree di daftar: Copy path, Open in Tomori, Open in Recode, Open folder.
3. **Nama app terlihat.** Tombol dan menu menulis app yang akan dibuka, misalnya
   "Open in Tomori" dan "Open in Recode". Kalau app itu tidak ditemukan, tombol
   menulis app penggantinya.
4. **Last fetched.** Bagian Fetch di toolbar menampilkan kapan terakhir fetch,
   misalnya "Last fetched 5 minutes ago" atau "Never fetched".

## Contoh konkret
| Situasi | Hasil yang diharapkan |
|---|---|
| Buka History di branch yang 2 commit di depan upstream | 2 commit itu ditandai belum di-push |
| Pilih commit, lalu pilih `app.go` | Diff `app.go` di commit itu tampil |
| Repo baru tanpa commit | "No commits yet", bukan error |
| Commit merge | Diff dibandingkan dengan parent pertama |
| Ganti worktree saat History masih dimuat | Hasil lama tidak muncul di worktree baru |
| Mengisi pesan commit, buka History, lalu kembali ke Changes | Pesan dan pilihan file tetap ada |
| Klik kanan file yang sudah dihapus | Copy path tetap bisa; Open in Recode nonaktif |
| Windows, Tomori terpasang tetapi tidak ada di PATH | Tombol menulis "Open in Tomori" dan membukanya |
| Tomori tidak terpasang di Mac | Tombol menulis "Open in Terminal" |
| Branch yang belum pernah di-fetch | "Never fetched" |

## Aturan
KIZ-GHD-001 sampai KIZ-GHD-006 di `invariants.md`.

## Keputusan terbuka
Tidak ada. Diputuskan owner 30 Nov 2026: tab Changes, History, Worktrees;
"Current worktree" tetap di tahap 1; tahap 2 dimulai dari Discard ke Trash dan
Undo commit yang belum di-push, keduanya dengan konfirmasi dan spec sendiri.

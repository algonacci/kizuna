# Invariants: Kizuna x GitHub Desktop, tahap 1

Status: **dikonfirmasi owner** (30 Nov 2026).

| ID | Aturan | Cek |
|---|---|---|
| KIZ-GHD-001 | Membuka History, melihat diff commit, dan menu klik kanan tidak mengubah working tree, index, ref, atau config Git. | integration test: bandingkan status, index, dan ref sebelum/sesudah |
| KIZ-GHD-002 | Hasil muat untuk worktree atau commit lama tidak pernah tampil di pilihan yang baru. | unit test dengan hasil tertunda |
| KIZ-GHD-003 | Penanda belum di-push tepat untuk commit yang ada di HEAD tetapi tidak di upstream; tanpa upstream, tidak ada commit yang ditandai sudah di-push. | integration test dengan remote lokal |
| KIZ-GHD-004 | App yang tertulis di tombol adalah app pertama yang dicoba; bila terpasang, Tomori dan Recode selalu pertama di macOS, Linux, dan Windows. | unit test per OS; smoke test native |
| KIZ-GHD-005 | Copy menyalin tepat path atau SHA item yang diklik, bukan item yang sedang terpilih, termasuk path dengan spasi atau Unicode. | unit test |
| KIZ-GHD-006 | Pindah tab tidak menghapus pesan commit atau pilihan file. | unit test |

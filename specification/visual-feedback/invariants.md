# Invariants: Kizuna warna, hierarki, dan feedback

Status: **dikonfirmasi owner** (1 Des 2026, "Gas, kerjain semua"). Aturan bertanda
(V*n*) mengikuti keputusan nomor *n* di `requirements.md`.

| ID | Aturan | Cek |
|---|---|---|
| KIZ-VF-001 | Warna bagian remote selalu berasal dari `remoteState` yang sama dengan ikon, teks, dan aksinya: Push/Publish hijau, Pull amber, selain itu netral. Sesudah aksi berhasil, latarnya netral selama tanda sukses tampil. (V1) | unit: tabel semua kondisi, termasuk sedang jalan, sukses, dan gagal |
| KIZ-VF-002 | Semua teks punya kontras minimal 4,5:1 terhadap latar yang benar-benar dipakai, di tema terang dan gelap, termasuk latar hover, tekan, terpilih, tint, dan diff. Kontrol yang benar-benar nonaktif dikecualikan. | unit: hitung kontras tiap pasangan; snapshot terang dan gelap |
| KIZ-VF-003 | Saat kartu menampilkan tombol aksi, hanya tombol kartu yang solid dan toolbar memakai tint. Tanpa tombol itu, Push/Publish/Pull di toolbar solid. (V2) | unit dan snapshot |
| KIZ-VF-004 | Setiap clone yang berhasil dan repo-nya terbuka memicu tepat satu fetch otomatis kalau ada remote. Membuka repo memicu paling banyak satu, hanya kalau fetch terakhir belum ada atau lebih dari 5 menit. Refresh, fokus jendela, pindah worktree, dan commit tidak memicunya. (V3) | unit: hitung panggilan; integration: clone dari remote lokal membuat `FETCH_HEAD` |
| KIZ-VF-005 | Fetch otomatis tidak mengubah `busy`, pesan status bar, pesan commit, pilihan file, worktree, fokus, atau diff yang tampil. | unit dengan fetch tertahan; `ui.Tester` mengetik dan mencentang selama fetch |
| KIZ-VF-006 | Aksi remote dari owner berjalan tepat sekali, setelah proses fetch otomatis benar-benar berhenti. Dua aksi remote tidak pernah berjalan bersamaan. | integration dengan fetch yang ditahan, lalu Push, Pull, dan Fetch |
| KIZ-VF-007 | Hasil fetch atau progress yang terlambat, atau milik repo dan remote lain, tidak mengubah tampilan sekarang. Data repo dari muat ulang fetch tidak menimpa data dari aksi yang lebih baru, misalnya commit. | unit: hasil tertunda, lalu ganti repo, ganti remote, atau commit |
| KIZ-VF-008 | Fetch otomatis yang gagal tidak menampilkan tanda sukses, tidak diulang otomatis, dan bisa dicoba lagi dengan satu klik saat aksi toolbar adalah Fetch. Keluar dari Kizuna membatalkannya tanpa dialog. | unit: gagal, timeout, batal, dan quit |
| KIZ-VF-009 | Jumlah dan bentuk tunggal/jamak selalu cocok dengan data. Jumlah di "Pushed" dan "Pulled" memakai data repo dan worktree saat aksi dimulai, dan hanya tampil setelah aksi berhasil. (V4) | unit: 0, 1, dan banyak; kondisi berubah selama aksi |
| KIZ-VF-010 | Persen clone hanya berasal dari output Git, selalu 0–100, dan tidak mundur dalam satu tahap. Output yang tidak dikenal tidak menggagalkan clone. Error, URL, dan teks progress yang tampil tidak memuat kredensial dari URL. (V5) | unit parser (potongan output, `\r`, output aneh, URL dengan kredensial); integration clone lokal |

KIZ-GHD-001 sampai 006 dan KIZ-QA-001 sampai 012 tetap berlaku. Semua test
dijalankan di macOS, Linux, dan Windows sungguhan; OS yang belum diuji ditulis
`NOT VERIFIED`. Test fetch, pull, push, dan clone hanya memakai remote lokal
sementara. Warna dan gerakan juga dicek di jendela native.

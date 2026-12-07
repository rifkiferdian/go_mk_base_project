# SQL starter

`mksiaga_starter.sql` berisi snapshot schema dan master aplikasi per 7 Desember 2026 (versi migrasi `000024`): 31 tabel dan satu view laporan. Gunakan hanya untuk database baru yang kosong; file ini membuat ulang tabel dan bukan pembaruan untuk database yang sudah digunakan.

Data awal mencakup master store, PT, departemen, jenjang jabatan, jabatan, permission, kelompok pertanyaan, aspek/kriteria/rubrik dan aturan skor trainee, kategori hasil, serta kategori dan aturan potongan HRD. Snapshot master diambil dari database lokal saat pembaruan starter, bukan dengan menjalankan ulang seluruh seed historis.

Hanya akun development `admin` dan role `superadmin` yang dibuat, dengan seluruh permission awal. Data karyawan, biodata, penempatan, hubungan atasan, permohonan perubahan penempatan, hasil penilaian, akun pengguna lama, dan sesi login tidak disertakan. View laporan menggunakan `SQL SECURITY INVOKER` sehingga tidak bergantung pada akun database asal.

## Import

Buat database kosong, lalu import file starter:

```powershell
& 'C:\xampp8.2.12\mysql\bin\mysql.exe' -u root -e "CREATE DATABASE nama_project CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
& 'C:\xampp8.2.12\mysql\bin\mysql.exe' --default-character-set=utf8mb4 -u root nama_project -e "source database/mksiaga_starter.sql"
```

Sesuaikan `DB_NAME=nama_project` pada `.env`. Akun awal untuk development adalah `admin` dengan password `qweqwe`. Segera ganti password tersebut jika database dipakai di luar komputer development.

Setelah impor starter, jangan menjalankan ulang migrasi `000001`–`000024` atau seluruh seed historis. Untuk versi berikutnya, terapkan hanya migrasi dan seed baru yang diperlukan. Untuk database yang sudah digunakan, backup terlebih dahulu dan gunakan migrasi yang belum diterapkan, bukan SQL starter.

Starter telah diuji impor pada database kosong MariaDB 10.4.32: seluruh kolom sesuai database aplikasi, master terisi, tabel operasional kosong, akun admin baru tersedia, dan view laporan dapat dibaca.


# Migrasi MySQL

Simpan perubahan skema berurutan sebagai `000001_nama.up.sql` dan `000001_nama.down.sql`.
Gunakan database development terpisah. Aplikasi belum menjalankan migrasi secara otomatis.

## Migrasi 000001

`000001_create_identity_and_access.up.sql` membuat tabel user, store, role, dan permission untuk kebutuhan multi-store. Assignment role dan permission menggunakan `user_store_id`, sehingga satu user dapat memiliki akses dan jabatan berbeda di setiap store.

Relasi utamanya:

```text
users --< user_stores >-- stores
              |
              +--< user_store_roles >-- roles --< role_permissions >-- permissions
              |
              +--< user_store_permissions >-------------------------- permissions
```

`user_store_permissions` dipakai untuk permission langsung sebagai pengecualian di luar role. Nilai role seperti `security`, `admin`, dan permission aplikasi dibuat melalui seed atau modul administrasi pada tahap berikutnya.

## Migrasi 000002

`000002_create_user_sessions.up.sql` menambahkan pencatatan sesi login per perangkat. Data ini dipakai untuk menampilkan waktu login, IP, browser/perangkat, batas waktu sesi, dan mengeluarkan perangkat lain dari halaman **Profil > Perangkat & sesi**.

```powershell
Get-Content -Raw migrations/000002_create_user_sessions.up.sql |
  & 'C:\xampp8.2.12\mysql\bin\mysql.exe' -u root mksiaga_dev
```

Setelah migrasi pertama kali diterapkan, sesi lama perlu login ulang agar tercatat sebagai perangkat aktif.

## Seed development

`seeds/000001_development_superadmin.sql` membuat akun lokal `admin`, role `superadmin`, dan `Store Pusat`. Seed bersifat idempotent sehingga aman dijalankan ulang, tetapi akan mengembalikan password akun tersebut ke nilai development yang tercantum di dalam file.

```powershell
Get-Content -Raw seeds/000001_development_superadmin.sql |
  & 'C:\xampp8.2.12\mysql\bin\mysql.exe' -u root mksiaga_dev
```

Seed ini tidak boleh dijalankan pada production.

`seeds/000002_access_management_permissions.sql` menambahkan permission awal untuk CRUD role dan permission, kemudian memberikannya kepada role `superadmin`.

`seeds/000003_user_management_permissions.sql` menambahkan permission CRUD user dan memberikannya kepada role `superadmin`.

`seeds/000004_store_management_permissions.sql` menambahkan permission CRUD master data store dan memberikannya kepada role `superadmin`.

`seeds/000005_master_stores.sql` mengisi master Store MK1–MK7 dan MK Mini 1–3 dengan ID yang sama seperti data sumber.

Menjalankan migrasi secara manual dari PowerShell/XAMPP:

```powershell
Get-Content -Raw migrations/000001_create_identity_and_access.up.sql |
  & 'C:\xampp8.2.12\mysql\bin\mysql.exe' -u root mksiaga_dev
```

Rollback akan menghapus seluruh tabel dan datanya, sehingga hanya jalankan pada database development yang memang boleh dikosongkan:

```powershell
Get-Content -Raw migrations/000001_create_identity_and_access.down.sql |
  & 'C:\xampp8.2.12\mysql\bin\mysql.exe' -u root mksiaga_dev
```

## Migrasi 000022

Jalankan 000022_employee_profile_company.up.sql sebelum memakai biodata dan laporan gabungan versi ini. Kolom company_name menyimpan PT karyawan; data lama tetap kosong sampai dilengkapi melalui Biodata Karyawan. Filter PT dan ekspor Excel laporan gabungan memakai PT terkini dari biodata.

## Migrasi 000023

Jalankan 000023_company_master.up.sql setelah migrasi 000022. Migrasi membuat master companies, memindahkan nama PT lama ke master, menghubungkan employee_profiles.company_id, lalu menghapus kolom teks company_name. Menu Master Data > Master PT menyediakan tambah, edit, pencarian, dan hapus PT yang belum dipakai. Kode dan nama PT unik. Permission companies.view/create/update/delete otomatis diberikan ke superadmin; akses role lain diatur melalui modul Role. Form karyawan dan biodata serta filter laporan gabungan memakai ID PT.
## Migrasi 000025

Jalankan `000025_supervisor_swaps.up.sql` sebelum memakai fitur Tukar SPV pada menu Struktur Supervisi. Migrasi ini menyimpan tanggal efektif, kedua SPV, penempatan asal, jumlah bawahan yang berpindah atasan, dan pengguna yang mencatat pertukaran. Riwayat tetap ada jika data karyawan dihapus.

## Migrasi 000027

Jalankan `000027_trainee_special_deductions.up.sql` sebelum menggunakan potongan khusus pada Aturan Skor dan Penilaian Trainee Khusus. Setiap pilihan skor dapat memiliki persentase potongan 0–100%; jika lebih dari satu pilihan memicu potongan, penilaian memakai persentase tertinggi. Migrasi mengatur satu temuan pada soal layanan PM PEN. TAS menjadi potongan 100% untuk bulan 1–6 dan menyimpan snapshot potongan pada penilaian.

## Migrasi 000028

Jalankan `000028_trainee_assessment_admin_hrd_access.up.sql` untuk menambah permission `trainee_assessments.view_all`. Permission ini menentukan apakah daftar dan form Penilaian Trainee Khusus menampilkan seluruh karyawan pada store yang diizinkan; tanpa permission, hanya bawahan langsung yang muncul. Migrasi memberi permission tersebut kepada role superadmin, admin, dan HRD yang tersedia, serta izin membuka/menginput penilaian kepada admin dan HRD. Permission dapat diubah melalui menu Role tanpa mengubah kode.

## Migrasi 000029

Jalankan `000029_trainee_interviews.up.sql` untuk menu **Wawancara Akhir Trainee**. Satu hasil wawancara per karyawan menyimpan tanggal, hasil (lolos, lolos dengan evaluasi, tidak lolos), catatan, dan pengguna yang menginput. Hasil hanya dapat diinput sekali dan selanjutnya ditampilkan sebagai detail tanpa pengeditan. Daftar menampilkan seluruh trainee aktif, mendahulukan yang belum diinput, dengan kartu jumlah dan filter status. Data mengikuti cakupan store penempatan aktif karyawan dan permission akun, termasuk ketika karyawan berpindah store. Pembuatan hanya tersedia untuk karyawan aktif berstatus trainee yang belum memiliki hasil wawancara.

Permission `trainee_interviews.view` dan `trainee_interviews.manage` diberikan kepada role Personalia, HRD, dan superadmin. Role `personalia` dibuat jika belum ada; migrasi tidak mengubah penugasan role pengguna. Catatan bersifat opsional, maksimal 5.000 karakter. Fitur ini tidak mengubah status kepegawaian secara otomatis.

## Migrasi 000030

Jalankan `000030_trainee_interview_delete_permission.up.sql` untuk permission `trainee_interviews.delete`, yang diberikan hanya ke role superadmin. Tombol Hapus tersedia pada hasil wawancara yang sudah diinput, dengan konfirmasi sebelum penghapusan. Penghapusan memeriksa permission, CSRF, dan cakupan store. Setelah dihapus, trainee aktif kembali berstatus Belum diinput dan dapat diinput ulang.

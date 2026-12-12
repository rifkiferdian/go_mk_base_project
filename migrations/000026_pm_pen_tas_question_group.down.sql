-- Migrasi data ini sengaja tidak menghapus soal atau aturan skor saat rollback.
-- Data PM PEN. TAS dapat berasal dari seed 000037/000055 dan mungkin sudah
-- dipakai oleh penilaian yang tersimpan. Menghapusnya akan merusak riwayat.
SELECT 'Data soal PM PEN. TAS dipertahankan untuk menjaga riwayat penilaian.' AS rollback_note;

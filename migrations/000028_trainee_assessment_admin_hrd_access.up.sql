-- Admin dan HRD dapat melihat serta menginput penilaian trainee pada store
-- yang memang tercakup oleh akses akun masing-masing.
INSERT INTO permissions(name,guard_name,description) VALUES
 ('trainee_assessments.view','web','Melihat daftar penilaian trainee'),
 ('trainee_assessments.create','web','Membuat penilaian trainee'),
 ('trainee_assessments.update','web','Mengubah dan mengajukan penilaian trainee'),
 ('trainee_assessments.view_all','web','Melihat dan memilih seluruh karyawan pada store yang diizinkan untuk penilaian trainee')
ON DUPLICATE KEY UPDATE description=VALUES(description);

INSERT IGNORE INTO role_permissions(role_id,permission_id)
SELECT r.id,p.id FROM roles r CROSS JOIN permissions p
WHERE r.name IN ('admin','hrd') AND r.guard_name='web'
 AND p.name IN ('trainee_assessments.view','trainee_assessments.create','trainee_assessments.update')
 AND p.guard_name='web';

-- Cakupan data di form dan daftar ditentukan oleh permission ini, bukan nama role.
INSERT IGNORE INTO role_permissions(role_id,permission_id)
SELECT r.id,p.id FROM roles r JOIN permissions p ON p.name='trainee_assessments.view_all' AND p.guard_name='web'
WHERE r.name IN ('superadmin','admin','hrd') AND r.guard_name='web';

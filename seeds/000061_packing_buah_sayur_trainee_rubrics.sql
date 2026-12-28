-- Panduan PACKING & DISTRIBUSI untuk jabatan PACKING BUAH & SAYUR.
-- Prasyarat: migrasi 000017 dan 000027 serta jabatan packing_buah_sayur.
-- Bobot tidak dicantumkan pada panduan: digunakan bobot sama, 1 per subaspek.
-- Dapat dijalankan ulang; hanya memperbarui data dengan kode seed ini.
-- Periksa jabatan sebelum menjalankan: harus menghasilkan tepat satu baris.
SELECT id,code,name,department_id FROM positions WHERE code='packing_buah_sayur';

SET NAMES utf8mb4;
START TRANSACTION;

INSERT INTO assessment_question_groups(code,name,description)
SELECT 'packing_distribusi','Packing & Distribusi','Panduan trainee PACKING BUAH & SAYUR bulan 1-6'
FROM positions WHERE code='packing_buah_sayur'
ON DUPLICATE KEY UPDATE name=VALUES(name),description=VALUES(description);

-- Aspek merupakan master bersama; nama aspek yang sudah ada dipertahankan.
INSERT INTO trainee_assessment_aspects(code,name,sort_order) VALUES
('layanan','LAYANAN',1),('kemampuan','KEMAMPUAN',2),('etika','ETIKA',3),
('kerjasama','KERJASAMA',4),('keinginan_belajar','KEINGINAN BELAJAR',5)
ON DUPLICATE KEY UPDATE code=VALUES(code);

INSERT INTO trainee_assessment_rubrics(department_id,position_id,code,name,month_from,month_to,is_active)
SELECT p.department_id,p.id,x.code,CONCAT(p.name,' - Bulan ',x.month_from,'-',x.month_to),x.month_from,x.month_to,1
FROM positions p CROSS JOIN (
 SELECT 'packing_buah_sayur_1_2' code,1 month_from,2 month_to
 UNION ALL SELECT 'packing_buah_sayur_3_4',3,4
 UNION ALL SELECT 'packing_buah_sayur_5_6',5,6
) x WHERE p.code='packing_buah_sayur'
ON DUPLICATE KEY UPDATE name=VALUES(name),month_from=VALUES(month_from),month_to=VALUES(month_to),is_active=1;

INSERT INTO trainee_assessment_criteria(department_id,position_id,aspect_id,code,description,weight,sort_order,employment_status,question_group_id)
SELECT p.department_id,p.id,a.id,c.code,c.description,1,c.sort_order,'trainee',g.id
FROM positions p CROSS JOIN (
 SELECT 'layanan' aspect_code,'packing_buah_sayur_layanan_1' code,'Tidak efektif dan efisien dalam menjalankan tanggung jawab pekerjaan dan atau tidak ramah dalam melayani konsumen' description,1 sort_order
 UNION ALL SELECT 'layanan','packing_buah_sayur_layanan_2','Tidak menjaga kebersihan dan kerapian area kerja serta sarana prasarana kerja dibagiannya',2
 UNION ALL SELECT 'kemampuan','packing_buah_sayur_kemampuan_1','Dalam melakukan pengemasan kurang teliti (item, gramasi,kebersihan)',1
 UNION ALL SELECT 'kemampuan','packing_buah_sayur_kemampuan_2','Tidak menggunakan masker dan atau pelindung kepala ketika melakukan packing',2
 UNION ALL SELECT 'kemampuan','packing_buah_sayur_kemampuan_3','Tidak memperhatikan kualitas dan kebersihan produk',3
 UNION ALL SELECT 'etika','packing_buah_sayur_etika_1','Sikap & Cara Berbicara tidak sesuai budaya dan peraturan perusahaan',1
 UNION ALL SELECT 'kerjasama','packing_buah_sayur_kerjasama_1','Jarang berbagi informasi atau membantu rekan kerja saat dibutuhkan',1
 UNION ALL SELECT 'kerjasama','packing_buah_sayur_kerjasama_2','Koordinasi dengan rekan kerja dan bagian lain sering kurang jelas sehingga pekerjaan terhambat',2
 UNION ALL SELECT 'keinginan_belajar','packing_buah_sayur_belajar_1','Sering salah memahami arahan kerja dan perlu diingatkan atau dijelaskan kembali',1
 UNION ALL SELECT 'keinginan_belajar','packing_buah_sayur_belajar_2','Kurang berinisiatif untuk belajar hal baru atau meningkatkan kemampuan kerja',2
) c JOIN trainee_assessment_aspects a ON a.code=c.aspect_code
JOIN assessment_question_groups g ON g.code='packing_distribusi'
WHERE p.code='packing_buah_sayur'
ON DUPLICATE KEY UPDATE aspect_id=VALUES(aspect_id),description=VALUES(description),weight=VALUES(weight),sort_order=VALUES(sort_order),employment_status=VALUES(employment_status),question_group_id=VALUES(question_group_id);

INSERT IGNORE INTO trainee_assessment_criterion_positions(criterion_id,position_id)
SELECT c.id,c.position_id FROM trainee_assessment_criteria c
JOIN positions p ON p.id=c.position_id
JOIN assessment_question_groups g ON g.id=c.question_group_id AND g.code='packing_distribusi'
WHERE p.code='packing_buah_sayur' AND c.employment_status='trainee'
AND LEFT(c.code,19)='packing_buah_sayur_';

INSERT INTO trainee_assessment_score_rules(rubric_id,criterion_id,score,finding_min,finding_max,description,special_deduction_percentage)
SELECT r.id,c.id,s.score,s.finding_min,s.finding_max,s.description,NULL
FROM trainee_assessment_rubrics r
JOIN positions p ON p.id=r.position_id
JOIN trainee_assessment_criterion_positions cp ON cp.position_id=p.id
JOIN trainee_assessment_criteria c ON c.id=cp.criterion_id AND c.employment_status='trainee'
JOIN assessment_question_groups g ON g.id=c.question_group_id AND g.code='packing_distribusi'
JOIN (
 SELECT 'standard' kind,5 score,0 finding_min,0 finding_max,'tidak ada temuan' description
 UNION ALL
 SELECT 'standard' kind,4 score,1 finding_min,2 finding_max,'1x - 2x temuan' description
 UNION ALL
 SELECT 'standard' kind,3 score,3 finding_min,3 finding_max,'3x temuan' description
 UNION ALL
 SELECT 'standard' kind,2 score,4 finding_min,4 finding_max,'4x temuan' description
 UNION ALL
 SELECT 'standard' kind,1 score,5 finding_min,NULL finding_max,'>= 5x temuan' description
 UNION ALL
 SELECT 'early' kind,5 score,0 finding_min,2 finding_max,'< 3x temuan' description
 UNION ALL
 SELECT 'early' kind,4 score,3 finding_min,3 finding_max,'3x temuan' description
 UNION ALL
 SELECT 'early' kind,3 score,4 finding_min,4 finding_max,'4x temuan' description
 UNION ALL
 SELECT 'early' kind,2 score,5 finding_min,5 finding_max,'5x temuan' description
 UNION ALL
 SELECT 'early' kind,1 score,6 finding_min,NULL finding_max,'>= 6x temuan' description
 UNION ALL
 SELECT 'middle' kind,5 score,0 finding_min,1 finding_max,'< 2x temuan' description
 UNION ALL
 SELECT 'middle' kind,4 score,2 finding_min,2 finding_max,'2x temuan' description
 UNION ALL
 SELECT 'middle' kind,3 score,3 finding_min,3 finding_max,'3x temuan' description
 UNION ALL
 SELECT 'middle' kind,2 score,4 finding_min,4 finding_max,'4x temuan' description
 UNION ALL
 SELECT 'middle' kind,1 score,5 finding_min,NULL finding_max,'>= 5x temuan' description
 UNION ALL
 SELECT 'late' kind,5 score,0 finding_min,0 finding_max,'tidak ada temuan' description
 UNION ALL
 SELECT 'late' kind,4 score,1 finding_min,1 finding_max,'1x temuan' description
 UNION ALL
 SELECT 'late' kind,3 score,2 finding_min,2 finding_max,'2x temuan' description
 UNION ALL
 SELECT 'late' kind,2 score,3 finding_min,3 finding_max,'3x temuan' description
 UNION ALL
 SELECT 'late' kind,1 score,4 finding_min,NULL finding_max,'>= 4x temuan' description
 UNION ALL
 SELECT 'late_wide' kind,5 score,0 finding_min,0 finding_max,'tidak ada temuan' description
 UNION ALL
 SELECT 'late_wide' kind,4 score,1 finding_min,1 finding_max,'1x temuan' description
 UNION ALL
 SELECT 'late_wide' kind,3 score,2 finding_min,2 finding_max,'2x temuan' description
 UNION ALL
 SELECT 'late_wide' kind,2 score,3 finding_min,4 finding_max,'3x - 4x temuan' description
 UNION ALL
 SELECT 'late_wide' kind,1 score,5 finding_min,NULL finding_max,'>= 5x temuan' description
) s ON s.kind=CASE
 WHEN r.month_from<5 AND c.code IN ('packing_buah_sayur_layanan_1','packing_buah_sayur_layanan_2','packing_buah_sayur_etika_1') THEN 'standard'
 WHEN r.month_from=1 THEN 'early'
 WHEN r.month_from=3 THEN 'middle'
 WHEN c.code IN ('packing_buah_sayur_layanan_1','packing_buah_sayur_layanan_2','packing_buah_sayur_kemampuan_1','packing_buah_sayur_kemampuan_2','packing_buah_sayur_etika_1') THEN 'late'
 ELSE 'late_wide' END
WHERE p.code='packing_buah_sayur' AND LEFT(c.code,19)='packing_buah_sayur_'
AND r.code IN ('packing_buah_sayur_1_2','packing_buah_sayur_3_4','packing_buah_sayur_5_6')
ON DUPLICATE KEY UPDATE finding_min=VALUES(finding_min),finding_max=VALUES(finding_max),description=VALUES(description),special_deduction_percentage=VALUES(special_deduction_percentage);

COMMIT;

-- Hasil yang diharapkan: 10 subaspek dan 50 aturan pada masing-masing periode.
SELECT r.code,r.month_from,r.month_to,COUNT(DISTINCT sr.criterion_id) subaspek,COUNT(*) aturan_skor
FROM trainee_assessment_rubrics r JOIN trainee_assessment_score_rules sr ON sr.rubric_id=r.id
JOIN trainee_assessment_criteria c ON c.id=sr.criterion_id
JOIN positions p ON p.id=r.position_id
WHERE p.code='packing_buah_sayur' AND LEFT(c.code,19)='packing_buah_sayur_'
AND r.code IN ('packing_buah_sayur_1_2','packing_buah_sayur_3_4','packing_buah_sayur_5_6')
GROUP BY r.id,r.code,r.month_from,r.month_to ORDER BY r.month_from;


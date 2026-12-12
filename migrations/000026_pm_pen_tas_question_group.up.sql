-- Panduan penilaian trainee PM PEN. TAS, bulan 1-2, 3-4, dan 5-6.
-- Aman dijalankan ketika seed 000037/000055 sudah pernah diterapkan.
START TRANSACTION;

INSERT INTO assessment_question_groups(code,name,description)
VALUES ('pm_pen_tas','Penitipan Tas','Panduan penilaian trainee PM PEN. TAS bulan 1-6')
ON DUPLICATE KEY UPDATE name=VALUES(name),description=VALUES(description);

INSERT INTO trainee_assessment_aspects(code,name,sort_order) VALUES
('layanan','LAYANAN',1),('kemampuan','KEMAMPUAN',2),('etika','ETIKA & PENAMPILAN',3),
('kerjasama','KERJASAMA',4),('keinginan_belajar','KEINGINAN BELAJAR',5)
ON DUPLICATE KEY UPDATE name=VALUES(name),sort_order=VALUES(sort_order);

INSERT INTO trainee_assessment_rubrics(department_id,position_id,code,name,month_from,month_to,is_active)
SELECT p.department_id,p.id,x.code,CONCAT(p.name,' - ',x.label),x.month_from,x.month_to,1
FROM positions p CROSS JOIN (
 SELECT 'pm_pen_tas_1_2' code,'Bulan 1-2' label,1 month_from,2 month_to
 UNION ALL SELECT 'pm_pen_tas_3_4','Bulan 3-4',3,4
 UNION ALL SELECT 'pm_pen_tas_5_6','Bulan 5-6',5,6
) x WHERE p.code='pm_pen_tas'
ON DUPLICATE KEY UPDATE name=VALUES(name),month_from=VALUES(month_from),month_to=VALUES(month_to),is_active=1;

INSERT INTO trainee_assessment_criteria(department_id,position_id,aspect_id,code,description,weight,sort_order,employment_status,question_group_id)
SELECT p.department_id,p.id,a.id,c.code,c.description,1,c.sort_order,'trainee',g.id
FROM positions p CROSS JOIN (
 SELECT 'layanan' aspect_code,'pm_pen_tas_layanan_1' code,'Tidak menerapkan senyum, sapa, salam, & siap melayani kepada konsumen' description,1 sort_order
 UNION ALL SELECT 'layanan','pm_pen_tas_layanan_2','Membiarkan konter penitipan tas kosong',2
 UNION ALL SELECT 'kemampuan','pm_pen_tas_kemampuan_1','Tidak teliti dalam memastikan jumlah nomor penitipan sesuai dengan jumlah loker yang ada',1
 UNION ALL SELECT 'kemampuan','pm_pen_tas_kemampuan_2','Tidak mengikuti prosedur sesuai SOP (barang titipan dan barang hadiah)',2
 UNION ALL SELECT 'kemampuan','pm_pen_tas_kemampuan_3','Tidak menjalankan alur mekanisme kerja',3
 UNION ALL SELECT 'etika','pm_pen_tas_etika_1','Sikap & Cara Berbicara tidak sesuai budaya dan peraturan perusahaan',1
 UNION ALL SELECT 'kerjasama','pm_pen_tas_kerjasama_1','Jarang berbagi informasi atau membantu rekan kerja saat dibutuhkan',1
 UNION ALL SELECT 'kerjasama','pm_pen_tas_kerjasama_2','Koordinasi dengan rekan kerja dan bagian lain sering kurang jelas sehingga pekerjaan terhambat',2
 UNION ALL SELECT 'keinginan_belajar','pm_pen_tas_belajar_1','Sering salah memahami arahan kerja dan perlu diingatkan atau dijelaskan kembali',1
 UNION ALL SELECT 'keinginan_belajar','pm_pen_tas_belajar_2','Kurang berinisiatif untuk belajar hal baru atau meningkatkan kemampuan kerja',2
) c JOIN trainee_assessment_aspects a ON a.code=c.aspect_code
JOIN assessment_question_groups g ON g.code='pm_pen_tas'
WHERE p.code='pm_pen_tas'
ON DUPLICATE KEY UPDATE aspect_id=VALUES(aspect_id),description=VALUES(description),weight=VALUES(weight),sort_order=VALUES(sort_order),employment_status=VALUES(employment_status),question_group_id=VALUES(question_group_id);

INSERT IGNORE INTO trainee_assessment_criterion_positions(criterion_id,position_id)
SELECT c.id,p.id FROM trainee_assessment_criteria c JOIN positions p ON p.id=c.position_id
WHERE p.code='pm_pen_tas' AND c.code LIKE 'pm_pen_tas_%';

INSERT INTO trainee_assessment_score_rules(rubric_id,criterion_id,score,finding_min,finding_max,description)
SELECT r.id,c.id,s.score,s.finding_min,s.finding_max,s.description
FROM trainee_assessment_rubrics r
JOIN positions p ON p.id=r.position_id
JOIN trainee_assessment_criterion_positions cp ON cp.position_id=p.id
JOIN trainee_assessment_criteria c ON c.id=cp.criterion_id AND c.code LIKE 'pm_pen_tas_%'
JOIN (
 SELECT 'sanction' kind,5 score,0 finding_min,0 finding_max,'tidak ada temuan' description
 UNION ALL SELECT 'sanction',4,1,NULL,'1x temuan (sanksi)'
 UNION ALL SELECT 'standard',5,0,0,'tidak ada temuan'
 UNION ALL SELECT 'standard',4,1,2,'1x - 2x temuan'
 UNION ALL SELECT 'standard',3,3,3,'3x temuan'
 UNION ALL SELECT 'standard',2,4,4,'4x temuan'
 UNION ALL SELECT 'standard',1,5,NULL,'>= 5x temuan'
 UNION ALL SELECT 'early_counter',5,0,1,'< 2x temuan'
 UNION ALL SELECT 'early_counter',4,2,2,'2x temuan'
 UNION ALL SELECT 'early_counter',3,3,3,'3x temuan'
 UNION ALL SELECT 'early_counter',2,4,4,'4x temuan'
 UNION ALL SELECT 'early_counter',1,5,NULL,'>= 5x temuan'
 UNION ALL SELECT 'early',5,0,2,'< 3x temuan'
 UNION ALL SELECT 'early',4,3,3,'3x temuan'
 UNION ALL SELECT 'early',3,4,4,'4x temuan'
 UNION ALL SELECT 'early',2,5,5,'5x temuan'
 UNION ALL SELECT 'early',1,6,NULL,'>= 6x temuan'
 UNION ALL SELECT 'middle',5,0,1,'< 2x temuan'
 UNION ALL SELECT 'middle',4,2,2,'2x temuan'
 UNION ALL SELECT 'middle',3,3,3,'3x temuan'
 UNION ALL SELECT 'middle',2,4,4,'4x temuan'
 UNION ALL SELECT 'middle',1,5,NULL,'>= 5x temuan'
 UNION ALL SELECT 'late',5,0,0,'tidak ada temuan'
 UNION ALL SELECT 'late',4,1,1,'1x temuan'
 UNION ALL SELECT 'late',3,2,2,'2x temuan'
 UNION ALL SELECT 'late',2,3,3,'3x temuan'
 UNION ALL SELECT 'late',1,4,NULL,'>= 4x temuan'
 UNION ALL SELECT 'late_social',5,0,0,'tidak ada temuan'
 UNION ALL SELECT 'late_social',4,1,1,'1x temuan'
 UNION ALL SELECT 'late_social',3,2,2,'2x temuan'
 UNION ALL SELECT 'late_social',2,3,4,'3x - 4x temuan'
 UNION ALL SELECT 'late_social',1,5,NULL,'>= 5x temuan'
 UNION ALL SELECT 'early_locker',5,0,3,'< 4x temuan'
 UNION ALL SELECT 'early_locker',4,4,4,'4x temuan'
 UNION ALL SELECT 'early_locker',3,5,5,'5x temuan'
 UNION ALL SELECT 'early_locker',2,6,6,'6x temuan'
 UNION ALL SELECT 'early_locker',1,7,NULL,'>= 7x temuan'
 UNION ALL SELECT 'middle_locker',5,0,2,'< 3x temuan'
 UNION ALL SELECT 'middle_locker',4,3,4,'3-4x temuan'
 UNION ALL SELECT 'middle_locker',3,5,5,'5x temuan'
 UNION ALL SELECT 'middle_locker',2,6,6,'6x temuan'
 UNION ALL SELECT 'middle_locker',1,7,NULL,'>= 7x temuan'
 UNION ALL SELECT 'late_locker',5,0,1,'< 2x temuan'
 UNION ALL SELECT 'late_locker',4,3,3,'3x temuan'
 UNION ALL SELECT 'late_locker',3,4,4,'4x temuan'
 UNION ALL SELECT 'late_locker',2,5,5,'5x temuan'
 UNION ALL SELECT 'late_locker',1,6,NULL,'>= 6x temuan'
) s ON s.kind=CASE
 WHEN c.code='pm_pen_tas_layanan_1' THEN 'sanction'
 WHEN c.code='pm_pen_tas_layanan_2' AND r.month_from=1 THEN 'early_counter'
 WHEN c.code='pm_pen_tas_layanan_2' AND r.month_from=3 THEN 'standard'
 WHEN c.code='pm_pen_tas_layanan_2' THEN 'late'
 WHEN c.code='pm_pen_tas_kemampuan_1' AND r.month_from=1 THEN 'early_locker'
 WHEN c.code='pm_pen_tas_kemampuan_1' AND r.month_from=3 THEN 'middle_locker'
 WHEN c.code='pm_pen_tas_kemampuan_1' THEN 'late_locker'
 WHEN c.code IN ('pm_pen_tas_kemampuan_2','pm_pen_tas_kemampuan_3') AND r.month_from=1 THEN 'early'
 WHEN c.code IN ('pm_pen_tas_kemampuan_2','pm_pen_tas_kemampuan_3') AND r.month_from=3 THEN 'middle'
 WHEN c.code IN ('pm_pen_tas_kemampuan_2','pm_pen_tas_kemampuan_3') THEN 'late'
 WHEN c.code='pm_pen_tas_etika_1' AND r.month_from<5 THEN 'standard'
 WHEN c.code='pm_pen_tas_etika_1' THEN 'late'
 WHEN r.month_from=1 THEN 'early'
 WHEN r.month_from=3 THEN 'middle'
 ELSE 'late_social' END
WHERE p.code='pm_pen_tas'
  AND r.code IN ('pm_pen_tas_1_2','pm_pen_tas_3_4','pm_pen_tas_5_6')
ON DUPLICATE KEY UPDATE finding_min=VALUES(finding_min),finding_max=VALUES(finding_max),description=VALUES(description);

COMMIT;

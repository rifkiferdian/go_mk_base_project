-- Potongan khusus diatur per pilihan skor. NULL berarti aturan nilai biasa.
ALTER TABLE trainee_assessment_score_rules
 ADD COLUMN special_deduction_percentage DECIMAL(5,2) NULL,
 ADD CONSTRAINT trainee_rule_special_deduction_check CHECK (special_deduction_percentage IS NULL OR special_deduction_percentage BETWEEN 0 AND 100);

-- Snapshot menjaga penilaian lama ketika HRD mengubah aturan soal.
ALTER TABLE trainee_assessment_details
 ADD COLUMN special_deduction_percentage DECIMAL(5,2) NULL;
ALTER TABLE trainee_assessments
 ADD COLUMN special_deduction_percentage DECIMAL(5,2) NOT NULL DEFAULT 0,
 ADD COLUMN special_deduction_reason VARCHAR(500) NULL;

-- Contoh awal sesuai keputusan HRD: satu temuan pada layanan PM PEN. TAS = 100%.
UPDATE trainee_assessment_score_rules sr
JOIN trainee_assessment_criteria c ON c.id=sr.criterion_id
JOIN trainee_assessment_rubrics r ON r.id=sr.rubric_id
JOIN positions p ON p.id=r.position_id
SET sr.special_deduction_percentage=100
WHERE p.code='pm_pen_tas' AND c.code='pm_pen_tas_layanan_1'
 AND sr.score=4 AND sr.finding_min=1 AND r.code IN ('pm_pen_tas_1_2','pm_pen_tas_3_4','pm_pen_tas_5_6');

CREATE OR REPLACE VIEW trainee_assessment_results AS
SELECT totals.assessment_id,totals.criterion_count,totals.scored_count,totals.total_weight,totals.total_score,
       totals.raw_average_score,
       CASE WHEN totals.special_deduction_percentage>0 THEN ROUND(totals.raw_average_score*(100-totals.special_deduction_percentage)/100,2) ELSE totals.raw_average_score END AS average_score,
       CASE WHEN totals.special_deduction_percentage>0 THEN CONCAT('Potongan khusus ',TRIM(TRAILING '.' FROM TRIM(TRAILING '0' FROM CAST(totals.special_deduction_percentage AS CHAR))),'%')
            ELSE COALESCE(totals.result_category_name,(SELECT c.name FROM trainee_assessment_result_categories c WHERE c.is_active=1 AND totals.raw_average_score BETWEEN c.minimum_score AND c.maximum_score ORDER BY c.sort_order LIMIT 1)) END AS rating,
       GREATEST(COALESCE(totals.result_deduction_percentage,(SELECT c.deduction_percentage FROM trainee_assessment_result_categories c WHERE c.is_active=1 AND totals.raw_average_score BETWEEN c.minimum_score AND c.maximum_score ORDER BY c.sort_order LIMIT 1),0),totals.special_deduction_percentage) AS deduction_percentage,
       totals.special_deduction_percentage,totals.special_deduction_reason
FROM (
 SELECT a.id AS assessment_id,a.result_category_name,a.result_deduction_percentage,a.special_deduction_percentage,a.special_deduction_reason,
        COUNT(d.criterion_id) AS criterion_count,COUNT(d.score) AS scored_count,SUM(d.weight) AS total_weight,SUM(d.weight*d.score) AS total_score,
        CASE WHEN COUNT(d.criterion_id)>0 AND COUNT(d.score)=COUNT(d.criterion_id) THEN ROUND(SUM(d.weight*d.score)/NULLIF(SUM(d.weight),0),2) ELSE NULL END AS raw_average_score
 FROM trainee_assessments a LEFT JOIN trainee_assessment_details d ON d.assessment_id=a.id
 GROUP BY a.id,a.result_category_name,a.result_deduction_percentage,a.special_deduction_percentage,a.special_deduction_reason
) totals;

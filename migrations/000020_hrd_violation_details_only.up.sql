-- Keep review headers and preserve notes from legacy zero-percent details.
SET SESSION group_concat_max_len = 1048576;
START TRANSACTION;
UPDATE hrd_monthly_assessments a
JOIN (
 SELECT assessment_id,
 GROUP_CONCAT(CONCAT(category_name, ' (tanpa pelanggaran): ', notes) ORDER BY sort_order,id SEPARATOR '\n\n') AS preserved_notes
 FROM hrd_monthly_assessment_details
 WHERE is_sanction=0 AND deduction_percentage=0 AND TRIM(notes)<>''
 GROUP BY assessment_id
) n ON n.assessment_id=a.id
SET a.notes=CONCAT_WS('\n\n',NULLIF(a.notes,''),n.preserved_notes), a.updated_at=a.updated_at;
DELETE FROM hrd_monthly_assessment_details WHERE is_sanction=0 AND deduction_percentage=0;
COMMIT;

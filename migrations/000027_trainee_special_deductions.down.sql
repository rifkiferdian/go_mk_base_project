CREATE OR REPLACE VIEW trainee_assessment_results AS
SELECT totals.assessment_id,totals.criterion_count,totals.scored_count,totals.total_weight,totals.total_score,totals.average_score,
       COALESCE(totals.result_category_name,(SELECT c.name FROM trainee_assessment_result_categories c WHERE c.is_active=1 AND totals.average_score BETWEEN c.minimum_score AND c.maximum_score ORDER BY c.sort_order LIMIT 1)) AS rating,
       COALESCE(totals.result_deduction_percentage,(SELECT c.deduction_percentage FROM trainee_assessment_result_categories c WHERE c.is_active=1 AND totals.average_score BETWEEN c.minimum_score AND c.maximum_score ORDER BY c.sort_order LIMIT 1)) AS deduction_percentage
FROM (
 SELECT a.id AS assessment_id,a.result_category_name,a.result_deduction_percentage,COUNT(d.criterion_id) AS criterion_count,
        COUNT(d.score) AS scored_count,SUM(d.weight) AS total_weight,SUM(d.weight*d.score) AS total_score,
        CASE WHEN COUNT(d.criterion_id)>0 AND COUNT(d.score)=COUNT(d.criterion_id) THEN ROUND(SUM(d.weight*d.score)/NULLIF(SUM(d.weight),0),2) ELSE NULL END AS average_score
 FROM trainee_assessments a LEFT JOIN trainee_assessment_details d ON d.assessment_id=a.id
 GROUP BY a.id,a.result_category_name,a.result_deduction_percentage
) totals;

ALTER TABLE trainee_assessments DROP COLUMN special_deduction_reason,DROP COLUMN special_deduction_percentage;
ALTER TABLE trainee_assessment_details DROP COLUMN special_deduction_percentage;
ALTER TABLE trainee_assessment_score_rules DROP CHECK trainee_rule_special_deduction_check,DROP COLUMN special_deduction_percentage;

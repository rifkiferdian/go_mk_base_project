CREATE TABLE trainee_interviews (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 employee_id BIGINT UNSIGNED NOT NULL UNIQUE,
 interview_date DATE NOT NULL,
 result ENUM('passed','passed_with_evaluation','failed') NOT NULL,
 notes TEXT NOT NULL,
 interviewer_user_id BIGINT UNSIGNED NOT NULL,
 created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
 updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
 FOREIGN KEY (employee_id) REFERENCES employees(id),
 FOREIGN KEY (interviewer_user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT INTO permissions(name,guard_name,description) VALUES
 ('trainee_interviews.view','web','Melihat hasil wawancara akhir trainee'),
 ('trainee_interviews.manage','web','Menginput dan mengubah hasil wawancara akhir trainee')
ON DUPLICATE KEY UPDATE description=VALUES(description);

INSERT IGNORE INTO roles(name,guard_name,description)
VALUES ('personalia','web','Personalia');

INSERT IGNORE INTO role_permissions(role_id,permission_id)
SELECT r.id,p.id FROM roles r CROSS JOIN permissions p
WHERE LOWER(r.name) IN ('personalia','hrd','superadmin') AND r.guard_name='web'
 AND p.name IN ('trainee_interviews.view','trainee_interviews.manage') AND p.guard_name='web';

CREATE TABLE supervisor_swaps (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 effective_date DATE NOT NULL,
 supervisor_a_employee_id BIGINT UNSIGNED NULL,
 supervisor_b_employee_id BIGINT UNSIGNED NULL,
 supervisor_a_name VARCHAR(150) NOT NULL,
 supervisor_b_name VARCHAR(150) NOT NULL,
 from_a VARCHAR(255) NOT NULL,
 from_b VARCHAR(255) NOT NULL,
 team_a_count INT NOT NULL,
 team_b_count INT NOT NULL,
 actor_user_id BIGINT UNSIGNED NULL,
 created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
 INDEX (effective_date),
 FOREIGN KEY (supervisor_a_employee_id) REFERENCES employees(id) ON DELETE SET NULL,
 FOREIGN KEY (supervisor_b_employee_id) REFERENCES employees(id) ON DELETE SET NULL,
 FOREIGN KEY (actor_user_id) REFERENCES users(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

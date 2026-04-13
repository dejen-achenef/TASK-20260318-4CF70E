INSERT INTO users (id, username, password_hash, phone_enc, id_number_enc, phone_idx, id_number_idx)
VALUES (1, 'admin', '$2y$05$dU3Wxh5VYqMV5D8NqubGWOraiFxofxJIUiVrw2tyc1eA98u4YGTTm', NULL, NULL, NULL, NULL)
ON DUPLICATE KEY UPDATE username = VALUES(username), password_hash = VALUES(password_hash);

INSERT INTO roles (id, name, description)
VALUES
  (1, 'admin', 'Platform administrator')
ON DUPLICATE KEY UPDATE name = VALUES(name);

INSERT INTO permissions (code, description) VALUES
  ('dashboard:view', 'View dashboard'),
  ('rbac:debug:read', 'Read effective scope'),
  ('rbac:manage', 'Manage RBAC assignments'),
  ('case:create', 'Create cases'),
  ('case:list', 'List cases'),
  ('case:detail', 'View case detail'),
  ('case:assign', 'Assign case'),
  ('case:status', 'Change case status'),
  ('case:record', 'Add case record'),
  ('candidate:list', 'List candidates'),
  ('candidate:create', 'Create candidate'),
  ('candidate:update', 'Update candidate'),
  ('candidate:merge', 'Merge candidates'),
  ('candidate:detail', 'Candidate detail'),
  ('candidate:import', 'Import candidates'),
  ('match:candidates', 'Run candidate matching'),
  ('match:positions', 'Run position matching'),
  ('recommend:candidates', 'Candidate recommendations'),
  ('recommend:positions', 'Position recommendations'),
  ('qualification:list', 'List qualifications'),
  ('qualification:create', 'Create qualification'),
  ('qualification:update', 'Update qualification'),
  ('qualification:deactivate', 'Deactivate qualification'),
  ('compliance:alerts', 'Read compliance alerts'),
  ('restriction:check', 'Run restriction checks'),
  ('file:upload', 'Upload files'),
  ('file:read', 'Read files'),
  ('file:import', 'Import backup'),
  ('file:export', 'Export backup'),
  ('audit:read', 'Read audit logs'),
  ('audit:export', 'Export audit logs'),
  ('fee:list', 'List fees'),
  ('fee:create', 'Create fee'),
  ('fee:update', 'Update fee')
ON DUPLICATE KEY UPDATE description = VALUES(description);

INSERT IGNORE INTO user_roles (user_id, role_id) VALUES (1, 1);
INSERT IGNORE INTO role_permissions (role_id, permission_id)
SELECT 1, p.id FROM permissions p;

INSERT INTO data_scopes (id, scope_type, scope_value, description) VALUES
  (1, 'institution', 1, 'Default institution'),
  (2, 'department', 1, 'Default department'),
  (3, 'team', 1, 'Default team')
ON DUPLICATE KEY UPDATE description = VALUES(description);

INSERT IGNORE INTO user_scopes (user_id, scope_id) VALUES
  (1, 1), (1, 2), (1, 3);

INSERT INTO positions (id, title, skills_required, education_required, min_experience_years, institution_id, department_id, team_id)
VALUES
  (1, 'Compliance Analyst', 'gmp,qa,documentation', 'Bachelor', 3, 1, 1, 1),
  (2, 'Recruitment Specialist', 'interviewing,sourcing,communication', 'Bachelor', 2, 1, 1, 1)
ON DUPLICATE KEY UPDATE title = VALUES(title);

INSERT INTO medication_restrictions (id, name, category, prescription_required, one_purchase_per_7d)
VALUES
  (1, 'Controlled Pain Medication', 'controlled', TRUE, TRUE),
  (2, 'Prescription Antibiotic', 'prescription', TRUE, TRUE)
ON DUPLICATE KEY UPDATE name = VALUES(name);

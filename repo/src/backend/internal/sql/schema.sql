CREATE TABLE IF NOT EXISTS users (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    username VARCHAR(128) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    phone_enc TEXT NULL,
    id_number_enc TEXT NULL,
    phone_idx CHAR(64) NULL,
    id_number_idx CHAR(64) NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS roles (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(128) NOT NULL UNIQUE,
    description VARCHAR(255) NULL
);

CREATE TABLE IF NOT EXISTS permissions (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    code VARCHAR(128) NOT NULL UNIQUE,
    description VARCHAR(255) NULL
);

CREATE TABLE IF NOT EXISTS role_permissions (
    role_id BIGINT NOT NULL,
    permission_id BIGINT NOT NULL,
    PRIMARY KEY (role_id, permission_id),
    CONSTRAINT fk_role_permissions_role FOREIGN KEY (role_id) REFERENCES roles(id),
    CONSTRAINT fk_role_permissions_permission FOREIGN KEY (permission_id) REFERENCES permissions(id)
);

CREATE TABLE IF NOT EXISTS user_roles (
    user_id BIGINT NOT NULL,
    role_id BIGINT NOT NULL,
    PRIMARY KEY (user_id, role_id),
    CONSTRAINT fk_user_roles_user FOREIGN KEY (user_id) REFERENCES users(id),
    CONSTRAINT fk_user_roles_role FOREIGN KEY (role_id) REFERENCES roles(id)
);

CREATE TABLE IF NOT EXISTS data_scopes (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    scope_type ENUM('institution', 'department', 'team') NOT NULL,
    scope_value BIGINT NOT NULL,
    description VARCHAR(255) NULL,
    UNIQUE KEY uk_scope_type_value (scope_type, scope_value)
);

CREATE TABLE IF NOT EXISTS user_scopes (
    user_id BIGINT NOT NULL,
    scope_id BIGINT NOT NULL,
    PRIMARY KEY (user_id, scope_id),
    CONSTRAINT fk_user_scopes_user FOREIGN KEY (user_id) REFERENCES users(id),
    CONSTRAINT fk_user_scopes_scope FOREIGN KEY (scope_id) REFERENCES data_scopes(id)
);

CREATE TABLE IF NOT EXISTS compliance_cases (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    case_id VARCHAR(64) NOT NULL UNIQUE,
    institution_id BIGINT NOT NULL,
    department_id BIGINT NOT NULL,
    team_id BIGINT NOT NULL,
    title VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_phone_idx ON users(phone_idx);
CREATE INDEX idx_users_id_number_idx ON users(id_number_idx);

CREATE TABLE IF NOT EXISTS user_sessions (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    user_id BIGINT NOT NULL,
    token_hash CHAR(64) NOT NULL UNIQUE,
    expires_at TIMESTAMP NOT NULL,
    revoked_at TIMESTAMP NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_used_at TIMESTAMP NULL,
    CONSTRAINT fk_user_sessions_user FOREIGN KEY (user_id) REFERENCES users(id)
);

CREATE INDEX idx_user_sessions_expires_at ON user_sessions(expires_at);

CREATE TABLE IF NOT EXISTS candidates (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(128) NOT NULL,
    phone_enc TEXT NULL,
    id_number_enc TEXT NULL,
    phone_idx CHAR(64) NULL,
    id_number_idx CHAR(64) NULL,
    skills TEXT NULL,
    education TEXT NULL,
    experience TEXT NULL,
    institution_id BIGINT NOT NULL,
    department_id BIGINT NOT NULL,
    team_id BIGINT NOT NULL,
    phone_verified_at TIMESTAMP NULL,
    id_number_verified_at TIMESTAMP NULL,
    deleted_at TIMESTAMP NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE INDEX idx_candidates_phone_idx ON candidates(phone_idx);
CREATE INDEX idx_candidates_id_number_idx ON candidates(id_number_idx);
CREATE INDEX idx_candidates_scope ON candidates(institution_id, department_id, team_id);

CREATE TABLE IF NOT EXISTS candidate_custom_fields (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    candidate_id BIGINT NOT NULL,
    field_key VARCHAR(128) NOT NULL,
    field_value TEXT NULL,
    CONSTRAINT fk_candidate_custom_fields_candidate FOREIGN KEY (candidate_id) REFERENCES candidates(id),
    UNIQUE KEY uk_candidate_field (candidate_id, field_key)
);

CREATE TABLE IF NOT EXISTS tags (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(64) NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS candidate_tags (
    candidate_id BIGINT NOT NULL,
    tag_id BIGINT NOT NULL,
    PRIMARY KEY (candidate_id, tag_id),
    CONSTRAINT fk_candidate_tags_candidate FOREIGN KEY (candidate_id) REFERENCES candidates(id),
    CONSTRAINT fk_candidate_tags_tag FOREIGN KEY (tag_id) REFERENCES tags(id)
);

CREATE TABLE IF NOT EXISTS audit_logs (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    entity_type VARCHAR(64) NOT NULL,
    entity_id BIGINT NOT NULL,
    action VARCHAR(64) NOT NULL,
    source VARCHAR(255) NOT NULL DEFAULT 'system',
    snapshot_before JSON NULL,
    snapshot_after JSON NULL,
    actor_user_id BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_audit_logs_entity_created ON audit_logs(entity_type, entity_id, created_at);
DROP TRIGGER IF EXISTS trg_audit_logs_no_update;
CREATE TRIGGER trg_audit_logs_no_update
BEFORE UPDATE ON audit_logs
FOR EACH ROW
SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'audit_logs is append-only';

DROP TRIGGER IF EXISTS trg_audit_logs_no_delete;
CREATE TRIGGER trg_audit_logs_no_delete
BEFORE DELETE ON audit_logs
FOR EACH ROW
SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'audit_logs is append-only';

CREATE TABLE IF NOT EXISTS candidate_import_batches (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    filename VARCHAR(255) NOT NULL,
    total_rows INT NOT NULL,
    success_rows INT NOT NULL,
    failed_rows INT NOT NULL,
    feedback JSON NOT NULL,
    created_by BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS positions (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    title VARCHAR(128) NOT NULL,
    skills_required TEXT NULL,
    education_required VARCHAR(128) NULL,
    min_experience_years INT NOT NULL DEFAULT 0,
    institution_id BIGINT NOT NULL,
    department_id BIGINT NOT NULL,
    team_id BIGINT NOT NULL,
    deleted_at TIMESTAMP NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE INDEX idx_positions_scope ON positions(institution_id, department_id, team_id);

CREATE TABLE IF NOT EXISTS qualifications (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    entity_type VARCHAR(32) NOT NULL,
    entity_id BIGINT NOT NULL,
    certificate_no VARCHAR(128) NOT NULL,
    status ENUM('active', 'suspended', 'deactivated', 'expired') NOT NULL DEFAULT 'active',
    valid_from TIMESTAMP NOT NULL,
    valid_to TIMESTAMP NOT NULL,
    institution_id BIGINT NOT NULL,
    department_id BIGINT NOT NULL,
    team_id BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE INDEX idx_qualifications_scope ON qualifications(institution_id, department_id, team_id);
CREATE INDEX idx_qualifications_valid_to ON qualifications(valid_to);

CREATE TABLE IF NOT EXISTS qualification_history (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    qualification_id BIGINT NOT NULL,
    action VARCHAR(64) NOT NULL,
    from_status VARCHAR(32) NULL,
    to_status VARCHAR(32) NOT NULL,
    reason VARCHAR(255) NOT NULL,
    actor_user_id BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_qualification_history_qualification FOREIGN KEY (qualification_id) REFERENCES qualifications(id)
);

CREATE TABLE IF NOT EXISTS medication_restrictions (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(128) NOT NULL,
    category ENUM('controlled', 'prescription') NOT NULL,
    prescription_required BOOLEAN NOT NULL DEFAULT TRUE,
    one_purchase_per_7d BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS medication_purchase_history (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    client_id BIGINT NOT NULL,
    medication_id BIGINT NOT NULL,
    purchased_at TIMESTAMP NOT NULL,
    prescription_attachment VARCHAR(512) NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_medication_purchase_history_med FOREIGN KEY (medication_id) REFERENCES medication_restrictions(id)
);

CREATE INDEX idx_medication_purchase_frequency ON medication_purchase_history(client_id, medication_id, purchased_at);

CREATE TABLE IF NOT EXISTS compliance_restriction_logs (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    client_id BIGINT NOT NULL,
    medication_id BIGINT NOT NULL,
    purchased_at TIMESTAMP NOT NULL,
    allowed BOOLEAN NOT NULL,
    reasons TEXT NOT NULL,
    actor_user_id BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS compliance_alerts (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    alert_type VARCHAR(64) NOT NULL,
    entity_id BIGINT NOT NULL,
    message VARCHAR(255) NOT NULL,
    severity ENUM('low', 'medium', 'high') NOT NULL,
    highlight ENUM('normal', 'yellow', 'red') NOT NULL DEFAULT 'normal',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_compliance_alert_type_entity (alert_type, entity_id)
);

CREATE TABLE IF NOT EXISTS case_daily_counters (
    counter_date CHAR(8) NOT NULL,
    institution_id BIGINT NOT NULL,
    serial BIGINT NOT NULL,
    PRIMARY KEY (counter_date, institution_id)
);

CREATE TABLE IF NOT EXISTS case_ledger (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    case_id VARCHAR(64) NOT NULL UNIQUE,
    institution_id BIGINT NOT NULL,
    department_id BIGINT NOT NULL,
    team_id BIGINT NOT NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    reporter_id BIGINT NOT NULL,
    reporter_name VARCHAR(128) NOT NULL,
    status ENUM('new', 'assigned', 'in_progress', 'resolved', 'closed') NOT NULL DEFAULT 'new',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE INDEX idx_case_ledger_scope_status ON case_ledger(institution_id, department_id, team_id, status);

CREATE TABLE IF NOT EXISTS case_request_fingerprints (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    fingerprint CHAR(64) NOT NULL,
    case_pk BIGINT NULL,
    last_seen_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_case_fp_case FOREIGN KEY (case_pk) REFERENCES case_ledger(id),
    UNIQUE KEY uk_case_fp_fingerprint (fingerprint),
    INDEX idx_case_fp_time (fingerprint, created_at)
);

CREATE TABLE IF NOT EXISTS case_assignments (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    case_pk BIGINT NOT NULL,
    assignee_user_id BIGINT NOT NULL,
    assignee_name VARCHAR(128) NOT NULL,
    note VARCHAR(255) NULL,
    assigned_by BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_case_assignments_case FOREIGN KEY (case_pk) REFERENCES case_ledger(id)
);

CREATE TABLE IF NOT EXISTS case_status_history (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    case_pk BIGINT NOT NULL,
    from_status VARCHAR(32) NULL,
    to_status VARCHAR(32) NOT NULL,
    reason VARCHAR(255) NOT NULL,
    actor_user_id BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_case_status_history_case FOREIGN KEY (case_pk) REFERENCES case_ledger(id)
);

CREATE TABLE IF NOT EXISTS case_records (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    case_pk BIGINT NOT NULL,
    record_type VARCHAR(64) NOT NULL,
    note TEXT NULL,
    created_by BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_case_records_case FOREIGN KEY (case_pk) REFERENCES case_ledger(id)
);

CREATE TABLE IF NOT EXISTS case_attachments (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    case_pk BIGINT NOT NULL,
    record_id BIGINT NOT NULL,
    file_id BIGINT NOT NULL,
    archived_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_case_attachments_case FOREIGN KEY (case_pk) REFERENCES case_ledger(id),
    CONSTRAINT fk_case_attachments_record FOREIGN KEY (record_id) REFERENCES case_records(id),
    CONSTRAINT fk_case_attachments_file FOREIGN KEY (file_id) REFERENCES file_objects(id)
);

CREATE TABLE IF NOT EXISTS case_timeline (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    case_pk BIGINT NOT NULL,
    event_type VARCHAR(64) NOT NULL,
    detail TEXT NULL,
    actor_user_id BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_case_timeline_case FOREIGN KEY (case_pk) REFERENCES case_ledger(id)
);

CREATE TABLE IF NOT EXISTS file_objects (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    file_name VARCHAR(255) NOT NULL,
    ext VARCHAR(16) NOT NULL,
    size_bytes BIGINT NOT NULL,
    sha256 CHAR(64) NOT NULL UNIQUE,
    storage_path VARCHAR(512) NOT NULL,
    created_by BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS file_references (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    file_id BIGINT NOT NULL,
    module_name VARCHAR(64) NOT NULL,
    entity_type VARCHAR(64) NOT NULL,
    entity_id BIGINT NOT NULL,
    field_name VARCHAR(64) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_file_references_file FOREIGN KEY (file_id) REFERENCES file_objects(id)
);

CREATE INDEX idx_file_references_lookup ON file_references(module_name, entity_type, entity_id);

CREATE TABLE IF NOT EXISTS file_upload_sessions (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    upload_id VARCHAR(64) NOT NULL UNIQUE,
    file_name VARCHAR(255) NOT NULL,
    file_size BIGINT NOT NULL,
    chunk_size BIGINT NOT NULL,
    status ENUM('initiated', 'uploading', 'completed', 'failed') NOT NULL,
    file_id BIGINT NULL,
    module_name VARCHAR(64) NULL,
    entity_type VARCHAR(64) NULL,
    entity_id BIGINT NULL,
    field_name VARCHAR(64) NULL,
    created_by BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS file_upload_chunks (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    upload_id VARCHAR(64) NOT NULL,
    chunk_index INT NOT NULL,
    size_bytes BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_upload_chunk (upload_id, chunk_index),
    CONSTRAINT fk_file_upload_chunks_session FOREIGN KEY (upload_id) REFERENCES file_upload_sessions(upload_id)
);

CREATE TABLE IF NOT EXISTS fees (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    institution_id BIGINT NOT NULL,
    department_id BIGINT NOT NULL,
    team_id BIGINT NOT NULL,
    fee_type VARCHAR(64) NOT NULL,
    amount DECIMAL(12,2) NOT NULL,
    currency VARCHAR(16) NOT NULL DEFAULT 'CNY',
    note VARCHAR(255) NULL,
    created_by BIGINT NOT NULL,
    updated_by BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE INDEX idx_fees_scope ON fees(institution_id, department_id, team_id);

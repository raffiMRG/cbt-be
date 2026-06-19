ALTER TABLE exams
  ADD COLUMN violation_limit INT NOT NULL DEFAULT 3 AFTER max_attempts;

ALTER TABLE proctoring_snapshots
  ADD COLUMN original_name VARCHAR(255) NOT NULL DEFAULT '' AFTER file_path,
  ADD COLUMN content_type VARCHAR(100) NOT NULL DEFAULT 'image/jpeg' AFTER original_name,
  ADD COLUMN size_bytes BIGINT NOT NULL DEFAULT 0 AFTER content_type;

CREATE INDEX idx_violations_session_created ON violations (session_id, created_at);
CREATE INDEX idx_snapshots_session_created ON proctoring_snapshots (session_id, created_at);

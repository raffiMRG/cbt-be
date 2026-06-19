CREATE TABLE IF NOT EXISTS exports (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  user_id BIGINT NOT NULL,
  report_type VARCHAR(40) NOT NULL,
  reference_type VARCHAR(40) NOT NULL,
  reference_id BIGINT NOT NULL,
  format VARCHAR(10) NOT NULL,
  file_name VARCHAR(255) NOT NULL,
  row_count INT NOT NULL DEFAULT 0,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY (user_id) REFERENCES users(id)
);

CREATE INDEX idx_exports_user_created ON exports (user_id, created_at);
CREATE INDEX idx_exports_reference ON exports (reference_type, reference_id);

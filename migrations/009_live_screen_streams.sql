CREATE TABLE IF NOT EXISTS proctoring_streams (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  session_id BIGINT NOT NULL,
  status VARCHAR(40) NOT NULL DEFAULT 'idle',
  quality_profile VARCHAR(40) NOT NULL DEFAULT 'gallery-low',
  started_at DATETIME NULL,
  ended_at DATETIME NULL,
  last_heartbeat_at DATETIME NULL,
  viewer_teacher_id BIGINT NULL,
  connection_id VARCHAR(80) NULL,
  stop_reason VARCHAR(120) NULL,
  device_info JSON NULL,
  network_info JSON NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY uq_proctoring_stream_session (session_id),
  FOREIGN KEY (session_id) REFERENCES exam_sessions(id) ON DELETE CASCADE,
  FOREIGN KEY (viewer_teacher_id) REFERENCES teachers(id)
);

CREATE TABLE IF NOT EXISTS proctoring_stream_events (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  stream_id BIGINT NULL,
  session_id BIGINT NOT NULL,
  event VARCHAR(80) NOT NULL,
  payload JSON NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY (stream_id) REFERENCES proctoring_streams(id) ON DELETE SET NULL,
  FOREIGN KEY (session_id) REFERENCES exam_sessions(id) ON DELETE CASCADE
);

CREATE INDEX idx_proctoring_stream_status ON proctoring_streams (status, last_heartbeat_at);
CREATE INDEX idx_proctoring_stream_events_session ON proctoring_stream_events (session_id, created_at);
